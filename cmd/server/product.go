package main

import (
	"database/sql"
	"net/http"
)

// 1. JSON 주고받기용 구조체
type productItem struct {
	ProductCode   string `json:"product_code"`
	ProductFamily string `json:"product_family"`
	Tier          string `json:"tier"`
	ProductName   string `json:"product_name"`
	Price         int64  `json:"price"`
	Stock         int    `json:"stock"`
}

type productListResponse struct {
	Products []productItem `json:"products"`
}

// 2. 저장소 계층: MariaDB products 테이블 조회 담당
type ProductStore struct {
	db *sql.DB
}

func NewProductStore(db *sql.DB) *ProductStore {
	return &ProductStore{db: db}
}

// ListProducts는 9종 상품 목록과 현재 재고를 노출 순서대로 조회한다.
func (s *ProductStore) ListProducts() ([]productItem, error) {
	rows, err := s.db.Query(`
		SELECT product_code, product_family, tier, product_name, price, stock
		FROM products
		ORDER BY sort_order ASC, product_code ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// 빈 테이블이어도 JSON이 null 대신 빈 배열([])로 내려가도록 미리 초기화
	products := make([]productItem, 0)
	for rows.Next() {
		var p productItem
		err := rows.Scan(
			&p.ProductCode,
			&p.ProductFamily,
			&p.Tier,
			&p.ProductName,
			&p.Price,
			&p.Stock,
		)
		if err != nil {
			return nil, err
		}
		products = append(products, p)
	}

	// 반복문 도중 연결 끊김 등으로 발생한 숨은 오류 확인
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

// 3. 핸들러 계층: 상품 목록 조회 요청 처리 및 JSON 응답 담당
type ProductHandler struct {
	store *ProductStore
}

func NewProductHandler(store *ProductStore) *ProductHandler {
	return &ProductHandler{store: store}
}

// HandleListProducts는 GET /api/products 요청을 처리한다.
func (h *ProductHandler) HandleListProducts(w http.ResponseWriter, r *http.Request) {
	products, err := h.store.ListProducts()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "상품 목록 조회 중 오류가 발생했습니다.")
		return
	}

	writeJSON(w, http.StatusOK, productListResponse{Products: products})
}
