package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
)

const (
	maxChargeAmount  int64 = 1_000_000   // 1회 최대 충전 금액 (100만 원)
	maxWalletBalance int64 = 100_000_000 // 보유 가능한 최대 포인트 (1억 원)
)

var (
	ErrInvalidChargeAmount = errors.New("충전 금액은 1원 이상 1,000,000원 이하여야 합니다.")
	ErrExceedMaxBalance    = errors.New("보유 가능한 최대 포인트(100,000,000원)를 초과합니다.")
	ErrWalletNotFound      = errors.New("지갑 정보를 찾을 수 없습니다.")
)

// 1. 저장소 계층: MariaDB wallets 테이블 조회·충전 담당
type WalletStore struct {
	db *sql.DB
}

func NewWalletStore(db *sql.DB) *WalletStore {
	return &WalletStore{db: db}
}

// GetBalance는 특정 회원의 현재 포인트 잔액을 조회한다.
func (s *WalletStore) GetBalance(userID uint64) (int64, error) {
	var balance int64
	err := s.db.QueryRow("SELECT balance FROM wallets WHERE user_id = ?", userID).Scan(&balance)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrWalletNotFound
		}
		return 0, err
	}
	return balance, nil
}

// Charge는 트랜잭션과 행 잠금(FOR UPDATE)으로 특정 회원의 포인트를 안전하게 충전한다.
func (s *WalletStore) Charge(userID uint64, amount int64) (int64, error) {
	if amount <= 0 || amount > maxChargeAmount {
		return 0, ErrInvalidChargeAmount
	}

	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var currentBalance int64
	err = tx.QueryRow("SELECT balance FROM wallets WHERE user_id = ? FOR UPDATE", userID).Scan(&currentBalance)
	// err = tx.QueryRow("SELECT balance FROM wallets WHERE user_id = ?", userID).Scan(&currentBalance)
	// ==> FOR UPDATE에 따른 db내 데이터 변경 동시성 비교코드
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrWalletNotFound
		}
		return 0, err
	}

	newBalance := currentBalance + amount
	if newBalance > maxWalletBalance {
		return 0, ErrExceedMaxBalance
	}

	if _, err := tx.Exec("UPDATE wallets SET balance = ? WHERE user_id = ?", newBalance, userID); err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return newBalance, nil
}

// 2. JSON 주고받기용 구조체
type walletResponse struct {
	Balance int64 `json:"balance"`
}

type chargeRequest struct {
	Amount int64 `json:"amount"`
}

type errorResponse struct {
	Error string `json:"error"`
}

// 3. 공통 JSON 응답 보조 함수 (auth.go에서도 함께 사용)
func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorResponse{Error: msg})
}

// 4. 핸들러 계층: 로그인 세션 확인·요청 검사·JSON 응답 담당
type WalletHandler struct {
	store     *WalletStore
	authStore *AuthStore
}

func NewWalletHandler(store *WalletStore, authStore *AuthStore) *WalletHandler {
	return &WalletHandler{
		store:     store,
		authStore: authStore,
	}
}

// authenticate는 요청 쿠키의 session_id로 로그인한 회원을 확인한다.
func (h *WalletHandler) authenticate(w http.ResponseWriter, r *http.Request) (*userRecord, bool) {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil || cookie.Value == "" {
		writeError(w, http.StatusUnauthorized, "로그인이 필요합니다.")
		return nil, false
	}

	user, err := h.authStore.FindUserBySessionID(cookie.Value)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			clearSessionCookie(w)
			writeError(w, http.StatusUnauthorized, "로그인이 만료되었거나 유효하지 않습니다.")
			return nil, false
		}
		writeError(w, http.StatusInternalServerError, "로그인 상태 확인 중 오류가 발생했습니다.")
		return nil, false
	}

	return user, true
}

// HandleGetWallet은 GET /api/wallet 요청을 처리한다.
func (h *WalletHandler) HandleGetWallet(w http.ResponseWriter, r *http.Request) {
	user, ok := h.authenticate(w, r)
	if !ok {
		return
	}

	balance, err := h.store.GetBalance(user.ID)
	if err != nil {
		if errors.Is(err, ErrWalletNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "포인트 조회 중 오류가 발생했습니다.")
		return
	}

	writeJSON(w, http.StatusOK, walletResponse{Balance: balance})
}

// HandleChargeWallet은 POST /api/wallet/charge 요청을 처리한다.
func (h *WalletHandler) HandleChargeWallet(w http.ResponseWriter, r *http.Request) {
	user, ok := h.authenticate(w, r)
	if !ok {
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	var req chargeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "잘못된 JSON 형식입니다.")
		return
	}

	balance, err := h.store.Charge(user.ID, req.Amount)
	if err != nil {
		if errors.Is(err, ErrInvalidChargeAmount) || errors.Is(err, ErrExceedMaxBalance) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if errors.Is(err, ErrWalletNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "포인트 충전 중 오류가 발생했습니다.")
		return
	}

	writeJSON(w, http.StatusOK, walletResponse{Balance: balance})
}
