package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/cjsarkii/personal-office-license/internal/model"
	"github.com/go-sql-driver/mysql"
)

const (
	licenseKeyAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // 혼동 쉬운 0, 1, O, I, L 제외
	maxKeyGenAttempts  = 3
)

// OrderStore는 주문 생성, 주문 목록 조회, 환불 트랜잭션을 담당한다.
type OrderStore struct {
	db *sql.DB
}

func NewOrderStore(db *sql.DB) *OrderStore {
	return &OrderStore{db: db}
}

// CreateOrder는 단일 트랜잭션 안에서 중복 결제 차단, 포인트·재고 차감, 주문·CD-Key 발급을 처리한다.
// 반환값 replayed가 true면 기존 주문 결과를 재응답(중복 결제 차단)했음을 뜻한다.
func (s *OrderStore) CreateOrder(ctx context.Context, userID uint64, productCode, idempotencyKey string) (*model.CreateOrderResponse, bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, false, err
	}
	defer tx.Rollback()

	// 1) 본인 지갑 행 잠금 (같은 회원의 동시 구매 요청을 여기서 줄 세움)
	var currentBalance int64
	err = tx.QueryRowContext(ctx,
		"SELECT balance FROM wallets WHERE user_id = ? FOR UPDATE",
		userID,
	).Scan(&currentBalance)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, false, model.ErrWalletNotFound
		}
		return nil, false, err
	}

	// 2) 동일한 Idempotency-Key로 이미 처리된 주문이 있는지 확인
	var existing model.CreateOrderResponse
	var existingProductCode string
	lookupQuery := `
		SELECT o.id, o.product_code, lk.license_key, p.product_family, p.product_name
		FROM orders o
		INNER JOIN license_keys lk ON lk.order_id = o.id
		INNER JOIN products p ON p.product_code = o.product_code
		WHERE o.user_id = ? AND o.idempotency_key = ?
	`
	err = tx.QueryRowContext(ctx, lookupQuery, userID, idempotencyKey).Scan(
		&existing.OrderID,
		&existingProductCode,
		&existing.Key,
		&existing.ProductFamily,
		&existing.ProductName,
	)
	if err == nil {
		if existingProductCode != productCode {
			return nil, false, model.ErrIdempotencyConflict
		}
		existing.RemainingBalance = currentBalance
		return &existing, true, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, false, err
	}

	// 동일 상품 활성 키(UNUSED · ACTIVATED) 보유 여부 확인 (환불 REVOKED는 제외)
	var activeKeyID uint64
	ownedQuery := `
		SELECT id
		FROM license_keys
		WHERE user_id = ? AND product_code = ? AND status IN ('UNUSED', 'ACTIVATED')
		LIMIT 1
	`
	err = tx.QueryRowContext(ctx, ownedQuery, userID, productCode).Scan(&activeKeyID)
	if err == nil {
		return nil, false, model.ErrAlreadyOwnedProduct
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, false, err
	}

	// 3) 상품 행 잠금 및 가격·재고 조회 (잠금 순서: wallets -> products 고정)
	var productFamily, productName string
	var price int64
	var stock int
	productQuery := `
		SELECT product_family, product_name, price, stock
		FROM products
		WHERE product_code = ?
		FOR UPDATE
	`
	err = tx.QueryRowContext(ctx, productQuery, productCode).Scan(&productFamily, &productName, &price, &stock)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, false, model.ErrProductNotFound
		}
		return nil, false, err
	}

	// 4) 재고 및 보유 포인트 검증
	if stock <= 0 {
		return nil, false, model.ErrOutOfStock
	}
	if currentBalance < price {
		return nil, false, model.ErrInsufficientBalance
	}

	// 5) 포인트 차감 및 상품 재고 1개 차감
	newBalance := currentBalance - price
	if _, err := tx.ExecContext(ctx, "UPDATE wallets SET balance = ? WHERE user_id = ?", newBalance, userID); err != nil {
		return nil, false, err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE products SET stock = stock - 1 WHERE product_code = ?", productCode); err != nil {
		return nil, false, err
	}

	// 6) 주문 기록 저장
	orderQuery := `
		INSERT INTO orders (user_id, product_code, price, status, idempotency_key)
		VALUES (?, ?, ?, 'PAID', ?)
	`
	res, err := tx.ExecContext(ctx, orderQuery, userID, productCode, price, idempotencyKey)
	if err != nil {
		return nil, false, err
	}
	orderID, err := res.LastInsertId()
	if err != nil {
		return nil, false, err
	}

	// 7) CD-Key 생성 및 저장 (극히 드문 키 충돌 시 최대 3회 재시도)
	licenseKey, err := insertUniqueLicenseKey(ctx, tx, uint64(orderID), userID, productCode, productFamily)
	if err != nil {
		return nil, false, err
	}

	// 8) 4개 테이블 변경 사항을 한 번에 확정
	if err := tx.Commit(); err != nil {
		return nil, false, err
	}

	return &model.CreateOrderResponse{
		OrderID:          uint64(orderID),
		Key:              licenseKey,
		ProductFamily:    productFamily,
		ProductName:      productName,
		RemainingBalance: newBalance,
	}, false, nil
}

// ListOrdersByUser는 로그인한 회원의 주문 및 CD-Key 목록을 최신순으로 조회한다.
func (s *OrderStore) ListOrdersByUser(ctx context.Context, userID uint64) ([]model.OrderItem, error) {
	query := `
		SELECT o.id, lk.license_key, o.product_code, p.product_family, p.product_name,
		       o.price, o.status, lk.status, o.created_at
		FROM orders o
		INNER JOIN license_keys lk ON lk.order_id = o.id
		INNER JOIN products p ON p.product_code = o.product_code
		WHERE o.user_id = ?
		ORDER BY o.created_at DESC, o.id DESC
	`
	rows, err := s.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := make([]model.OrderItem, 0)
	for rows.Next() {
		var item model.OrderItem
		var createdAt time.Time
		err := rows.Scan(
			&item.OrderID,
			&item.Key,
			&item.ProductCode,
			&item.ProductFamily,
			&item.ProductName,
			&item.Price,
			&item.OrderStatus,
			&item.Status,
			&createdAt,
		)
		if err != nil {
			return nil, err
		}
		item.CreatedAt = createdAt.Format("2006-01-02 15:04:05")
		orders = append(orders, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return orders, nil
}

// RefundOrder는 본인 소유 미사용(UNUSED) CD-Key를 환불하고 포인트·재고를 복구한다.
func (s *OrderStore) RefundOrder(ctx context.Context, userID uint64, key string) (*model.RefundOrderResponse, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// 1) 본인 지갑 행 잠금 (wallets -> license_keys -> orders -> products 순서 고정)
	var currentBalance int64
	err = tx.QueryRowContext(ctx,
		"SELECT balance FROM wallets WHERE user_id = ? FOR UPDATE",
		userID,
	).Scan(&currentBalance)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrWalletNotFound
		}
		return nil, err
	}

	// 2) CD-Key 행 잠금 후 소유자 일치 -> 미사용(UNUSED) 순서로 검증
	var licenseID, orderID, ownerID uint64
	var productCode, keyStatus string
	keyQuery := `
		SELECT id, order_id, user_id, product_code, status
		FROM license_keys
		WHERE license_key = ?
		FOR UPDATE
	`
	err = tx.QueryRowContext(ctx, keyQuery, key).Scan(&licenseID, &orderID, &ownerID, &productCode, &keyStatus)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrLicenseNotFound
		}
		return nil, err
	}

	if ownerID != userID {
		return nil, model.ErrRefundNotOwner
	}

	switch keyStatus {
	case "UNUSED":
		// 환불 가능 상태
	case "ACTIVATED":
		return nil, model.ErrRefundActivatedKey
	case "REVOKED":
		return nil, model.ErrOrderAlreadyRefunded
	default:
		return nil, errors.New("환불할 수 없는 라이선스 상태입니다.")
	}

	// 3) 연결된 주문 행 잠금 후 결제 금액 스냅샷 및 PAID 상태 확인
	var orderPrice int64
	var orderStatus string
	orderQuery := `
		SELECT price, status
		FROM orders
		WHERE id = ?
		FOR UPDATE
	`
	if err := tx.QueryRowContext(ctx, orderQuery, orderID).Scan(&orderPrice, &orderStatus); err != nil {
		return nil, err
	}
	if orderStatus != "PAID" {
		return nil, model.ErrOrderAlreadyRefunded
	}

	// 4) 재고 복구 · 포인트 복구 · 주문 REFUNDED · 키 REVOKED 일괄 반영 후 확정
	if _, err := tx.ExecContext(ctx, "UPDATE products SET stock = stock + 1 WHERE product_code = ?", productCode); err != nil {
		return nil, err
	}

	newBalance := currentBalance + orderPrice
	if _, err := tx.ExecContext(ctx, "UPDATE wallets SET balance = ? WHERE user_id = ?", newBalance, userID); err != nil {
		return nil, err
	}

	if _, err := tx.ExecContext(ctx, "UPDATE orders SET status = 'REFUNDED', refunded_at = NOW() WHERE id = ?", orderID); err != nil {
		return nil, err
	}

	if _, err := tx.ExecContext(ctx, "UPDATE license_keys SET status = 'REVOKED', revoked_at = NOW() WHERE id = ?", licenseID); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &model.RefundOrderResponse{
		OrderID:          orderID,
		Key:              key,
		RefundedAmount:   orderPrice,
		RemainingBalance: newBalance,
	}, nil
}

// insertUniqueLicenseKey는 무작위 CD-Key를 만들어 license_keys에 저장한다.
func insertUniqueLicenseKey(ctx context.Context, tx *sql.Tx, orderID, userID uint64, productCode, productFamily string) (string, error) {
	keyQuery := `
		INSERT INTO license_keys (license_key, order_id, user_id, product_code, status)
		VALUES (?, ?, ?, ?, 'UNUSED')
	`
	for attempt := 0; attempt < maxKeyGenAttempts; attempt++ {
		key, err := generateLicenseKey(productFamily)
		if err != nil {
			return "", err
		}

		if _, err := tx.ExecContext(ctx, keyQuery, key, orderID, userID, productCode); err != nil {
			var mysqlErr *mysql.MySQLError
			if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 && strings.Contains(mysqlErr.Message, "uk_license_keys_key") {
				continue
			}
			return "", err
		}
		return key, nil
	}
	return "", errors.New("CD-Key 발급 재시도 횟수를 초과했습니다.")
}

// generateLicenseKey는 {제품군}-XXXX-XXXX-XXXX 형식의 무작위 CD-Key를 생성한다.
func generateLicenseKey(productFamily string) (string, error) {
	max := big.NewInt(int64(len(licenseKeyAlphabet)))
	parts := make([]string, 3)

	for i := 0; i < 3; i++ {
		buf := make([]byte, 4)
		for j := 0; j < 4; j++ {
			n, err := rand.Int(rand.Reader, max)
			if err != nil {
				return "", err
			}
			buf[j] = licenseKeyAlphabet[n.Int64()]
		}
		parts[i] = string(buf)
	}

	return fmt.Sprintf("%s-%s-%s-%s", productFamily, parts[0], parts[1], parts[2]), nil
}
