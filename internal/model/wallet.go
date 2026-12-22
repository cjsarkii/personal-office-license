package model

import "errors"

var (
	ErrInvalidChargeAmount = errors.New("충전 금액은 1,000원 이상 1,000,000원 이하여야 합니다.")
	ErrInvalidChargeUnit   = errors.New("충전 금액은 1,000원 단위로 입력해 주세요.")
	ErrExceedMaxBalance    = errors.New("보유 가능한 최대 포인트(100,000,000원)를 초과합니다.")
	ErrWalletNotFound      = errors.New("지갑 정보를 찾을 수 없습니다.")
)

type WalletResponse struct {
	Balance int64 `json:"balance"`
}

type ChargeRequest struct {
	Amount int64 `json:"amount"`
}
