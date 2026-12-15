# 프로젝트 진행 일지
**기간:** 2026-12-09 ~

## 날짜: 2026-12-09

### 1. 개발 환경 및 저장소 초기 구성
프로젝트를 진행할 리눅스 개발 서버와 GitHub 저장소 기본 세팅 완료.

* **개발 서버:** VMware Rocky Linux 10.2 환경 구성(RAM 8GB, CPU 4코어) 및 SSH 키 접속 설정
* **저장소 연동:** GitHub(`cjsarkii/personal-office-license`) 연결 및 초기 폴더 구조 푸시

---

### 2. `web/index.html` 초기 작성
퍼스널 오피스 3종(퍼스널워드·퍼스널셀·퍼스널포인트) 구매와 키 관리를 테스트할 웹 화면 구성.

* **화면 구성:** 포인트 조회·충전, 상품 구매, CD-Key 상태 조회, 프로그램별 정품 인증, 환불 탭 UI 구현
* **API 요청 구조:** 상대 경로(`/api/...`)로 백엔드에 요청을 보내고, 구매 요청 시 중복 결제 방지용 키(`Idempotency-Key`)를 헤더에 함께 전송하도록 작성

---

### 3. `cmd/server/main.go` 초기 작성
`web` 폴더 안의 정적 파일(`index.html`)을 8080 포트로 브라우저에 띄워주는 기본 HTTP 서버 구성.

---

### 4. `docs/troubleshooting.md` 구조 생성
개발 과정에서 발생한 오류와 해결 내용을 날짜별로 정리하는 문서와 캡처 보관 폴더(`docs/images/`) 생성.

## 날짜: 2026-12-10

### 1. `cmd/server/wallet.go` 초기 작성
가상 포인트를 메모리에 저장하고 잔액 조회(`GET /api/wallet`)와 포인트 충전(`POST /api/wallet/charge`) 요청을 처리하는 파일.

**저장소**

| 이름 | 역할 |
| :--- | :--- |
| `ErrInvalidChargeAmount` | 충전 금액이 0원 이하일 때 돌려주는 에러 |
| `WalletStore` | 현재 잔액(`balance`)과 동시 접근 잠금(`mu`)을 함께 관리 |
| `NewWalletStore` | 새 `WalletStore`를 만들어 돌려줌 |
| `Balance` | 잠금을 걸고 현재 잔액을 안전하게 읽음 |
| `Charge` | 0원 이하인지 먼저 막고, 잠금을 건 뒤 잔액에 더함 |

**JSON**

| 이름 | 역할 |
| :--- | :--- |
| `walletResponse` | 잔액 응답 형식 (`{"balance": 50000}`) |
| `chargeRequest` | 충전 요청 형식 (`{"amount": 50000}`) |
| `errorResponse` | 에러 응답 형식 (`{"error": "사유"}`) |

**HTTP**

| 이름 | 역할 |
| :--- | :--- |
| `writeJSON` / `writeError` | 상태 코드와 JSON 데이터를 브라우저로 바로 전송 |
| `WalletHandler` / `NewWalletHandler` | `*WalletStore`를 넘겨받아 웹 요청 처리 |
| `HandleGetWallet` | 잔액 조회 요청 처리 (`GET /api/wallet`) |
| `HandleChargeWallet` | 금액 검사 후 포인트 충전 처리 (`POST /api/wallet/charge`) |

---

### 2. `cmd/server/main.go` 수정
포인트 저장소와 핸들러를 생성해 연결하고, 요청 주소별로 실행할 함수를 지정한 뒤 8080 포트로 서버 실행.

* `http.NewServeMux()`: 요청 주소와 처리 대상을 짝지어 둘 연결 표(`mux`) 생성
* `mux.HandleFunc("GET /api/wallet", ...)`: 잔액 조회 요청을 `HandleGetWallet` 함수에 연결
* `mux.HandleFunc("POST /api/wallet/charge", ...)`: 포인트 충전 요청을 `HandleChargeWallet` 함수에 연결
* `mux.Handle("GET /", ...)`: 나머지 화면 요청은 `web` 폴더의 정적 파일을 보내주는 `FileServer`에 연결
* `http.ListenAndServe(":8080", mux)`: 위 연결 표를 사용해 8080 포트에서 요청 대기

---

### 3. 프로젝트 문서 정리 (`docs/devlog.md`, `README.md`)
* `docs/devlog.md`: 날짜별 작성 파일, 구조체·함수 역할을 정리하는 프로젝트 진행 일지 생성
* `README.md`: 구현된 API 목록 표와 프로젝트 진행 일지 링크 추가

---

### 4. MariaDB 설치 및 DBeaver 연동
공용 지갑 한계를 해결하고 회원·포인트 데이터를 실제 DB에 보관하기 위해 MariaDB 도입.

* **DB 서버 설치:** Rocky Linux 10.2 VM에 MariaDB 10.11 설치, 부팅 시 자동 실행 등록 및 초기 보안 설정 완료
* **DB 및 전용 계정 생성:** 한글 깨짐 방지를 위해 `utf8mb4` 문자셋으로 `office_license` 데이터베이스를 만들고, 이 DB만 접근 가능한 전용 계정(`license_app`) 분리 생성
* **DBeaver 원격 접속:** 리눅스 방화벽에서 3306 포트를 외부로 열지 않고, Windows DBeaver에서 SSH 터널(`192.168.70.100:22` → `localhost:3306`)로 연결

---

### 5. `db/schema_001.sql` 작성 및 `users` 테이블 생성
회원가입·로그인 기능을 위한 회원 테이블 설계 및 DB 반영 (`ENGINE=InnoDB`, `utf8mb4` 적용, 민감 정보 제외).

| 컬럼 | 타입 · 제약 | 역할 |
| :--- | :--- | :--- |
| `id` | `BIGINT UNSIGNED`, `PK`, `AUTO_INCREMENT` | 회원 고유 번호 |
| `username` | `VARCHAR(50)`, `NOT NULL`, `UNIQUE` | 로그인 아이디 (중복 가입 차단) |
| `password_hash` | `VARCHAR(255)`, `NOT NULL` | 암호화(해시)된 비밀번호 (평문 저장 방지) |
| `name` | `VARCHAR(50)`, `NOT NULL` | 회원 이름 |
| `birth_date` | `DATE`, `NOT NULL` | 생년월일 (잘못된 날짜 입력 DB 차원 차단) |
| `phone` | `VARCHAR(20)`, `NOT NULL`, `UNIQUE` | 연락처 (앞자리 `0` 유지, 1번호 1계정 제한) |
| `created_at` | `DATETIME`, `DEFAULT CURRENT_TIMESTAMP` | 가입 일시 자동 기록 |

---

### 6. `web/index.html` 화면 구조 개편 및 로그인·회원가입 화면 구성
한 화면에 모든 기능이 펼쳐져 있던 초기 구조를 상단 탭 전환 방식으로 바꾸고, 계정 기능을 위한 화면 구성.

* **상단 바 및 탭 전환 구조**
  * 상단 우측의 공용 보유 포인트와 충전 버튼 제거
  * 비로그인 상태에서는 `로그인`·`회원가입` 버튼만 표시하고, 로그인 시 `마이페이지` 탭과 회원 이름·`로그아웃` 버튼 노출
  * 첫 화면은 `홈` 탭이 열리고, 누른 탭의 화면만 본문 중앙에 표시되도록 구성

  ![개편된 홈 화면과 상단 탭](./images/2026-12-10_web-home.png)<br>
  *▲ 상단 탭과 로그인·회원가입 버튼, 오피스 그래픽을 반영한 홈 화면*

* **로그인·회원가입 전용 화면 구성**
  * 팝업 대신 독립된 화면(`view-login`, `view-signup`)으로 전환되도록 배치
  * `users` 테이블 컬럼에 맞춰 아이디(중복확인 버튼 포함), 비밀번호, 비밀번호 확인, 이름, 생년월일(연·월·일 드롭다운), 연락처(3칸 구분 입력) 폼을 좌우 2열로 구성
  * 아이디 중복확인 뒤 아이디를 다시 고치면 확인 상태를 초기화해 재확인하도록 방어 처리

  ![회원가입 화면](./images/2026-12-10_web-signup.png)<br>
  *▲ 좌우 2열 배치, 아이디 중복확인, 생년월일 선택, 연락처 3칸 입력을 적용한 회원가입 화면*

* **정품 인증 및 마이페이지 정리**
  * 정품 인증 화면에서 PC 이름 입력란을 빼고, 프로그램 선택과 CD-Key 인증 완료 시 설치 파일 다운로드 버튼이 활성화되도록 변경
  * 포인트 조회·충전과 구매한 CD-Key 보관함을 로그인 전용 `마이페이지` 탭으로 이동

  ![정품 인증 화면](./images/2026-12-10_web-activate.png)<br>
  *▲ CD-Key 인증 완료 시 다운로드 버튼이 활성화되는 정품 인증 화면*

## 날짜: 2026-12-13

### 1. 외부 패키지 설치 (`go.mod`, `go.sum`)
MariaDB 연결과 비밀번호 암호화를 위해 Go 외부 패키지 2종 설치.

* `github.com/go-sql-driver/mysql`: Go 기본 `database/sql`에서 MariaDB(MySQL)와 통신하기 위한 드라이버
* `golang.org/x/crypto/bcrypt`: 회원가입 시 비밀번호 원문을 암호화(해시)해 저장하기 위한 암호화 패키지

---

### 2. `cmd/server/db.go` 작성
서버 시작 시 MariaDB(`office_license`)와 연결을 맺고 정상 통신 여부를 확인하는 파일.

* `openDB()`: 환경 변수(`DB_DSN`)를 우선 확인하고, 값이 없으면 로컬 개발용 기본 접속 주소(`tcp(127.0.0.1:3306)/office_license`)로 연결 생성
  * `sql.Open("mysql", dsn)`: DB 접속 정보를 담은 연결 관리 객체(`*sql.DB`) 생성
  * `SetMaxOpenConns`, `SetMaxIdleConns`, `SetConnMaxLifetime`: 동시에 열어둘 최대 연결 수와 유지 시간 설정
  * `db.Ping()`: 실제로 MariaDB에 신호를 보내 서버 실행 시점에 연결 성공 여부 확인

---

### 3. `cmd/server/auth.go` 작성 (아이디 중복확인 · 회원가입)
아이디 중복확인(`GET /api/auth/check-username`)과 회원가입(`POST /api/auth/signup`)을 처리하는 파일.

**DB**

| 이름 | 역할 |
| :--- | :--- |
| `ErrDuplicateUsername` / `ErrDuplicatePhone` | 이미 가입된 아이디·연락처로 요청했을 때 돌려주는 에러 |
| `AuthStore` / `NewAuthStore` | `*sql.DB` 연결 풀을 보관하며 인증 관련 SQL 실행 |
| `ExistsUsername` | 입력한 아이디가 `users` 테이블에 이미 있는지 조회 |
| `CreateUser` | 새 회원을 `users`에 저장하고, 중복 에러(`1062`)면 아이디·연락처 중복 구분 |

**JSON**

| 이름 | 역할 |
| :--- | :--- |
| `checkUsernameResponse` | 아이디 중복확인 응답 형식 (`available`, `message`) |
| `signupRequest` | 회원가입 요청 형식 (아이디·비밀번호·이름·생년월일·연락처) |
| `signupResponse` | 회원가입 완료 응답 형식 (`id`, `username`, `name`) |

**HTTP**

| 이름 | 역할 |
| :--- | :--- |
| `AuthHandler` / `NewAuthHandler` | `*AuthStore`를 넘겨받아 웹 요청 처리와 DB 작업 분리 |
| `HandleCheckUsername` | 아이디 형식을 먼저 검사한 뒤 중복 여부를 JSON으로 응답 |
| `HandleSignup` | 요청 크기 제한(1MB), 입력값 재검사, 비밀번호 암호화 후 회원 저장 |
| `validateUsername` | 3~50자 영문·숫자·밑줄(`_`)만 허용하고 한글·특수문자·공백 차단 |
| `normalizePhone` | 숫자와 하이픈 외 문자가 섞이면 거절, 정상 번호는 하이픈을 빼고 저장 |

---

### 4. `cmd/server/main.go` 수정 (DB 연결 · 회원가입 API 연결)
서버 시작 시 `openDB()`로 MariaDB 연결을 확인하고, `AuthStore`·`AuthHandler`를 생성해 인증 주소 2개를 `mux`에 연결.

* `mux.HandleFunc("GET /api/auth/check-username", ...)`: 아이디 중복확인 요청 연결
* `mux.HandleFunc("POST /api/auth/signup", ...)`: 회원가입 요청 연결

---

### 5. `web/index.html` 사용성 개선 및 회원가입 동작 검증
* **중앙 안내 팝업 전환:** 우측 하단에 잠깐 떴다 사라지던 알림창을 화면 중앙 안내 팝업(`alertModal`)으로 변경해 `확인` 버튼이나 `Esc` 키로 닫도록 수정

  ![중앙 안내 팝업 적용 화면](./images/2026-12-13_alert-modal.png)<br>
  *▲ 화면 중앙 안내 팝업으로 개선한 모습*

* **로그인 입력값 초기화:** 로그인 화면 진입 시 이전 입력값을 비우고, 브라우저 자동 채우기 방지 속성 적용
* **DB 저장 검증:** 브라우저 회원가입 후 DBeaver에서 `users` 테이블을 조회해 비밀번호 암호화(`$2a$10$...`)와 연락처 숫자 저장 확인

  ![DBeaver users 테이블 저장 확인](./images/2026-12-13_users-table-insert.png)<br>
  *▲ 회원가입 후 MariaDB users 테이블에 암호화된 비밀번호와 숫자 연락처가 저장된 모습*

---

### 6. 스키마 주석 정리 및 `sessions` 테이블 생성 (`db/schema_001.sql`, `db/schema_002.sql`)
로그인 상태를 DB에서 관리하기 위해 `sessions` 테이블을 만들고, 모든 스키마 파일에 테이블과 컬럼 설명(`--`)을 남기도록 정리.

```mermaid
erDiagram
    direction LR
    users ||--o{ sessions : "로그인 세션 연결 (회원 삭제 시 함께 삭제)"
    users {
        BIGINT id PK "회원 고유 번호"
        VARCHAR username UK "로그인 아이디"
        VARCHAR password_hash "암호화된 비밀번호"
        VARCHAR name "회원 이름"
        DATE birth_date "생년월일"
        VARCHAR phone UK "연락처 (숫자만)"
        DATETIME created_at "가입 일시"
    }
    sessions {
        CHAR session_id PK "무작위 64자 세션 키"
        BIGINT user_id FK "로그인한 회원 번호"
        DATETIME expires_at "만료 시각"
        DATETIME created_at "생성 일시"
    }
```

* `db/schema_001.sql`: `users` 테이블과 각 컬럼·중복 방지 규칙 설명 주석 추가
* `db/schema_002.sql`: 로그인 유지를 위한 `sessions` 테이블 생성 및 MariaDB 반영
* **인덱스 2개 추가:** 특정 회원의 세션 조회(`idx_sessions_user_id`)와 만료된 세션 정리(`idx_sessions_expires_at`) 속도 확보

---

### 7. `cmd/server/auth.go`, `cmd/server/main.go` 로그인 · 유지 · 로그아웃 API 구현
세션 쿠키 방식으로 로그인(`POST /api/auth/login`), 로그인 유지 확인(`GET /api/auth/me`), 로그아웃(`POST /api/auth/logout`) API 추가 및 `main.go` 주소 연결.

**DB**

| 이름 | 역할 |
| :--- | :--- |
| `userRecord` | DB에서 꺼내온 회원 정보를 담아두는 구조체 |
| `FindUserByUsername` | 로그인 시 아이디로 회원 정보와 암호화된 비밀번호 조회 |
| `CreateSession` | 새로 만든 세션 키, 회원 번호, 만료 시각을 `sessions` 테이블에 저장 |
| `FindUserBySessionID` | `sessions`와 `users`를 합쳐 조회해 만료되지 않은 로그인 회원 확인 |
| `DeleteSession` | 로그아웃 시 `sessions` 테이블에서 해당 세션 행 바로 삭제 |

**JSON**

| 이름 | 역할 |
| :--- | :--- |
| `loginRequest` | 로그인 요청 형식 (`username`, `password`) |
| `userResponse` | 화면에 내려줄 회원 정보 형식 (`username`, `name`, `phone`) |
| `loginResponse` / `meResponse` | 로그인·내 정보 확인 응답 형식 (`user`) |
| `logoutResponse` | 로그아웃 완료 메시지 응답 형식 (`message`) |

**HTTP**

| 이름 | 역할 |
| :--- | :--- |
| `sessionCookieName` / `sessionDuration` | 쿠키 이름(`session_id`)과 로그인 유지 시간(24시간) 설정 |
| `generateSessionID` | 추측할 수 없는 무작위 64자 세션 키 생성 (`crypto/rand`) |
| `clearSessionCookie` | 브라우저에 저장된 세션 쿠키를 바로 지우는 보조 함수 |
| `HandleLogin` | 회원 조회·비밀번호 대조 후 세션 저장 및 `HttpOnly` 쿠키 발급 |
| `HandleMe` | 쿠키의 세션 키가 DB에 살아있는지 확인 (만료 시 쿠키 함께 삭제) |
| `HandleLogout` | DB 세션 삭제와 브라우저 쿠키 만료 후 완료 응답 |

---

### 8. `web/index.html` 로그아웃 연동 및 세션 동작 검증
* **로그아웃 연동:** 상단 `logoutBtn` 클릭 시 `POST /api/auth/logout` 호출 후 프론트엔드 상태(`state.user`, `state.balance`, `state.myKeys`) 초기화 및 홈 화면 이동
* **동작 검증:** 로그인 시 `HttpOnly` 쿠키 발급 및 DBeaver `sessions` 행 생성, 새로고침(F5) 시 로그인 유지, 로그아웃 시 DB 행·브라우저 쿠키 동시 삭제 확인

| 브라우저 쿠키 발급 | DBeaver `sessions` 저장 |
| :---: | :---: |
| ![세션 쿠키 발급 확인](./images/2026-12-13_session-cookie.png) | ![sessions 테이블 저장 확인](./images/2026-12-13_sessions-table.png) |
| *▲ 개발자 도구에서 확인한 HttpOnly 세션 쿠키* | *▲ MariaDB sessions 테이블에 저장된 세션 행* |

---

### 9. 문서 정리 (`README.md`, `docs/checkpoint_01_auth_http.md`, `docs/troubleshooting.md`)
* `README.md`: 기록 문서를 전체 기록·중간 기록으로 분리하고, API 목록을 메서드(`GET`/`POST`)별 2열 표로 재정리
* `docs/checkpoint_01_auth_http.md`: 세션 쿠키 도입 배경, 인증 흐름, 브라우저·Go 소켓 통신 및 `w`/`r` 원리를 도식화한 1차 중간 점검 문서 작성
* `docs/troubleshooting.md`: 로그인 유지 방식 비교 결정 및 24시간 쿠키 공용 PC 보안 한계 기록

## 날짜: 2026-12-14

### 1. `wallets` 테이블 생성 및 회원가입 시 0원 지갑 동시 생성
회원별 포인트 관리를 위해 `db/schema_003.sql`로 `wallets` 테이블을 만들고, `cmd/server/auth.go`의 `CreateUser`를 트랜잭션으로 묶어 회원 저장과 0원 지갑 행 생성을 함께 처리.

```mermaid
erDiagram
    direction LR
    users ||--o{ sessions : "회원 1명당 여러 세션 가능"
    users ||--|| wallets : "회원 1명당 지갑 1개"

    users {
        bigint id PK
        varchar username UK
        varchar name
        varchar phone UK
    }
    sessions {
        char session_id PK
        bigint user_id FK
        datetime expires_at
    }
    wallets {
        bigint user_id PK, FK
        bigint balance
        datetime created_at
        datetime updated_at
    }
```

* `db/schema_003.sql`: `user_id`를 기본 키이자 외래 키로 지정해 1인 1지갑을 보장하고, `balance`에 `BIGINT` + `CHECK (balance >= 0)` 제약 적용
* `AuthStore.CreateUser`: `db.Begin()` 트랜잭션 안에서 `users` 저장과 `wallets` 0원 행 생성을 함께 확정 (중간 실패 시 자동 취소)

---

### 2. `cmd/server/wallet.go` 회원별 DB 지갑 전환 및 동작 검증
1인용 메모리 지갑(`sync.Mutex`, `balance`)을 제거하고, 세션 쿠키로 본인 확인 후 MariaDB `wallets` 테이블을 조회·충전하는 구조로 전환 (`main.go`에 `db`와 `authStore` 연결).

**DB**

| 이름 | 역할 |
| :--- | :--- |
| `WalletStore` | `*sql.DB` 연결 풀을 공유해 회원별 `wallets` 행 조회·수정 담당 |
| `GetBalance` | `user_id` 기준으로 해당 회원의 현재 포인트 잔액 조회 |
| `Charge` | `SELECT ... FOR UPDATE` 행 잠금으로 동시 충전 꼬임을 막고, 1회(100만 원)·최대 보유(1억 원) 한도 검사 후 잔액 갱신 |

**JSON**

| 이름 | 역할 |
| :--- | :--- |
| `walletResponse` | 포인트 조회·충전 응답 구조체 (`balance`, `int64`) |
| `chargeRequest` | 포인트 충전 요청 구조체 (`amount`, `int64`) |

**HTTP**

| 이름 | 역할 |
| :--- | :--- |
| `authenticate` | 요청 쿠키(`session_id`)로 로그인 회원 확인, 비로그인·만료 쿠키 시 `401` 반환 및 쿠키 삭제 |
| `HandleGetWallet` | 로그인 확인 후 쿠키 주인의 본인 지갑 잔액 조회 (`GET /api/wallet`) |
| `HandleChargeWallet` | 로그인 확인 및 요청 크기 제한(1MB) 후 본인 지갑 포인트 충전 (`POST /api/wallet/charge`) |

**동작 검증**

1. **회원가입 시 `users`와 `wallets`(0원) 동시 생성 확인**

| `users` 테이블 | `wallets` 테이블 (초기 0원 자동 생성) |
| :---: | :---: |
| ![회원가입 users 테이블](./images/2026-12-14_signup-users-table.png) | ![회원가입 wallets 초기 생성](./images/2026-12-14_signup-wallets-table.png) |

2. **포인트 충전 시 잔액 증가 및 DB(`wallets`) 반영 확인**

| 포인트 충전 완료 팝업 | 충전 후 마이페이지 잔액 | 충전 후 `wallets` 테이블 |
| :---: | :---: | :---: |
| ![포인트 충전 완료 팝업](./images/2026-12-14_wallet-charge-popup.png) | ![충전 후 마이페이지 잔액](./images/2026-12-14_wallet-charge-after.png) | ![충전 후 wallets 테이블](./images/2026-12-14_wallets-table.png) |

3. **회원별 마이페이지 포인트 분리 및 서버 재시작 후 유지 확인**

| 최재섭 회원 마이페이지 잔액 | 김철수 회원 마이페이지 잔액 |
| :---: | :---: |
| ![최재섭 회원 마이페이지 잔액](./images/2026-12-14_wallet-charge-after.png) | ![김철수 회원 마이페이지 잔액](./images/2026-12-14_wallet-user-b.png) |

4. **비로그인 상태 `curl` 호출 시 `401 Unauthorized` 차단 확인**

| 비로그인 포인트 조회 요청 | 비로그인 포인트 충전 요청 |
| :---: | :---: |
| ![비로그인 포인트 조회 API 401 차단](./images/2026-12-14_wallet-401-block-view.png) | ![비로그인 포인트 충전 API 401 차단](./images/2026-12-14_wallet-401-block-plus.png) |

5. **음수(`-10000`) 및 1회 한도 초과(`2000000`) 충전 시 `400 Bad Request` 차단 확인**

| 음수 값 충전 요청 | 한도 초과 충전 요청 |
| :---: | :---: |
| ![음수 충전 400 차단](./images/2026-12-14_wallet-400-limit-mi.png) | ![한도 초과 충전 400 차단](./images/2026-12-14_wallet-400-limit-pl.png) |

---

### 3. DB 스키마 파일명 정리 및 `products` 테이블 생성
* 기존 스키마 파일명 끝에 테이블명을 붙여 한눈에 구분되도록 정리 (`schema_001_users.sql`, `schema_002_sessions.sql`, `schema_003_wallets.sql`)
* `db/schema_004_products.sql`: 퍼스널 오피스 9종 상품·가격·재고(`products`) 테이블 생성 및 초기 재고(각 10개)·노출 순서(`sort_order` 1~9) 등록

---

### 4. `web/index.html` 3파일 분리 (`index.html`, `style.css`, `app.js`)
한 파일에 섞여 길어지던 웹 화면 코드를 구조(`web/index.html`), 스타일(`web/style.css`), 스크립트(`web/app.js`) 3개 파일로 분리하고 개발자 도구 네트워크 탭에서 정상 로딩 확인.

---

### 5. `cmd/server/product.go` 작성 및 스토어 화면 DB 연동
`products` 테이블에서 9종 상품과 실시간 재고를 조회하는 `GET /api/products` API를 구현하고(`main.go` 연결), `web/app.js`의 임시 하드코딩 목록 대신 DB 데이터를 받아 스토어 화면에 표시하도록 연동.

```mermaid
flowchart LR
    A[web/app.js<br/>스토어 화면] -->|GET /api/products| B[product.go<br/>ProductHandler · ProductStore]
    B -->|SELECT ORDER BY sort_order| C[(MariaDB<br/>products)]
    C -->|9종 상품 · 재고| B
    B -->|JSON 응답| A
```

**DB**

| 이름 | 역할 |
| :--- | :--- |
| `ProductStore` | `*sql.DB` 연결 풀을 공유해 `products` 테이블 조회 담당 |
| `ListProducts` | `ORDER BY sort_order ASC, product_code ASC`로 9종 상품·재고 조회 (`defer rows.Close()`, `rows.Err()` 검사 포함) |

**JSON**

| 이름 | 역할 |
| :--- | :--- |
| `productItem` | 상품 1건 응답 구조체 (`product_code`, `product_family`, `tier`, `product_name`, `price`, `stock`) |
| `productListResponse` | 상품 목록을 `{"products": [...]}` 형태로 감싸는 응답 구조체 |

**HTTP**

| 이름 | 역할 |
| :--- | :--- |
| `ProductHandler` | 비로그인 포함 상품 목록 조회 요청 처리 (`authStore` 미연결) |
| `HandleListProducts` | `GET /api/products` 요청을 받아 `200 OK` JSON 반환 |

**동작 검증**

1. **DB 반영 확인:** `products` 테이블 생성 및 9종 상품·초기 재고(10개)·`sort_order`(1~9) 확인
   ![products 테이블 반영 확인](./images/2026-12-14_products_db.png)
2. **API 응답 및 메서드 차단 확인:** `curl`로 `GET /api/products` `200 OK` 9종 순서 응답, `POST /api/products` `405 Method Not Allowed` 확인

    | GET /api/products 정상 응답 (200 OK) | POST /api/products 차단 (405 Method Not Allowed) |
    | :--- | :--- |
    | ![GET /api/products 200 OK](./images/2026-12-14_products_get_200.png) | ![POST /api/products 405 차단](./images/2026-12-14_products_post_405.png) |

3. **스토어 화면 DB 연동 및 재고 상태 확인**

   * **DB 재고 수정:** MariaDB `products` 테이블의 퍼스널워드 3종 재고를 `10 / 10 / 10`에서 `0 / 3 / 10`으로 변경

     | 변경 전 (초기 재고 10 / 10 / 10) | 변경 후 (테스트 재고 0 / 3 / 10) |
     | :--- | :--- |
     | ![DB 재고 변경 전](./images/2026-12-14_products_stock_db_before.png) | ![DB 재고 변경 후](./images/2026-12-14_products_stock_db_after.png) |

   * **기존 스토어 화면 확인:** DB 수정 직후에도 새로고침 전 열려 있던 스토어 화면은 기존 재고(`10 / 10 / 10`)를 유지하고 있으며, 개발자 도구 네트워크 탭은 비어 있는 상태 확인

     ![기존 스토어 화면](./images/2026-12-14_products_store_before.png)<br>
     *▲ DB 수정 직후 기존 재고(10 / 10 / 10)가 유지된 스토어 화면과 비어 있는 네트워크 탭*

   * **홈 탭 이동:** 페이지 새로고침 없이 상단 홈 탭으로 이동 (별도 네트워크 요청 없음 확인)

     ![홈 탭 이동 화면](./images/2026-12-14_products_tab_home.png)<br>
     *▲ 새로고침 없이 홈 탭으로 이동한 상태 (네트워크 요청 없음)*

   * **스토어 탭 재진입 및 실시간 반영 확인:** 스토어 탭으로 돌아오자 새로고침 없이 `GET /api/products` (`200 OK`)가 자동 호출되며 품절(빨강 · 구매 버튼 비활성화) · 잔여 3개(노랑) · 잔여 10개(초록)로 즉시 갱신 (확인 후 재고 10개 복구)

     ![스토어 탭 전환 후 실시간 반영](./images/2026-12-14_products_store_after.png)<br>
     *▲ 스토어 탭 전환만으로 GET /api/products 200 OK 호출 및 변경된 재고(품절 / 3 / 10) 즉시 반영*

## 날짜: 2026-12-15

### 1. orders · license_keys 테이블 설계 및 생성

상품 구매 이력과 발급된 CD-Key를 저장하기 위해 `db/schema_005_orders.sql`과 `db/schema_006_license_keys.sql`을 작성하고 MariaDB에 반영.

```mermaid
erDiagram
    direction LR
    users ||--o{ orders : "회원이 여러 주문 가능"
    products ||--o{ orders : "상품이 여러 주문에 포함"
    orders ||--|| license_keys : "주문 1건당 CD-Key 1개"
    users ||--o{ license_keys : "키 소유 회원"
    products ||--o{ license_keys : "발급 대상 상품"

    orders {
        bigint id PK
        bigint user_id FK
        varchar product_code FK
        bigint price
        varchar status
        varchar idempotency_key
        datetime created_at
        datetime refunded_at
    }
    license_keys {
        bigint id PK
        varchar license_key UK
        bigint order_id UK, FK
        bigint user_id FK
        varchar product_code FK
        varchar status
        datetime created_at
        datetime activated_at
        datetime revoked_at
    }
```

* **`db/schema_005_orders.sql` (`orders` 테이블)**
  * **구매 당시 결제 금액**(`price`)을 별도로 저장해 상품 가격이 바뀌어도 당시 결제 금액 기준으로 기록 유지
  * `UNIQUE KEY (user_id, idempotency_key)`로 같은 회원의 동일 중복 결제 방지 키 재요청을 DB 차원에서 차단
  * 주문 상태(`status`)는 `CHECK` 제약으로 `PAID`, `REFUNDED`만 허용하고, 회원·상품 참조에 `ON DELETE RESTRICT`를 걸어 주문 이력이 남은 데이터의 임의 삭제 방지
* **`db/schema_006_license_keys.sql` (`license_keys` 테이블)**
  * `license_key`에 `UNIQUE KEY`를 걸어 중복 키 발급을 막고, `order_id`에도 `UNIQUE KEY`를 걸어 주문 1건당 키 1개만 발급되도록 보장
  * 키 상태(`status`)는 `CHECK` 제약으로 `UNUSED`, `ACTIVATED`, `REVOKED`만 허용하고 발급·인증·회수 시각 컬럼 분리

---

### 2. 학습 노트 신설 (docs/study_notes.md, README.md)

진행 일지·트러블슈팅과 별개로 개발 중 생소한 개념과 동작 원리를 쉽게 정리해 두기 위해 학습 노트 문서를 추가.

* `docs/study_notes.md`: DB 인덱스(`KEY`), `UNIQUE KEY`, `CONSTRAINT`의 역할과 동작 흐름을 표·다이어그램·코드 예시로 정리
* `README.md`: 기록 문서(전체 기록) 목록에 학습 노트 링크 추가

---

### 3. Go 공용 함수 분리 (response.go · auth.go · wallet.go)

* JSON 응답 전송이나 로그인 쿠키 확인처럼 여러 API에서 반복해서 쓰는 공용 함수를 별도로 정리할 필요성 확인.
* 공용 함수를 따로 모아 두지 않고 각 기능 파일 안에 직접 작성하다 보니 비슷한 코드가 중복되고 수정 시 누락될 위험이 커져, 역할에 맞는 파일로 분리해 한곳에서 불러 쓰도록 정리.

| 파일 | 변경 내용 |
| :--- | :--- |
| `cmd/server/response.go` | `wallet.go`에 있던 `errorResponse`, `writeJSON`, `writeError`를 **JSON 응답 전용 파일**로 분리 |
| `cmd/server/auth.go` | **로그인 쿠키 확인 로직**을 공용 함수 `authenticateRequest`로 모으고, `HandleMe`도 같은 함수를 호출하도록 통일 |
| `cmd/server/wallet.go` | 이동한 함수 4개를 제거하고 `HandleGetWallet`, `HandleChargeWallet`에서 `authenticateRequest` 호출로 변경 |

---

### 4. cmd/server/order.go 작성 및 상품 구매 API(POST /api/orders) 구현

로그인한 회원이 가상 포인트로 상품을 구매하고 CD-Key를 발급받는 `POST /api/orders` API를 구현하고 `cmd/server/main.go`에 연결. 하나의 트랜잭션 안에서 지갑 잔액·재고·주문·CD-Key 4개 테이블을 함께 처리하고, `Idempotency-Key` 헤더로 중복 결제를 차단.

```mermaid
flowchart LR
    A["클라이언트<br/>POST /api/orders<br/>(쿠키 · Idempotency-Key)"] --> B["order.go<br/>OrderHandler · OrderStore"]
    B --> C["1. 지갑 잠금<br/>(wallets FOR UPDATE)"]
    C --> D["2. 중복 키 확인<br/>(orders 조회)"]
    D --> E["3. 상품 잠금 · 검증<br/>(products FOR UPDATE)"]
    E --> F["4. 차감 · 저장 확정<br/>(지갑 · 재고 · 주문 · 키)"]
```

**DB**

| 이름 | 역할 |
| :--- | :--- |
| `OrderStore` | `*sql.DB` 연결 풀을 공유해 주문 생성·차감·키 발급 트랜잭션 담당 |
| `CreateOrder` | 지갑 잠금 → 중복 키 확인 → 상품 잠금·재고/잔액 검증 → 포인트·재고 차감 → 주문·CD-Key 저장을 하나의 트랜잭션으로 확정 |
| `insertUniqueLicenseKey` | 발급한 CD-Key를 `license_keys`에 저장하며, 키 중복(`1062`) 시 최대 3회 재시도 |
| `generateLicenseKey` | `crypto/rand`로 혼동 쉬운 글자(`0`, `1`, `O`, `I`, `L`)를 제외한 `{제품군}-XXXX-XXXX-XXXX` 키 생성 |

**JSON**

| 이름 | 역할 |
| :--- | :--- |
| `createOrderRequest` | 구매 요청 구조체 (`product_code`) |
| `createOrderResponse` | 구매 완료 응답 구조체 (`order_id`, `key`, `product_family`, `product_name`, `remaining_balance`) |

**HTTP**

| 이름 | 역할 |
| :--- | :--- |
| `OrderHandler` | `OrderStore`와 `AuthStore`를 전달받아 구매 요청 처리 |
| `HandleCreateOrder` | 로그인 쿠키·`Idempotency-Key` 헤더·JSON 본문 검사 후 상황별 상태 코드(`201`, `200`, `400`, `401`, `404`, `409`, `500`) 응답 |

**동작 검증 (`go run -race ./cmd/server`): `테스트를 위해 계정 2개(buyer_a, buyer_b) 가입 -> 로그인 후 세션쿠키를 txt파일로 저장(/tmp/cookie_a.txt, /tmp/cookie_b.txt) -> 각 경우에 대한 테스트 진행`**

1. **기본 방어 코드 차단 확인:** 비로그인(`401`), `Idempotency-Key` 헤더 누락(`400`), 없는 상품 코드(`404`), 잔액 부족(`400`) 요청 차단 확인

   | 비로그인 요청 차단 (401) | Idempotency-Key 누락 차단 (400) |
   | :--- | :--- |
   | ![비로그인 주문 차단 401](./images/2026-12-15_order_err_401.png) | ![Idempotency-Key 누락 400](./images/2026-12-15_order_err_no_key.png) |

   | 없는 상품 코드 차단 (404) | 잔액 부족 차단 (400) |
   | :--- | :--- |
   | ![없는 상품 코드 404](./images/2026-12-15_order_err_not_found.png) | ![잔액 부족 400](./images/2026-12-15_order_err_balance.png) |

2. **정상 구매 및 4개 테이블 반영 확인:** **`buyer_a` 50000포인트 충전 후** `WORD-STD` 구매 시 `201 Created` 응답과 함께 지갑 차감, 재고 1개 감소, `orders`(`PAID`) 및 `license_keys`(`UNUSED`) 동시 생성 확인

   | 정상 구매 응답 (201 Created) | 4개 테이블 동시 반영 (MariaDB) |
   | :--- | :--- |
   | ![정상 구매 201 응답](./images/2026-12-15_order_create_201.png) | ![구매 후 4개 테이블 반영](./images/2026-12-15_order_create_db.png) |

3. **`Idempotency-Key` 중복 결제 방지 확인**

   * 같은 키·같은 상품 재요청 시 추가 차감 없이 기존 주문 번호와 CD-Key 재응답(`200 OK`), 같은 키·다른 상품 요청 시 `409 Conflict` 차단
   * 동일 키로 5개 요청을 동시에 전송해도 1건만 결제(`201`), 나머지 4건은 재응답(`200`)으로 딱 1번만 차감 확인

   | 단건 재요청 (200) · 타 상품 변조 차단 (409) | 동일 키 5건 동시 요청 (201 1건 · 200 4건) |
   | :--- | :--- |
   | ![중복 키 재요청 및 변조 차단](./images/2026-12-15_order_idem_single.png) | ![동일 키 5건 동시 요청](./images/2026-12-15_order_idem_burst.png) |

4. **재고 1개 동시 경합 확인:** `WORD-STD` 재고 1개 상태에서 `buyer_a` · `buyer_b` 동시 구매 시 `-race` 경고 없이 1명만 구매 성공(`201`)하고 나머지 1명은 품절 차단(`409`) 확인

   | 재고 1개 동시 구매 응답 (201 · 409) | 경합 후 DB 잔액 · 재고 확인 |
   | :--- | :--- |
   | ![재고 1개 동시 경합 201 409](./images/2026-12-15_order_race_after.png) | ![경합 후 DB 잔액 재고](./images/2026-12-15_order_race_db.png) |

---

### 5. 내 주문 · CD-Key 목록 조회 API(GET /api/orders) 구현 및 마이페이지 보관함 연동
로그인한 회원이 구매한 주문과 CD-Key 목록을 DB에서 직접 불러오는 `GET /api/orders` API를 `cmd/server/order.go`에 추가하고 `cmd/server/main.go`에 연결. `web/app.js`가 새로고침·로그인·마이페이지 진입·구매 직후마다 DB 기준으로 보관함과 재고를 동기화하도록 연동.

```mermaid
flowchart LR
    A["web/app.js<br/>새로고침 · 마이페이지 · 구매 직후"] -->|GET /api/orders| B["order.go<br/>OrderHandler · OrderStore"]
    B -->|SELECT JOIN<br/>최신순 조회| C[("MariaDB<br/>orders · license_keys · products")]
    C -->|본인 주문 · 키 목록| B
    B -->|JSON 응답| A
```

**DB**

| 이름 | 역할 |
| --- | --- |
| `ListOrdersByUser` | `orders` · `license_keys` · `products`를 조인해 로그인 회원의 주문과 CD-Key 목록을 최신순(`ORDER BY o.created_at DESC, o.id DESC`)으로 조회 (`defer rows.Close()`, `rows.Err()` 검사, 빈 슬라이스 초기화 포함) |

**JSON**

| 이름 | 역할 |
| --- | --- |
| `orderItem` | 주문 1건 응답 구조체 (`order_id`, `key`, `product_code`, `product_family`, `product_name`, `price`, `order_status`, `status`, `created_at`) |
| `orderListResponse` | 주문 목록을 `{"orders": [...]}` 형태로 감싸는 응답 구조체 |

**HTTP**

| 이름 | 역할 |
| --- | --- |
| `HandleListOrders` | `authenticateRequest`로 세션 쿠키 확인 후 본인 주문 목록을 `200 OK` JSON으로 응답 (비로그인 시 `401`, DB 오류 시 서버 로그 출력 후 `500`) |

**웹 연동 (`web/app.js`)**
* `loadOrders()` 추가 및 `checkAuth`, 로그인 제출, `switchView("mypage")`, 상품 구매 완료 직후 호출로 DB 기준 보관함 유지
* 마이페이지 보관함 카드에 주문번호와 구매일시(`created_at`) 함께 표시, 조회 실패 시 `ordersError` 안내 출력
* 상품 구매 완료 직후 `loadProducts()`와 `loadOrders()`를 순서대로 실행해 잔여 재고 감소와 보관함 추가를 즉시 반영

**동작 검증 (`go run -race ./cmd/server`)**
1. **브라우저 상품 구매 및 실시간 재고 감소 확인:** 스토어에서 `퍼스널워드 프로` 구매 완료 팝업과 잔여 재고 감소(10개 → 9개) 및 잔액 부족 시 구매 차단 확인

    | 상품 구매 완료 팝업 | 구매 후 스토어 실시간 재고 감소 | 보유 포인트 부족 시 차단 |
    | --- | --- | --- |
    | ![상품 구매 완료 팝업](./images/2026-12-15_browser_order_success.png) | ![구매 후 재고 감소](./images/2026-12-15_browser_stock_decreased.png) | ![포인트 부족 차단](./images/2026-12-15_browser_insufficient_balance.png) |

2. **마이페이지 보관함 새로고침 유지 및 키 복사 확인:** 새로고침(F5) 후에도 구매한 CD-Key·주문번호·구매일시 유지 및 키 복사 버튼 정상 동작 확인

    | 새로고침 후 마이페이지 보관함 유지 | CD-Key 복사 완료 팝업 |
    | --- | --- |
    | ![마이페이지 보관함 유지](./images/2026-12-15_mypage_orders_persist.png) | ![CD-Key 복사 완료](./images/2026-12-15_mypage_copy_key.png) |

---

### 6. 조회 · 인증 · 환불 입력 형식 통일 (CD-Key 기준 개선)
초기 화면의 입력 예시 문구가 실제 발급되는 CD-Key 형식(`{제품군}-XXXX-XXXX-XXXX`)과 다르고, 환불 신청 탭만 별도로 주문번호 입력을 요구해 이용 절차가 일관되지 않던 부분 개선.

* `web/index.html`: 라이선스 조회·정품 인증·환불 신청 3개 탭의 입력 예시 문구를 실제 발급 형식인 `예: WORD-XXXX-XXXX-XXXX`로 통일
* 환불 신청 입력란의 라벨과 입력 기준을 주문번호에서 CD-Key(`refundKeyInput`)로 변경

    | 개선 전 (Before) | 개선 후 (After) |
    | --- | --- |
    | ![환불 신청 변경 전](./images/2026-12-15_refund_input_before.png) | ![환불 신청 변경 후](./images/2026-12-15_refund_input_after.png) |
    | *▲ 기존 주문번호 입력 방식과 임시 예시 문구* | *▲ CD-Key 입력 기준과 실제 발급 형식으로 통일* |

---

### 7. cmd/server/license.go 작성 및 라이선스 상태 조회 API(GET /api/keys/status) 구현
비로그인 상태에서도 CD-Key의 제품군·제품 단계·현재 상태·마스킹된 소유자 이름을 확인할 수 있는 `GET /api/keys/status` API를 `cmd/server/license.go`로 작성하고 `cmd/server/main.go`에 연결. 브라우저 조회 결과는 중앙 팝업창으로 표시하고 닫기 시 입력창의 키를 자동 삭제하도록 구성.

```mermaid
flowchart LR
    A["web/app.js<br/>라이선스 조회 탭"] -->|GET /api/keys/status?key=...| B["license.go<br/>LicenseHandler · LicenseStore"]
    B -->|SELECT JOIN| C[("MariaDB<br/>license_keys · products · users")]
    C -->|제품 · 상태 · 소유자| B
    B -->|소유자 마스킹 후 JSON| A
```

**DB**

| 이름 | 역할 |
| --- | --- |
| `LicenseStore` | `*sql.DB` 연결 풀을 공유해 `license_keys` 조회 담당 |
| `GetLicenseStatus` | `license_keys` · `products` · `users`를 조인해 제품 정보, 키 상태, 소유자 이름을 조회하고 마스킹 처리 후 반환 (미존재 시 `ErrLicenseNotFound`) |
| `maskOwnerName` | 이름 문자열을 `[]rune` 글자 단위로 분리해 첫 글자(성)만 남기고 나머지를 `*`로 변환 (한글 바이트 깨짐 방지) |

**JSON**

| 이름 | 역할 |
| --- | --- |
| `licenseStatusResponse` | 키 상태 조회 응답 구조체 (`key`, `product_family`, `product_name`, `tier`, `status`, `owner_name`) |

**HTTP**

| 이름 | 역할 |
| --- | --- |
| `LicenseHandler` | 비로그인 허용 라이선스 조회 요청 처리 (`authStore` 미연결) |
| `HandleGetLicenseStatus` | 쿼리 파라미터 `key`의 공백 제거·대문자 정규화 및 길이 검사 후 `200`, `400`, `404`, `500` 응답 |

**웹 연동 (`web/index.html`, `web/style.css`, `web/app.js`)**
* 기존 하단 고정 결과 박스(`lookupResult`)를 제거하고 중앙 결과 팝업(`lookupModal`)으로 변경, 입력창에 `autocomplete="off"` 적용
* 제품군(`FAMILY_LABELS`) · 제품 단계(`TIER_LABELS`) · 상태(`STATUS_LABELS`) 한글 라벨 매핑 추가
* 팝업의 확인 버튼 클릭 또는 `ESC` 키로 닫을 때 입력창의 CD-Key와 팝업 내용을 즉시 초기화해 화면 잔류 방지

**동작 검증 (`go run -race ./cmd/server`)**
1. **브라우저 라이선스 상태 조회 팝업 확인:** CD-Key 입력 후 중앙 팝업에 제품군(`퍼스널워드 (WORD)`), 제품 단계(`프로 (PRO)`), 상태(`미사용 (UNUSED)`), 소유자 마스킹(`최**`) 표시 및 확인 클릭 시 입력창 자동 초기화 확인

    ![라이선스 상태 조회 결과 팝업](./images/2026-12-15_license_lookup_modal.png)<br>
    *▲ 비로그인 포함 조회 가능한 중앙 결과 팝업과 소유자 이름 마스킹 표시*

2. **브라우저 없는 키 · 빈 키 조회 차단 확인:** 존재하지 않는 CD-Key 조회 시 오류 안내 팝업 표시 및 빈 값 입력 시 조회 차단 확인

    | 존재하지 않는 키 조회 시 오류 안내 | 빈 키 입력 시 조회 차단 |
    | --- | --- |
    | ![없는 키 조회 오류 팝업](./images/2026-12-15_license_lookup_not_found.png) | ![빈 키 입력 조회 차단](./images/2026-12-15_license_lookup_empty.png) |