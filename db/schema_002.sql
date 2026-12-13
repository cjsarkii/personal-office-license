-- 로그인 유지 상태를 서버(DB)에서 관리하기 위한 세션 테이블
-- Go 메모리가 아닌 DB에 저장해 서버 재시작이나 다중 서버 환경에서도 로그인을 유지

CREATE TABLE IF NOT EXISTS sessions (
    session_id CHAR(64)        NOT NULL,                                    -- 무작위 32바이트를 16진수로 변환한 64자 세션 열쇠 (쿠키에 전달)
    user_id    BIGINT UNSIGNED NOT NULL,                                    -- 로그인한 회원 고유 번호 (users.id 참조)
    expires_at DATETIME        NOT NULL,                                    -- 세션 만료 시각 (지나면 인증 차단)
    created_at DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,          -- 세션 생성 일시

    PRIMARY KEY (session_id),                                               -- 기본 키: 쿠키로 들어온 세션 열쇠 빠른 조회
    KEY idx_sessions_user_id (user_id),                                     -- 특정 회원의 세션 목록 조회용 인덱스
    KEY idx_sessions_expires_at (expires_at),                               -- 만료된 세션 일괄 정리용 인덱스
    CONSTRAINT fk_sessions_user_id
        FOREIGN KEY (user_id) REFERENCES users (id)
        ON DELETE CASCADE                                                   -- 회원 삭제 시 연결된 세션도 함께 자동 삭제
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;