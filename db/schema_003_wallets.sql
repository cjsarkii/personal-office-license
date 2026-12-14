-- 회원별 가상 포인트 지갑 테이블
-- 회원 1명당 지갑 1개를 가지며, 포인트 충전·상품 구매·환불 시 잔액을 관리한다.
CREATE TABLE IF NOT EXISTS wallets (
    user_id BIGINT UNSIGNED NOT NULL,                           -- 지갑 소유 회원 번호 (users.id 참조, 1인 1지갑 보장을 위해 기본 키로 사용)
    balance BIGINT NOT NULL DEFAULT 0,                          -- 현재 보유 포인트 (원 단위, Go int64와 맞추기 위해 BIGINT 사용, 기본값 0원)
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,     -- 지갑 생성 일시
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
        ON UPDATE CURRENT_TIMESTAMP,                            -- 잔액이 마지막으로 변경된 일시 (UPDATE 시 자동 갱신)

    PRIMARY KEY (user_id),                                      -- 회원당 지갑 1개만 허용 및 user_id 기준 빠른 조회
    CONSTRAINT chk_wallets_balance
        CHECK (balance >= 0),                                   -- 포인트 잔액이 0원 미만(음수)으로 내려가는 것을 DB 차원에서 차단
    CONSTRAINT fk_wallets_user_id
        FOREIGN KEY (user_id) REFERENCES users (id)
        ON DELETE CASCADE                                       -- 회원이 삭제되면 해당 지갑 행도 함께 삭제
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;