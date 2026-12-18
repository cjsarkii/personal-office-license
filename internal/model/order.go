package model

import "errors"

var (
	// 구매 처리용 고정 에러
	ErrProductNotFound     = errors.New("존재하지 않는 상품입니다.")
	ErrOutOfStock          = errors.New("재고가 부족합니다.")
	ErrInsufficientBalance = errors.New("포인트가 부족합니다.")
	ErrIdempotencyConflict = errors.New("이미 다른 상품 구매에 사용된 요청 키입니다.")
	ErrAlreadyOwnedProduct = errors.New("이미 보유 중인 상품입니다.")

	// 환불 처리용 고정 에러
	ErrRefundNotOwner       = errors.New("본인이 구매한 CD-Key만 환불할 수 있습니다.")
	ErrRefundActivatedKey   = errors.New("이미 정품 인증이 완료된 CD-Key는 환불할 수 없습니다.")
	ErrOrderAlreadyRefunded = errors.New("이미 환불 처리된 CD-Key입니다.")
)

type CreateOrderRequest struct {
	ProductCode string `json:"product_code"`
}

type CreateOrderResponse struct {
	OrderID          uint64 `json:"order_id"`
	Key              string `json:"key"`
	ProductFamily    string `json:"product_family"`
	ProductName      string `json:"product_name"`
	RemainingBalance int64  `json:"remaining_balance"`
}

type OrderItem struct {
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

type OrderListResponse struct {
	Orders []OrderItem `json:"orders"`
}

type RefundOrderRequest struct {
	Key string `json:"key"`
}

type RefundOrderResponse struct {
	OrderID          uint64 `json:"order_id"`
	Key              string `json:"key"`
	RefundedAmount   int64  `json:"refunded_amount"`
	RemainingBalance int64  `json:"remaining_balance"`
}
