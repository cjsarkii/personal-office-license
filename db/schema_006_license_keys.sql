-- license_keys: 주문 완료 시 발급되는 CD-Key와 정품 인증·환불 회수 상태를 관리하는 테이블
-- 주문 1건당 CD-Key 1개가 연결되며, 키 상태 조회·프로그램별 정품 인증·환불 회수의 기준이 된다.
CREATE TABLE IF NOT EXISTS license_keys (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,        -- 라이선스 고유 번호 (PK)
    license_key VARCHAR(50) NOT NULL,                  -- 발급된 CD-Key 문자열 (예: WORD-A1B2-C3D4-E5F6)
    order_id BIGINT UNSIGNED NOT NULL,                 -- 발급 근거가 된 주문 번호 (orders.id 참조)
    user_id BIGINT UNSIGNED NOT NULL,                  -- 키를 소유한 회원 번호 (users.id 참조)
    product_code VARCHAR(30) NOT NULL,                 -- 발급 대상 상품 코드 (products.product_code 참조)
    status VARCHAR(20) NOT NULL DEFAULT 'UNUSED',      -- 키 상태 (UNUSED: 미사용, ACTIVATED: 인증 완료, REVOKED: 환불 회수)
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, -- 키 발급 일시
    activated_at DATETIME NULL DEFAULT NULL,           -- 정품 인증 완료 일시 (미인증 시 NULL)
    revoked_at DATETIME NULL DEFAULT NULL,             -- 환불로 키가 회수된 일시 (미회수 시 NULL)

    PRIMARY KEY (id),                                  -- 라이선스 고유 번호 기준 식별
    UNIQUE KEY uk_license_keys_key (license_key),      -- 전체 시스템에서 중복 CD-Key 발급 차단 및 키 조회용
    UNIQUE KEY uk_license_keys_order_id (order_id),    -- 주문 1건당 CD-Key 1개만 발급되도록 보장
    KEY idx_license_keys_user_created (user_id, created_at), -- 마이페이지 본인 키 목록 최신순 조회용 인덱스

    CONSTRAINT fk_license_keys_order_id
        FOREIGN KEY (order_id) REFERENCES orders (id)
        ON DELETE RESTRICT,                            -- 키가 발급된 주문의 임의 삭제 방지
    CONSTRAINT fk_license_keys_user_id
        FOREIGN KEY (user_id) REFERENCES users (id)
        ON DELETE RESTRICT,                            -- 키를 보유한 회원의 임의 삭제 방지
    CONSTRAINT fk_license_keys_product_code
        FOREIGN KEY (product_code) REFERENCES products (product_code)
        ON DELETE RESTRICT,                            -- 발급된 상품 정보의 임의 삭제 방지
    CONSTRAINT chk_license_keys_status
        CHECK (status IN ('UNUSED', 'ACTIVATED', 'REVOKED')) -- 허용된 3가지 키 상태 외 저장 차단
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;