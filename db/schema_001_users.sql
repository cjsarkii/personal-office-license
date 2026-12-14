-- 회원 기본 정보와 로그인 계정을 관리하는 테이블
-- 1인 1계정 원칙을 지키기 위해 아이디와 연락처에 중복 방지(UNIQUE)를 설정

CREATE TABLE IF NOT EXISTS users (
    id            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,                  -- 회원 고유 번호 (내부 식별용)
    username      VARCHAR(50)     NOT NULL,                                 -- 로그인 아이디 (영문·숫자·밑줄 _, 3~50자)
    password_hash VARCHAR(255)    NOT NULL,                                 -- bcrypt로 암호화한 비밀번호 (원문 저장 금지)
    name          VARCHAR(50)     NOT NULL,                                 -- 회원 이름 (1~50자)
    birth_date    DATE            NOT NULL,                                 -- 생년월일 (YYYY-MM-DD, 주민등록번호 미수집)
    phone         VARCHAR(20)     NOT NULL,                                 -- 연락처 (하이픈 제거 후 숫자 10~11자리로 통일 저장)
    created_at    DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,       -- 가입 일시

    PRIMARY KEY (id),                                                       -- 기본 키: 회원 고유 번호
    UNIQUE KEY uk_users_username (username),                                -- 아이디 중복 가입 방지
    UNIQUE KEY uk_users_phone (phone)                                       -- 동일 연락처 중복 가입 방지 (1번호 1계정)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;