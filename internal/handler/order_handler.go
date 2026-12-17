package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/cjsarkii/personal-office-license/internal/model"
	"github.com/cjsarkii/personal-office-license/internal/store"
)

const maxIdempotencyKeyLen = 100

// OrderHandler는 상품 구매, 내 주문 조회, 주문 환불 요청을 처리한다.
type OrderHandler struct {
	store     *store.OrderStore
	authStore *store.AuthStore
}

func NewOrderHandler(orderStore *store.OrderStore, authStore *store.AuthStore) *OrderHandler {
	return &OrderHandler{
		store:     orderStore,
		authStore: authStore,
	}
}

// HandleCreateOrder는 POST /api/orders 요청을 처리한다.
func (h *OrderHandler) HandleCreateOrder(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticateRequest(w, r, h.authStore)
	if !ok {
		return
	}

	idempotencyKey := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if idempotencyKey == "" || len(idempotencyKey) > maxIdempotencyKeyLen {
		writeError(w, http.StatusBadRequest, "유효한 Idempotency-Key 헤더가 필요합니다.")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	var req model.CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "잘못된 JSON 형식입니다.")
		return
	}

	productCode := strings.TrimSpace(req.ProductCode)
	if productCode == "" {
		writeError(w, http.StatusBadRequest, "상품 코드를 입력해 주세요.")
		return
	}

	result, replayed, err := h.store.CreateOrder(user.ID, productCode, idempotencyKey)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrWalletNotFound), errors.Is(err, model.ErrProductNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, model.ErrInsufficientBalance):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, model.ErrOutOfStock), errors.Is(err, model.ErrIdempotencyConflict):
			writeError(w, http.StatusConflict, err.Error())
		default:
			log.Printf("주문 처리 중 DB 오류 (user_id=%d, product_code=%s): %v", user.ID, productCode, err)
			writeError(w, http.StatusInternalServerError, "주문 처리 중 오류가 발생했습니다.")
		}
		return
	}

	status := http.StatusCreated
	if replayed {
		status = http.StatusOK
	}
	writeJSON(w, status, result)
}

// HandleListOrders는 GET /api/orders 요청을 처리한다.
func (h *OrderHandler) HandleListOrders(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticateRequest(w, r, h.authStore)
	if !ok {
		return
	}

	orders, err := h.store.ListOrdersByUser(user.ID)
	if err != nil {
		log.Printf("주문 목록 조회 중 DB 오류 (user_id=%d): %v", user.ID, err)
		writeError(w, http.StatusInternalServerError, "주문 목록 조회 중 오류가 발생했습니다.")
		return
	}

	writeJSON(w, http.StatusOK, model.OrderListResponse{Orders: orders})
}

// HandleRefundOrder는 POST /api/orders/refund 요청을 처리한다.
func (h *OrderHandler) HandleRefundOrder(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticateRequest(w, r, h.authStore)
	if !ok {
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	var req model.RefundOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "잘못된 JSON 형식입니다.")
		return
	}

	key := strings.ToUpper(strings.TrimSpace(req.Key))
	if key == "" || len(key) > maxLicenseKeyLen {
		writeError(w, http.StatusBadRequest, "환불할 CD-Key를 올바르게 입력해 주세요.")
		return
	}

	result, err := h.store.RefundOrder(user.ID, key)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrLicenseNotFound), errors.Is(err, model.ErrWalletNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, model.ErrRefundNotOwner):
			writeError(w, http.StatusForbidden, err.Error())
		case errors.Is(err, model.ErrRefundActivatedKey), errors.Is(err, model.ErrOrderAlreadyRefunded):
			writeError(w, http.StatusConflict, err.Error())
		default:
			log.Printf("주문 환불 중 DB 오류 (user_id=%d): %v", user.ID, err)
			writeError(w, http.StatusInternalServerError, "주문 환불 처리 중 오류가 발생했습니다.")
		}
		return
	}

	writeJSON(w, http.StatusOK, result)
}
