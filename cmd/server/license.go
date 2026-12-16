package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const (
	maxLicenseKeyLen = 50
	downloadsDir     = "downloads"
)

var (
	// 정품 인증용 고정 에러
	ErrLicenseNotFound         = errors.New("존재하지 않는 CD-Key입니다.")
	ErrLicenseNotOwner         = errors.New("본인이 구매한 CD-Key만 정품 인증할 수 있습니다.")
	ErrProductFamilyMismatch   = errors.New("선택한 프로그램과 일치하지 않는 CD-Key입니다.")
	ErrLicenseAlreadyActivated = errors.New("이미 정품 인증이 완료된 CD-Key입니다.")
	ErrLicenseRevoked          = errors.New("환불 회수된 CD-Key는 정품 인증할 수 없습니다.")

	// 다운로드 관련 고정 에러
	ErrDownloadNotOwner    = errors.New("본인이 구매한 CD-Key의 설치 파일만 다운로드할 수 있습니다.")
	ErrLicenseNotActivated = errors.New("정품 인증이 완료된 CD-Key만 설치 파일을 다운로드할 수 있습니다.")
	ErrDownloadRevoked     = errors.New("환불 회수된 CD-Key는 설치 파일을 다운로드할 수 없습니다.")
)

// 1. JSON 응답용 구조체
type licenseStatusResponse struct {
	Key           string `json:"key"`
	ProductFamily string `json:"product_family"`
	ProductName   string `json:"product_name"`
	Tier          string `json:"tier"`
	Status        string `json:"status"`
	OwnerName     string `json:"owner_name"`
}

// 요청·응답 구조체 추가
type activateLicenseRequest struct {
	ProductFamily string `json:"product_family"`
	Key           string `json:"key"`
}

type activateLicenseResponse struct {
	ProductFamily string `json:"product_family"`
	ProductName   string `json:"product_name"`
}

// 2. 저장소 계층: MariaDB license_keys 조회 담당
type LicenseStore struct {
	db *sql.DB
}

func NewLicenseStore(db *sql.DB) *LicenseStore {
	return &LicenseStore{db: db}
}

// GetLicenseStatus는 CD-Key에 해당하는 제품 정보, 현재 상태, 마스킹된 소유자 이름을 조회한다.
func (s *LicenseStore) GetLicenseStatus(key string) (*licenseStatusResponse, error) {
	query := `
		SELECT lk.license_key, p.product_family, p.product_name, p.tier, lk.status, u.name
		FROM license_keys lk
		INNER JOIN products p ON p.product_code = lk.product_code
		INNER JOIN users u ON u.id = lk.user_id
		WHERE lk.license_key = ?
	`
	var res licenseStatusResponse
	var rawOwnerName string
	err := s.db.QueryRow(query, key).Scan(
		&res.Key,
		&res.ProductFamily,
		&res.ProductName,
		&res.Tier,
		&res.Status,
		&rawOwnerName,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrLicenseNotFound
		}
		return nil, err
	}

	res.OwnerName = maskOwnerName(rawOwnerName)
	return &res, nil
}

// ActivateLicense는 구매자 본인 소유 여부, 프로그램 일치 여부, 미사용 상태를 확인한 뒤 정품 인증을 확정한다.
func (s *LicenseStore) ActivateLicense(userID uint64, productFamily, key string) (*activateLicenseResponse, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// 1) license_keys 행만 잠가 같은 키에 대한 동시 인증 요청을 줄 세운다.
	var licenseID, ownerID uint64
	var productCode, status string
	lockQuery := `
		SELECT id, user_id, product_code, status
		FROM license_keys
		WHERE license_key = ?
		FOR UPDATE
	`
	err = tx.QueryRow(lockQuery, key).Scan(&licenseID, &ownerID, &productCode, &status)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrLicenseNotFound
		}
		return nil, err
	}

	// 2) 구매자 본인 소유 여부 확인 (타인의 키 정보 유출을 막기 위해 프로그램·상태보다 먼저 검사)
	if ownerID != userID {
		return nil, ErrLicenseNotOwner
	}

	// 3) 상품 정보는 변경 대상이 아니므로 잠금 없이 일반 SELECT로 조회
	var actualFamily, productName string
	productQuery := `
		SELECT product_family, product_name
		FROM products
		WHERE product_code = ?
	`
	if err := tx.QueryRow(productQuery, productCode).Scan(&actualFamily, &productName); err != nil {
		return nil, err
	}

	// 4) 선택한 프로그램(WORD/CELL/POINT)과 CD-Key의 제품군 일치 확인
	if actualFamily != productFamily {
		return nil, ErrProductFamilyMismatch
	}

	// 5) 미사용(UNUSED) 상태만 인증 허용
	switch status {
	case "UNUSED":
		// 정상 진행
	case "ACTIVATED":
		return nil, ErrLicenseAlreadyActivated
	case "REVOKED":
		return nil, ErrLicenseRevoked
	default:
		return nil, errors.New("인증할 수 없는 라이선스 상태입니다.")
	}

	// 6) 인증 상태와 인증 시각 기록 후 확정
	updateQuery := `
		UPDATE license_keys
		SET status = 'ACTIVATED', activated_at = NOW()
		WHERE id = ?
	`
	if _, err := tx.Exec(updateQuery, licenseID); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &activateLicenseResponse{
		ProductFamily: actualFamily,
		ProductName:   productName,
	}, nil
}

// maskOwnerName은 소유자 이름의 첫 글자(성)만 남기고 나머지를 *로 가린다.
func maskOwnerName(name string) string {
	runes := []rune(strings.TrimSpace(name))
	if len(runes) == 0 {
		return "-"
	}
	if len(runes) == 1 {
		return string(runes[0])
	}
	return string(runes[0]) + strings.Repeat("*", len(runes)-1)
}

// 3. 핸들러 계층: 키 상태 조회 요청 처리 담당
// 기존 LicenseHandler 구조체·생성자 수정 (authStore 추가)
type LicenseHandler struct {
	store     *LicenseStore
	authStore *AuthStore
}

func NewLicenseHandler(store *LicenseStore, authStore *AuthStore) *LicenseHandler {
	return &LicenseHandler{
		store:     store,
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
		if errors.Is(err, ErrLicenseNotFound) {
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

	var req activateLicenseRequest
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
		case errors.Is(err, ErrLicenseNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, ErrLicenseNotOwner):
			writeError(w, http.StatusForbidden, err.Error())
		case errors.Is(err, ErrProductFamilyMismatch):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, ErrLicenseAlreadyActivated), errors.Is(err, ErrLicenseRevoked):
			writeError(w, http.StatusConflict, err.Error())
		default:
			log.Printf("정품 인증 중 DB 오류 (user_id=%d): %v", user.ID, err)
			writeError(w, http.StatusInternalServerError, "정품 인증 처리 중 오류가 발생했습니다.")
		}
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func isValidProductFamily(family string) bool {
	return family == "WORD" || family == "CELL" || family == "POINT"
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
		case errors.Is(err, ErrLicenseNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, ErrDownloadNotOwner):
			writeError(w, http.StatusForbidden, err.Error())
		case errors.Is(err, ErrLicenseNotActivated), errors.Is(err, ErrDownloadRevoked):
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

// GetDownloadProductCode는 본인 소유 및 정품 인증 완료 여부를 검증하고 상품 코드를 반환한다.
func (s *LicenseStore) GetDownloadProductCode(userID uint64, key string) (string, error) {
	var ownerID uint64
	var productCode, status string

	query := `
		SELECT user_id, product_code, status
		FROM license_keys
		WHERE license_key = ?
	`
	err := s.db.QueryRow(query, key).Scan(&ownerID, &productCode, &status)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrLicenseNotFound
		}
		return "", err
	}

	// 타인의 키 상태 유출을 막기 위해 소유자 일치를 가장 먼저 검사
	if ownerID != userID {
		return "", ErrDownloadNotOwner
	}

	switch status {
	case "ACTIVATED":
		return productCode, nil
	case "UNUSED":
		return "", ErrLicenseNotActivated
	case "REVOKED":
		return "", ErrDownloadRevoked
	default:
		return "", errors.New("다운로드할 수 없는 라이선스 상태입니다.")
	}
}
