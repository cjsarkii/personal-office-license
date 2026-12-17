package model

import "errors"

var (
	// 조회·정품 인증용 고정 에러
	ErrLicenseNotFound         = errors.New("존재하지 않는 CD-Key입니다.")
	ErrLicenseNotOwner         = errors.New("본인이 구매한 CD-Key만 정품 인증할 수 있습니다.")
	ErrProductFamilyMismatch   = errors.New("선택한 프로그램과 일치하지 않는 CD-Key입니다.")
	ErrLicenseAlreadyActivated = errors.New("이미 정품 인증이 완료된 CD-Key입니다.")
	ErrLicenseRevoked          = errors.New("환불 회수된 CD-Key는 정품 인증할 수 없습니다.")

	// 다운로드용 고정 에러
	ErrDownloadNotOwner    = errors.New("본인이 구매한 CD-Key의 설치 파일만 다운로드할 수 있습니다.")
	ErrLicenseNotActivated = errors.New("정품 인증이 완료된 CD-Key만 설치 파일을 다운로드할 수 있습니다.")
	ErrDownloadRevoked     = errors.New("환불 회수된 CD-Key는 설치 파일을 다운로드할 수 있습니다.")
)

type LicenseStatusResponse struct {
	Key           string `json:"key"`
	ProductFamily string `json:"product_family"`
	ProductName   string `json:"product_name"`
	Tier          string `json:"tier"`
	Status        string `json:"status"`
	OwnerName     string `json:"owner_name"`
}

type ActivateLicenseRequest struct {
	ProductFamily string `json:"product_family"`
	Key           string `json:"key"`
}

type ActivateLicenseResponse struct {
	ProductFamily string `json:"product_family"`
	ProductName   string `json:"product_name"`
}
