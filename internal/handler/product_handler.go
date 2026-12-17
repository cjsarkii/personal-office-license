package handler

import (
	"net/http"

	"github.com/cjsarkii/personal-office-license/internal/model"
	"github.com/cjsarkii/personal-office-license/internal/store"
)

// ProductHandler는 상품 목록 및 재고 조회 요청을 처리한다.
type ProductHandler struct {
	store *store.ProductStore
}

func NewProductHandler(productStore *store.ProductStore) *ProductHandler {
	return &ProductHandler{store: productStore}
}

// HandleListProducts는 GET /api/products 요청을 처리한다.
func (h *ProductHandler) HandleListProducts(w http.ResponseWriter, r *http.Request) {
	products, err := h.store.ListProducts()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "상품 목록 조회 중 오류가 발생했습니다.")
		return
	}

	writeJSON(w, http.StatusOK, model.ProductListResponse{Products: products})
}
