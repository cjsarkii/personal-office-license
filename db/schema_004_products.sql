-- 004. 상품 및 재고(products) 테이블 생성 및 초기 9종 상품 등록
-- 목적: 퍼스널 오피스 3종(WORD, CELL, POINT) × 3에디션(STD, PRO, ENT)의
--       공식 가격과 실시간 잔여 재고를 DB에서 단일 기준으로 관리한다.
-- 참고: 주문(orders) 시 이 테이블의 가격과 재고를 확인·차감하며,
--       재고가 음수로 떨어지지 않도록 DB 차원에서 차단한다.

CREATE TABLE products (
    product_code   VARCHAR(30)  NOT NULL,                       -- 상품 고유 코드 (예: WORD-STD, 주문·조회 기준 키)
    product_family VARCHAR(20)  NOT NULL,                       -- 제품군 코드 (WORD, CELL, POINT)
    tier           VARCHAR(10)  NOT NULL,                       -- 에디션 등급 (STD, PRO, ENT)
    product_name   VARCHAR(100) NOT NULL,                       -- 화면 표시용 상품명 (예: 퍼스널워드 스탠다드)
    price          BIGINT       NOT NULL,                       -- 판매 가격 (원 단위, Go int64·wallets.balance와 타입 일치)
    stock          INT          NOT NULL DEFAULT 0,             -- 잔여 재고 수량 (구매 시 1 감소, 환불 시 1 복구)
    sort_order     INT          NOT NULL DEFAULT 0,             -- 스토어 화면 노출 순서 (STD -> PRO -> ENT 순 보장)
    created_at     DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP, -- 상품 등록 일시
    updated_at     DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP, -- 가격·재고 변경 시 자동 갱신

    PRIMARY KEY (product_code),                                 -- 상품 코드를 기본 키로 지정해 중복 등록 방지
    KEY idx_products_family_sort (product_family, sort_order),  -- 제품군별 정렬 조회 속도 향상

    CONSTRAINT chk_products_family CHECK (product_family IN ('WORD', 'CELL', 'POINT')), -- 허용된 제품군 3종만 저장
    CONSTRAINT chk_products_tier   CHECK (tier IN ('STD', 'PRO', 'ENT')),               -- 허용된 등급 3종만 저장
    CONSTRAINT chk_products_price  CHECK (price >= 0),                                  -- 음수 가격 등록 방지
    CONSTRAINT chk_products_stock  CHECK (stock >= 0)                                   -- 음수 재고 발생 DB 차원 차단
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 초기 9종 상품 및 테스트용 기본 재고(각 10개) 등록
INSERT INTO products (product_code, product_family, tier, product_name, price, stock, sort_order) VALUES
    ('WORD-STD',  'WORD',  'STD', '퍼스널워드 스탠다드',       19000,  10, 1),
    ('WORD-PRO',  'WORD',  'PRO', '퍼스널워드 프로',           49000,  10, 2),
    ('WORD-ENT',  'WORD',  'ENT', '퍼스널워드 엔터프라이즈',   119000, 10, 3),
    ('CELL-STD',  'CELL',  'STD', '퍼스널셀 스탠다드',         24000,  10, 4),
    ('CELL-PRO',  'CELL',  'PRO', '퍼스널셀 프로',             59000,  10, 5),
    ('CELL-ENT',  'CELL',  'ENT', '퍼스널셀 엔터프라이즈',     139000, 10, 6),
    ('POINT-STD', 'POINT', 'STD', '퍼스널포인트 스탠다드',     19000,  10, 7),
    ('POINT-PRO', 'POINT', 'PRO', '퍼스널포인트 프로',         49000,  10, 8),
    ('POINT-ENT', 'POINT', 'ENT', '퍼스널포인트 엔터프라이즈', 119000, 10, 9);