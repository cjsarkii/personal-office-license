-- orders: 회원의 상품 구매 이력, 중복 결제 방지 키, 환불 상태를 관리하는 테이블
-- 구매 시점의 결제 금액을 별도로 보관해 추후 상품 가격이 변경되어도 정확한 환불 금액을 보장한다.
CREATE TABLE IF NOT EXISTS orders (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,        -- 주문 고유 번호 (PK)
    user_id BIGINT UNSIGNED NOT NULL,                  -- 구매한 회원 고유 번호 (users.id 참조)
    product_code VARCHAR(30) NOT NULL,                 -- 구매한 상품 코드 (products.product_code 참조)
    price BIGINT NOT NULL,                             -- 구매 당시 결제 금액 (원 단위, Go int64와 일치)
    status VARCHAR(20) NOT NULL DEFAULT 'PAID',        -- 주문 상태 (PAID: 결제 완료, REFUNDED: 환불 완료)
    idempotency_key VARCHAR(100) NOT NULL,             -- 중복 결제 방지 키 (요청 헤더 Idempotency-Key 저장)
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, -- 주문 결제 일시
    refunded_at DATETIME NULL DEFAULT NULL,            -- 환불 완료 일시 (환불 전에는 NULL)

    PRIMARY KEY (id),                                  -- 주문 번호 기준 빠른 조회 및 식별
    UNIQUE KEY uk_orders_user_idempotency (user_id, idempotency_key), -- 같은 회원의 동일 요청 중복 결제 차단
    KEY idx_orders_user_created (user_id, created_at), -- 회원별 주문 목록 최신순 조회용 인덱스

    CONSTRAINT fk_orders_user_id
        FOREIGN KEY (user_id) REFERENCES users (id)
        ON DELETE RESTRICT,                            -- 주문 이력이 있는 회원의 임의 삭제 방지
    CONSTRAINT fk_orders_product_code
        FOREIGN KEY (product_code) REFERENCES products (product_code)
        ON DELETE RESTRICT,                            -- 판매 이력이 있는 상품의 임의 삭제 방지
    CONSTRAINT chk_orders_price
        CHECK (price >= 0),                            -- 음수 결제 금액 저장 차단
    CONSTRAINT chk_orders_status
        CHECK (status IN ('PAID', 'REFUNDED'))         -- 허용된 주문 상태값 외 오타·변조 차단
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;