package handler

import (
	"encoding/json"
	"errors"
	"fmt"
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
	store *store.LicenseStore
	auth  *AuthHandler
}

func NewLicenseHandler(licenseStore *store.LicenseStore, auth *AuthHandler) *LicenseHandler {
	return &LicenseHandler{
		store: licenseStore,
		auth:  auth,
	}
}

// HandleGetLicenseStatus는 GET /api/keys/status?key=... 요청을 처리한다.
func (h *LicenseHandler) HandleGetLicenseStatus(w http.ResponseWriter, r *http.Request) {
	key := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("key")))
	if key == "" || len(key) > maxLicenseKeyLen {
		writeError(w, http.StatusBadRequest, "조회할 CD-Key를 올바르게 입력해 주세요.")
		return
	}

	result, err := h.store.GetLicenseStatus(r.Context(), key)
	if err != nil {
		if errors.Is(err, model.ErrLicenseNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeInternalError(w, r, "라이선스 상태 조회 중 오류가 발생했습니다.", err)
		return
	}

	writeJSON(w, http.StatusOK, result)
}

// HandleActivateLicense는 POST /api/keys/activate 요청을 처리한다.
func (h *LicenseHandler) HandleActivateLicense(w http.ResponseWriter, r *http.Request) {
	user, ok := h.auth.authenticateRequest(w, r)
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

	result, err := h.store.ActivateLicense(r.Context(), user.ID, productFamily, key)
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
			writeInternalError(w, r, "정품 인증 처리 중 오류가 발생했습니다.", err)
		}
		return
	}

	writeJSON(w, http.StatusOK, result)
}

// HandleDownloadLicense는 GET /api/keys/download?key=... 요청을 검증하고 설치 파일을 전송한다.
func (h *LicenseHandler) HandleDownloadLicense(w http.ResponseWriter, r *http.Request) {
	user, ok := h.auth.authenticateRequest(w, r)
	if !ok {
		return
	}

	key := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("key")))
	if key == "" || len(key) > maxLicenseKeyLen {
		writeError(w, http.StatusBadRequest, "다운로드할 CD-Key를 올바르게 입력해 주세요.")
		return
	}

	productCode, err := h.store.GetDownloadProductCode(r.Context(), user.ID, key)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrLicenseNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, model.ErrDownloadNotOwner):
			writeError(w, http.StatusForbidden, err.Error())
		case errors.Is(err, model.ErrLicenseNotActivated), errors.Is(err, model.ErrDownloadRevoked):
			writeError(w, http.StatusConflict, err.Error())
		default:
			writeInternalError(w, r, "설치 파일 다운로드 처리 중 오류가 발생했습니다.", err)
		}
		return
	}

	filename, ok := resolveDownloadFilename(productCode)
	if !ok {
		writeInternalError(w, r, "설치 파일을 준비하는 중 오류가 발생했습니다.", fmt.Errorf("다운로드 파일 매핑 누락 (product_code=%s)", productCode))
		return
	}

	filePath := filepath.Join(downloadsDir, filename)
	file, err := os.Open(filePath)
	if err != nil {
		writeInternalError(w, r, "설치 파일을 준비하는 중 오류가 발생했습니다.", err)
		return
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		writeInternalError(w, r, "설치 파일을 준비하는 중 오류가 발생했습니다.", err)
		return
	}
	// 리눅스는 '모든것은 파일이다.'라는 원칙으로 인해 디렉토리도 파일로 취급한다.
	// 따라서 file.Stat()가 디렉토리자체를 err로 잡아낼수가 없기때문에 info.IsDir()의 분기를 통해 한번더 안전하게 잡아내고 진행한다.
	if info.IsDir() {
		writeInternalError(w, r, "설치 파일을 준비하는 중 오류가 발생했습니다.", fmt.Errorf("설치 파일 경로가 디렉터리입니다 (path=%s)", filePath))
		return
	}

	// 모바일에서 다운받았을때 한글 깨짐 문제로 인한 헤더 명시적 추가 ==> Go의 http.ServeContent는 .txt확장자에 대해 이미 헤더를 붙이는 편이지만
	// 그럼에도 여기에 의존하지 않고 명시적으로 코드로 붙여주는 습관 필요
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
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
