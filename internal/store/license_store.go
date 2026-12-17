package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/cjsarkii/personal-office-license/internal/model"
)

// LicenseStore는 CD-Key 상태 조회, 정품 인증, 다운로드 권한 조회를 담당한다.
type LicenseStore struct {
	db *sql.DB
}

func NewLicenseStore(db *sql.DB) *LicenseStore {
	return &LicenseStore{db: db}
}

// GetLicenseStatus는 CD-Key의 제품 정보, 현재 상태, 마스킹된 소유자 이름을 조회한다.
func (s *LicenseStore) GetLicenseStatus(ctx context.Context, key string) (*model.LicenseStatusResponse, error) {
	query := `
		SELECT lk.license_key, p.product_family, p.product_name, p.tier, lk.status, u.name
		FROM license_keys lk
		INNER JOIN products p ON p.product_code = lk.product_code
		INNER JOIN users u ON u.id = lk.user_id
		WHERE lk.license_key = ?
	`
	var res model.LicenseStatusResponse
	var rawOwnerName string
	err := s.db.QueryRowContext(ctx, query, key).Scan(
		&res.Key,
		&res.ProductFamily,
		&res.ProductName,
		&res.Tier,
		&res.Status,
		&rawOwnerName,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrLicenseNotFound
		}
		return nil, err
	}

	res.OwnerName = maskOwnerName(rawOwnerName)
	return &res, nil
}

// ActivateLicense는 본인 소유 여부, 프로그램 일치 여부, 미사용 상태를 확인한 뒤 정품 인증을 확정한다.
func (s *LicenseStore) ActivateLicense(ctx context.Context, userID uint64, productFamily, key string) (*model.ActivateLicenseResponse, error) {
	tx, err := s.db.BeginTx(ctx, nil)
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
	err = tx.QueryRowContext(ctx, lockQuery, key).Scan(&licenseID, &ownerID, &productCode, &status)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrLicenseNotFound
		}
		return nil, err
	}

	// 2) 타인의 키 정보 유출을 막기 위해 소유자 일치를 가장 먼저 검사
	if ownerID != userID {
		return nil, model.ErrLicenseNotOwner
	}

	// 3) 상품 정보는 변경 대상이 아니므로 잠금 없이 일반 SELECT로 조회
	var actualFamily, productName string
	productQuery := `
		SELECT product_family, product_name
		FROM products
		WHERE product_code = ?
	`
	if err := tx.QueryRowContext(ctx, productQuery, productCode).Scan(&actualFamily, &productName); err != nil {
		return nil, err
	}

	// 4) 선택한 프로그램(WORD/CELL/POINT)과 CD-Key의 제품군 일치 확인
	if actualFamily != productFamily {
		return nil, model.ErrProductFamilyMismatch
	}

	// 5) 미사용(UNUSED) 상태만 인증 허용
	switch status {
	case "UNUSED":
		// 정상 진행
	case "ACTIVATED":
		return nil, model.ErrLicenseAlreadyActivated
	case "REVOKED":
		return nil, model.ErrLicenseRevoked
	default:
		return nil, errors.New("인증할 수 없는 라이선스 상태입니다.")
	}

	// 6) 인증 상태와 인증 시각 기록 후 확정
	updateQuery := `
		UPDATE license_keys
		SET status = 'ACTIVATED', activated_at = NOW()
		WHERE id = ?
	`
	if _, err := tx.ExecContext(ctx, updateQuery, licenseID); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &model.ActivateLicenseResponse{
		ProductFamily: actualFamily,
		ProductName:   productName,
	}, nil
}

// GetDownloadProductCode는 본인 소유 및 정품 인증 완료 여부를 검증하고 상품 코드를 반환한다.
func (s *LicenseStore) GetDownloadProductCode(ctx context.Context, userID uint64, key string) (string, error) {
	var ownerID uint64
	var productCode, status string

	query := `
		SELECT user_id, product_code, status
		FROM license_keys
		WHERE license_key = ?
	`
	err := s.db.QueryRowContext(ctx, query, key).Scan(&ownerID, &productCode, &status)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", model.ErrLicenseNotFound
		}
		return "", err
	}

	// 타인의 키 상태 유출을 막기 위해 소유자 일치를 가장 먼저 검사
	if ownerID != userID {
		return "", model.ErrDownloadNotOwner
	}

	switch status {
	case "ACTIVATED":
		return productCode, nil
	case "UNUSED":
		return "", model.ErrLicenseNotActivated
	case "REVOKED":
		return "", model.ErrDownloadRevoked
	default:
		return "", errors.New("다운로드할 수 없는 라이선스 상태입니다.")
	}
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
