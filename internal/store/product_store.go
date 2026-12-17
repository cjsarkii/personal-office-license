package store

import (
	"context"
	"database/sql"

	"github.com/cjsarkii/personal-office-license/internal/model"
)

// ProductStore는 상품 목록과 재고(products) 조회를 담당한다.
type ProductStore struct {
	db *sql.DB
}

func NewProductStore(db *sql.DB) *ProductStore {
	return &ProductStore{db: db}
}

func (s *ProductStore) ListProducts(ctx context.Context) ([]model.ProductItem, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT product_code, product_family, tier, product_name, price, stock
		FROM products
		ORDER BY sort_order ASC, product_code ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := make([]model.ProductItem, 0)
	for rows.Next() {
		var p model.ProductItem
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

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}
