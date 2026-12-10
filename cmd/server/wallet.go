package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"sync"
)

var ErrInvalidChargeAmount = errors.New("충전 금액은 1원 이상이어야 합니다")

// 1. 저장소 계층: 포인트 상태와 동시성 보호만 책임
type WalletStore struct {
	mu      sync.Mutex
	balance int
}

func NewWalletStore() *WalletStore {
	return &WalletStore{}
}

func (s *WalletStore) Balance() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.balance
}

func (s *WalletStore) Charge(amount int) (int, error) {
	// Guard Clause: 락을 잡기 전에 잘못된 입력을 먼저 걸러냄
	if amount <= 0 {
		return 0, ErrInvalidChargeAmount
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.balance += amount
	return s.balance, nil
}

// 2. DTO (JSON 입출력 구조체)
type walletResponse struct {
	Balance int `json:"balance"`
}

type chargeRequest struct {
	Amount int `json:"amount"`
}

type errorResponse struct {
	Error string `json:"error"`
}

// 3. 공통 JSON 응답 헬퍼
func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorResponse{Error: msg})
}

// 4. 핸들러 계층: HTTP 요청 파싱·검증·응답만 책임
type WalletHandler struct {
	store *WalletStore
}

func NewWalletHandler(store *WalletStore) *WalletHandler {
	return &WalletHandler{store: store}
}

func (h *WalletHandler) HandleGetWallet(w http.ResponseWriter, r *http.Request) {
	balance := h.store.Balance()
	writeJSON(w, http.StatusOK, walletResponse{Balance: balance})
}

func (h *WalletHandler) HandleChargeWallet(w http.ResponseWriter, r *http.Request) {
	var req chargeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "잘못된 JSON 형식입니다")
		return
	}

	balance, err := h.store.Charge(req.Amount)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, walletResponse{Balance: balance})
}
