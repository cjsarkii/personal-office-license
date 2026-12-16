package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
)

const (
	maxIdempotencyKeyLen = 100
	licenseKeyAlphabet   = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // 혼동 쉬운 0, 1, O, I, L 제외
	maxKeyGenAttempts    = 3
)

var (
	// 구매 처리 중 발생할 수 있는 고정 에러 정의
	ErrProductNotFound     = errors.New("존재하지 않는 상품입니다.")
	ErrOutOfStock          = errors.New("재고가 부족합니다.")
	ErrInsufficientBalance = errors.New("포인트가 부족합니다.")
	ErrIdempotencyConflict = errors.New("이미 다른 상품 구매에 사용된 요청 키입니다.")

	// 환불 처리 중 발생할 수 있는 고정 에러 정의
	ErrRefundNotOwner       = errors.New("본인이 구매한 CD-Key만 환불할 수 있습니다.")
	ErrRefundActivatedKey   = errors.New("이미 정품 인증이 완료된 CD-Key는 환불할 수 없습니다.")
	ErrOrderAlreadyRefunded = errors.New("이미 환불 처리된 CD-Key입니다.")
)

// 1. JSON 주고받기용 구조체
type createOrderRequest struct {
	ProductCode string `json:"product_code"`
}

type createOrderResponse struct {
	OrderID          uint64 `json:"order_id"`
	Key              string `json:"key"`
	ProductFamily    string `json:"product_family"`
	ProductName      string `json:"product_name"`
	RemainingBalance int64  `json:"remaining_balance"`
}

type orderItem struct {
	OrderID       uint64 `json:"order_id"`
	Key           string `json:"key"`
	ProductCode   string `json:"product_code"`
	ProductFamily string `json:"product_family"`
	ProductName   string `json:"product_name"`
	Price         int64  `json:"price"`
	OrderStatus   string `json:"order_status"`
	Status        string `json:"status"`
	CreatedAt     string `json:"created_at"`
}

type orderListResponse struct {
	Orders []orderItem `json:"orders"`
}

type refundOrderRequest struct {
	Key string `json:"key"`
}

type refundOrderResponse struct {
	OrderID          uint64 `json:"order_id"`
	Key              string `json:"key"`
	RefundedAmount   int64  `json:"refunded_amount"`
	RemainingBalance int64  `json:"remaining_balance"`
}

// 2. 저장소 계층: 주문 생성 · 포인트/재고 차감 · CD-Key 발급 담당
type OrderStore struct {
	db *sql.DB
}

func NewOrderStore(db *sql.DB) *OrderStore {
	return &OrderStore{db: db}
}

// CreateOrder는 하나의 트랜잭션 안에서 중복 요청 확인, 포인트·재고 차감, 주문 및 CD-Key 발급을 처리한다.
// 반환값 replayed가 true면 기존 주문 결과를 재응답(중복 결제 차단)했음을 뜻한다.
func (s *OrderStore) CreateOrder(userID uint64, productCode, idempotencyKey string) (*createOrderResponse, bool, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, false, err
	}
	defer tx.Rollback()

	// 1) 본인 지갑 행 잠금 (같은 회원의 동시 구매 요청을 여기서 줄 세움)
	var currentBalance int64
	err = tx.QueryRow(
		"SELECT balance FROM wallets WHERE user_id = ? FOR UPDATE",
		userID,
	).Scan(&currentBalance)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, false, ErrWalletNotFound
		}
		return nil, false, err
	}

	// 2) 동일한 Idempotency-Key로 이미 처리된 주문이 있는지 확인
	//    (1단계 wallets 행 잠금으로 같은 회원의 동시 요청이 이미 직렬화되므로 일반 SELECT 사용)
	var existing createOrderResponse
	var existingProductCode string
	lookupQuery := `
		SELECT o.id, o.product_code, lk.license_key, p.product_family, p.product_name
		FROM orders o
		INNER JOIN license_keys lk ON lk.order_id = o.id
		INNER JOIN products p ON p.product_code = o.product_code
		WHERE o.user_id = ? AND o.idempotency_key = ?
	`
	err = tx.QueryRow(lookupQuery, userID, idempotencyKey).Scan(
		&existing.OrderID,
		&existingProductCode,
		&existing.Key,
		&existing.ProductFamily,
		&existing.ProductName,
	)
	if err == nil {
		if existingProductCode != productCode {
			return nil, false, ErrIdempotencyConflict
		}
		existing.RemainingBalance = currentBalance
		return &existing, true, nil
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
	err = tx.QueryRow(productQuery, productCode).Scan(&productFamily, &productName, &price, &stock)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, false, ErrProductNotFound
		}
		return nil, false, err
	}

	// 4) 재고 및 보유 포인트 검증
	if stock <= 0 {
		return nil, false, ErrOutOfStock
	}
	if currentBalance < price {
		return nil, false, ErrInsufficientBalance
	}

	// 5) 포인트 차감 및 상품 재고 1개 차감
	newBalance := currentBalance - price
	if _, err := tx.Exec("UPDATE wallets SET balance = ? WHERE user_id = ?", newBalance, userID); err != nil {
		return nil, false, err
	}
	if _, err := tx.Exec("UPDATE products SET stock = stock - 1 WHERE product_code = ?", productCode); err != nil {
		return nil, false, err
	}

	// 6) 주문 기록 저장
	orderQuery := `
		INSERT INTO orders (user_id, product_code, price, status, idempotency_key)
		VALUES (?, ?, ?, 'PAID', ?)
	`
	res, err := tx.Exec(orderQuery, userID, productCode, price, idempotencyKey)
	if err != nil {
		return nil, false, err
	}
	orderID, err := res.LastInsertId()
	if err != nil {
		return nil, false, err
	}

	// 7) CD-Key 생성 및 저장 (극히 드문 키 충돌 시 최대 3회 재시도)
	licenseKey, err := insertUniqueLicenseKey(tx, uint64(orderID), userID, productCode, productFamily)
	if err != nil {
		return nil, false, err
	}

	// 8) 4개 테이블 변경 사항을 한 번에 확정
	if err := tx.Commit(); err != nil {
		return nil, false, err
	}

	return &createOrderResponse{
		OrderID:          uint64(orderID),
		Key:              licenseKey,
		ProductFamily:    productFamily,
		ProductName:      productName,
		RemainingBalance: newBalance,
	}, false, nil
}

// ListOrdersByUser는 로그인한 회원의 주문 및 CD-Key 목록을 최신순으로 조회한다.
func (s *OrderStore) ListOrdersByUser(userID uint64) ([]orderItem, error) {
	query := `
		SELECT o.id, lk.license_key, o.product_code, p.product_family, p.product_name,
		       o.price, o.status, lk.status, o.created_at
		FROM orders o
		INNER JOIN license_keys lk ON lk.order_id = o.id
		INNER JOIN products p ON p.product_code = o.product_code
		WHERE o.user_id = ?
		ORDER BY o.created_at DESC, o.id DESC
	`
	rows, err := s.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// 구매 내역이 없어도 JSON이 null 대신 빈 배열([])로 내려가도록 초기화
	orders := make([]orderItem, 0)
	for rows.Next() {
		var item orderItem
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

// 트랜잭션 시작 및 본인 지갑 행 잠금 (wallets -> ... -> products 순서 고정)
func (s *OrderStore) RefundOrder(userID uint64, key string) (*refundOrderResponse, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var currentBalance int64
	err = tx.QueryRow(
		"SELECT balance FROM wallets WHERE user_id = ? FOR UPDATE",
		userID,
	).Scan(&currentBalance)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrWalletNotFound
		}
		return nil, err
	}

	// CD-Key 행 잠금 후 소유자 일치 -> 미사용(UNUSED) 순서로 검증
	var licenseID, orderID, ownerID uint64
	var productCode, keyStatus string
	keyQuery := `
		SELECT id, order_id, user_id, product_code, status
		FROM license_keys
		WHERE license_key = ?
		FOR UPDATE
	`
	err = tx.QueryRow(keyQuery, key).Scan(&licenseID, &orderID, &ownerID, &productCode, &keyStatus)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrLicenseNotFound
		}
		return nil, err
	}

	if ownerID != userID {
		return nil, ErrRefundNotOwner
	}

	switch keyStatus {
	case "UNUSED":
		// 환불 가능 상태
	case "ACTIVATED":
		return nil, ErrRefundActivatedKey
	case "REVOKED":
		return nil, ErrOrderAlreadyRefunded
	default:
		return nil, errors.New("환불할 수 없는 라이선스 상태입니다.")
	}

	// 연결된 주문 행 잠금 후 결제 금액 스냅샷 및 PAID 상태 확인
	var orderPrice int64
	var orderStatus string
	orderQuery := `
		SELECT price, status
		FROM orders
		WHERE id = ?
		FOR UPDATE
	`
	if err := tx.QueryRow(orderQuery, orderID).Scan(&orderPrice, &orderStatus); err != nil {
		return nil, err
	}
	if orderStatus != "PAID" {
		return nil, ErrOrderAlreadyRefunded
	}

	// 재고 복구 · 포인트 복구 · 주문 REFUNDED · 키 REVOKED 일괄 반영 후 확정
	if _, err := tx.Exec("UPDATE products SET stock = stock + 1 WHERE product_code = ?", productCode); err != nil {
		return nil, err
	}

	newBalance := currentBalance + orderPrice
	if _, err := tx.Exec("UPDATE wallets SET balance = ? WHERE user_id = ?", newBalance, userID); err != nil {
		return nil, err
	}

	if _, err := tx.Exec("UPDATE orders SET status = 'REFUNDED', refunded_at = NOW() WHERE id = ?", orderID); err != nil {
		return nil, err
	}

	if _, err := tx.Exec("UPDATE license_keys SET status = 'REVOKED', revoked_at = NOW() WHERE id = ?", licenseID); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &refundOrderResponse{
		OrderID:          orderID,
		Key:              key,
		RefundedAmount:   orderPrice,
		RemainingBalance: newBalance,
	}, nil
}

// insertUniqueLicenseKey는 무작위 CD-Key를 만들어 license_keys에 저장한다.
func insertUniqueLicenseKey(tx *sql.Tx, orderID, userID uint64, productCode, productFamily string) (string, error) {
	keyQuery := `
		INSERT INTO license_keys (license_key, order_id, user_id, product_code, status)
		VALUES (?, ?, ?, ?, 'UNUSED')
	`
	for attempt := 0; attempt < maxKeyGenAttempts; attempt++ {
		key, err := generateLicenseKey(productFamily)
		if err != nil {
			return "", err
		}

		if _, err := tx.Exec(keyQuery, key, orderID, userID, productCode); err != nil {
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

// 3. 핸들러 계층: 로그인 확인 · 헤더/JSON 검사 · HTTP 상태 코드 응답 담당
type OrderHandler struct {
	store     *OrderStore
	authStore *AuthStore
}

func NewOrderHandler(store *OrderStore, authStore *AuthStore) *OrderHandler {
	return &OrderHandler{
		store:     store,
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

	var req createOrderRequest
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
		case errors.Is(err, ErrWalletNotFound), errors.Is(err, ErrProductNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, ErrInsufficientBalance):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, ErrOutOfStock), errors.Is(err, ErrIdempotencyConflict):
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

	writeJSON(w, http.StatusOK, orderListResponse{Orders: orders})
}

// 로그인 세션 확인 및 요청 본문·CD-Key 형식 검증
func (h *OrderHandler) HandleRefundOrder(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticateRequest(w, r, h.authStore)
	if !ok {
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	var req refundOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "잘못된 JSON 형식입니다.")
		return
	}

	key := strings.ToUpper(strings.TrimSpace(req.Key))
	if key == "" || len(key) > maxLicenseKeyLen {
		writeError(w, http.StatusBadRequest, "환불할 CD-Key를 올바르게 입력해 주세요.")
		return
	}

	// 저장소 환불 처리 호출 및 에러 유형별 HTTP 상태 코드 매핑
	result, err := h.store.RefundOrder(user.ID, key)
	if err != nil {
		switch {
		case errors.Is(err, ErrLicenseNotFound), errors.Is(err, ErrWalletNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, ErrRefundNotOwner):
			writeError(w, http.StatusForbidden, err.Error())
		case errors.Is(err, ErrRefundActivatedKey), errors.Is(err, ErrOrderAlreadyRefunded):
			writeError(w, http.StatusConflict, err.Error())
		default:
			log.Printf("주문 환불 중 DB 오류 (user_id=%d): %v", user.ID, err)
			writeError(w, http.StatusInternalServerError, "주문 환불 처리 중 오류가 발생했습니다.")
		}
		return
	}

	writeJSON(w, http.StatusOK, result)
}
