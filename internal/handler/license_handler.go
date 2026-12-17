package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/cjsarkii/personal-office-license/internal/model"
	"github.com/cjsarkii/personal-office-license/internal/store"
)

const (
	maxLicenseKeyLen = 50
	downloadsDir     = "downloads"
)

// LicenseHandler는 CD-Key 상태 조회, 정품 인증, 설치 파일 다운로드 요청을 처리한다.
type LicenseHandler struct {
	store     *store.LicenseStore
	authStore *store.AuthStore
}

func NewLicenseHandler(licenseStore *store.LicenseStore, authStore *store.AuthStore) *LicenseHandler {
	return &LicenseHandler{
		store:     licenseStore,
		authStore: authStore,
	}
}

// HandleGetLicenseStatus는 GET /api/keys/status?key=... 요청을 처리한다.
func (h *LicenseHandler) HandleGetLicenseStatus(w http.ResponseWriter, r *http.Request) {
	key := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("key")))
	if key == "" || len(key) > maxLicenseKeyLen {
		writeError(w, http.StatusBadRequest, "조회할 CD-Key를 올바르게 입력해 주세요.")
		return
	}

	result, err := h.store.GetLicenseStatus(key)
	if err != nil {
		if errors.Is(err, model.ErrLicenseNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		log.Printf("라이선스 상태 조회 중 DB 오류: %v", err)
		writeError(w, http.StatusInternalServerError, "라이선스 상태 조회 중 오류가 발생했습니다.")
		return
	}

	writeJSON(w, http.StatusOK, result)
}

// HandleActivateLicense는 POST /api/keys/activate 요청을 처리한다.
func (h *LicenseHandler) HandleActivateLicense(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticateRequest(w, r, h.authStore)
	if !ok {
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	var req model.ActivateLicenseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "잘못된 JSON 형식입니다.")
		return
	}

	productFamily := strings.ToUpper(strings.TrimSpace(req.ProductFamily))
	key := strings.ToUpper(strings.TrimSpace(req.Key))

	if !isValidProductFamily(productFamily) {
		writeError(w, http.StatusBadRequest, "올바른 프로그램을 선택해 주세요.")
		return
	}
	if key == "" || len(key) > maxLicenseKeyLen {
		writeError(w, http.StatusBadRequest, "인증할 CD-Key를 올바르게 입력해 주세요.")
		return
	}

	result, err := h.store.ActivateLicense(user.ID, productFamily, key)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrLicenseNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, model.ErrLicenseNotOwner):
			writeError(w, http.StatusForbidden, err.Error())
		case errors.Is(err, model.ErrProductFamilyMismatch):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, model.ErrLicenseAlreadyActivated), errors.Is(err, model.ErrLicenseRevoked):
			writeError(w, http.StatusConflict, err.Error())
		default:
			log.Printf("정품 인증 중 DB 오류 (user_id=%d): %v", user.ID, err)
			writeError(w, http.StatusInternalServerError, "정품 인증 처리 중 오류가 발생했습니다.")
		}
		return
	}

	writeJSON(w, http.StatusOK, result)
}

// HandleDownloadLicense는 GET /api/keys/download?key=... 요청을 검증하고 설치 파일을 전송한다.
func (h *LicenseHandler) HandleDownloadLicense(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticateRequest(w, r, h.authStore)
	if !ok {
		return
	}

	key := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("key")))
	if key == "" || len(key) > maxLicenseKeyLen {
		writeError(w, http.StatusBadRequest, "다운로드할 CD-Key를 올바르게 입력해 주세요.")
		return
	}

	productCode, err := h.store.GetDownloadProductCode(user.ID, key)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrLicenseNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, model.ErrDownloadNotOwner):
			writeError(w, http.StatusForbidden, err.Error())
		case errors.Is(err, model.ErrLicenseNotActivated), errors.Is(err, model.ErrDownloadRevoked):
			writeError(w, http.StatusConflict, err.Error())
		default:
			log.Printf("설치 파일 다운로드 조회 중 DB 오류 (user_id=%d): %v", user.ID, err)
			writeError(w, http.StatusInternalServerError, "설치 파일 다운로드 처리 중 오류가 발생했습니다.")
		}
		return
	}

	filename, ok := resolveDownloadFilename(productCode)
	if !ok {
		log.Printf("다운로드 파일 매핑 누락 (product_code=%s)", productCode)
		writeError(w, http.StatusInternalServerError, "설치 파일을 준비하는 중 오류가 발생했습니다.")
		return
	}

	filePath := filepath.Join(downloadsDir, filename)
	file, err := os.Open(filePath)
	if err != nil {
		log.Printf("설치 파일 열기 실패 (path=%s): %v", filePath, err)
		writeError(w, http.StatusInternalServerError, "설치 파일을 준비하는 중 오류가 발생했습니다.")
		return
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil || info.IsDir() {
		log.Printf("설치 파일 정보 확인 실패 (path=%s): %v", filePath, err)
		writeError(w, http.StatusInternalServerError, "설치 파일을 준비하는 중 오류가 발생했습니다.")
		return
	}

	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, filename, info.ModTime(), file)
}

func isValidProductFamily(family string) bool {
	return family == "WORD" || family == "CELL" || family == "POINT"
}

// resolveDownloadFilename은 DB의 상품 코드를 허용된 설치 파일명으로만 변환한다.
func resolveDownloadFilename(productCode string) (string, bool) {
	switch productCode {
	case "WORD-STD":
		return "PersonalWord-STD-Setup.txt", true
	case "WORD-PRO":
		return "PersonalWord-PRO-Setup.txt", true
	case "WORD-ENT":
		return "PersonalWord-ENT-Setup.txt", true
	case "CELL-STD":
		return "PersonalCell-STD-Setup.txt", true
	case "CELL-PRO":
		return "PersonalCell-PRO-Setup.txt", true
	case "CELL-ENT":
		return "PersonalCell-ENT-Setup.txt", true
	case "POINT-STD":
		return "PersonalPoint-STD-Setup.txt", true
	case "POINT-PRO":
		return "PersonalPoint-PRO-Setup.txt", true
	case "POINT-ENT":
		return "PersonalPoint-ENT-Setup.txt", true
	default:
		return "", false
	}
}
