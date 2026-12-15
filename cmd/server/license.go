package main

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strings"
)

const maxLicenseKeyLen = 50

var ErrLicenseNotFound = errors.New("존재하지 않는 CD-Key입니다.")

// 1. JSON 응답용 구조체
type licenseStatusResponse struct {
	Key           string `json:"key"`
	ProductFamily string `json:"product_family"`
	ProductName   string `json:"product_name"`
	Tier          string `json:"tier"`
	Status        string `json:"status"`
	OwnerName     string `json:"owner_name"`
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
type LicenseHandler struct {
	store *LicenseStore
}

func NewLicenseHandler(store *LicenseStore) *LicenseHandler {
	return &LicenseHandler{store: store}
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
