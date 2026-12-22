package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/cjsarkii/personal-office-license/internal/model"
)

const (
	minChargeAmount  int64 = 1_000       // 1회 최소 충전 금액 (1천 원)
	maxChargeAmount  int64 = 1_000_000   // 1회 최대 충전 금액 (100만 원)
	chargeAmountUnit int64 = 1_000       // 충전 금액 단위 (1천 원 단위)
	maxWalletBalance int64 = 100_000_000 // 보유 가능한 최대 포인트 (1억 원)
)

// WalletStore는 회원 지갑(wallets) 조회와 충전을 담당한다.
type WalletStore struct {
	db *sql.DB
}

func NewWalletStore(db *sql.DB) *WalletStore {
	return &WalletStore{db: db}
}

func (s *WalletStore) GetBalance(ctx context.Context, userID uint64) (int64, error) {
	var balance int64
	err := s.db.QueryRowContext(ctx, "SELECT balance FROM wallets WHERE user_id = ?", userID).Scan(&balance)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, model.ErrWalletNotFound
		}
		return 0, err
	}
	return balance, nil
}

// Charge는 트랜잭션과 행 잠금(FOR UPDATE)으로 특정 회원의 포인트를 안전하게 충전한다.
func (s *WalletStore) Charge(ctx context.Context, userID uint64, amount int64) (int64, error) {
	if amount < minChargeAmount || amount > maxChargeAmount {
		return 0, model.ErrInvalidChargeAmount
	}
	if amount%chargeAmountUnit != 0 {
		return 0, model.ErrInvalidChargeUnit
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var currentBalance int64
	err = tx.QueryRowContext(ctx, "SELECT balance FROM wallets WHERE user_id = ? FOR UPDATE", userID).Scan(&currentBalance)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, model.ErrWalletNotFound
		}
		return 0, err
	}

	newBalance := currentBalance + amount
	if newBalance > maxWalletBalance {
		return 0, model.ErrExceedMaxBalance
	}

	if _, err := tx.ExecContext(ctx, "UPDATE wallets SET balance = ? WHERE user_id = ?", newBalance, userID); err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return newBalance, nil
}
