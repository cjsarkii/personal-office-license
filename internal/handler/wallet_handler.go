package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/cjsarkii/personal-office-license/internal/model"
	"github.com/cjsarkii/personal-office-license/internal/store"
)

// WalletHandler는 지갑 조회 및 포인트 충전 요청을 처리한다.
type WalletHandler struct {
	store     *store.WalletStore
	authStore *store.AuthStore
}

func NewWalletHandler(walletStore *store.WalletStore, authStore *store.AuthStore) *WalletHandler {
	return &WalletHandler{
		store:     walletStore,
		authStore: authStore,
	}
}

// HandleGetWallet은 GET /api/wallet 요청을 처리한다.
func (h *WalletHandler) HandleGetWallet(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticateRequest(w, r, h.authStore)
	if !ok {
		return
	}

	balance, err := h.store.GetBalance(user.ID)
	if err != nil {
		if errors.Is(err, model.ErrWalletNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "포인트 조회 중 오류가 발생했습니다.")
		return
	}

	writeJSON(w, http.StatusOK, model.WalletResponse{Balance: balance})
}

// HandleChargeWallet은 POST /api/wallet/charge 요청을 처리한다.
func (h *WalletHandler) HandleChargeWallet(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticateRequest(w, r, h.authStore)
	if !ok {
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	var req model.ChargeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "잘못된 JSON 형식입니다.")
		return
	}

	balance, err := h.store.Charge(user.ID, req.Amount)
	if err != nil {
		if errors.Is(err, model.ErrInvalidChargeAmount) || errors.Is(err, model.ErrExceedMaxBalance) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if errors.Is(err, model.ErrWalletNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "포인트 충전 중 오류가 발생했습니다.")
		return
	}

	writeJSON(w, http.StatusOK, model.WalletResponse{Balance: balance})
}
