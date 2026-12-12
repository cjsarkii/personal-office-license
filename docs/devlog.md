# 프로젝트 진행 일지
**기간:** 2026-12-09 ~

## 날짜: 2026-12-09

### 1. 개발 환경 및 저장소 초기 구성
프로젝트를 진행할 리눅스 개발 서버와 GitHub 저장소 기본 세팅 완료.

* **개발 서버:** VMware Rocky Linux 10.2 환경 구성(RAM 8GB, CPU 4코어) 및 SSH 키 접속 설정
* **저장소 연동:** GitHub(`cjsarkii/personal-office-license`) 연결 및 초기 폴더 구조 푸시

### 2. `web/index.html` 작성
퍼스널 오피스 3종(퍼스널워드·퍼스널셀·퍼스널포인트) 구매와 키 관리를 테스트할 웹 화면 구성.

* **화면 구성:** 포인트 조회·충전, 상품 구매, CD-Key 상태 조회, 프로그램별 정품 인증, 환불 탭 UI 구현
* **API 호출:** 상대 경로(`/api/...`)로 백엔드에 요청을 보내고, 구매 요청 시 중복 결제 방지용 주문 번호표(`Idempotency-Key`)를 헤더에 자동으로 붙여 전송하도록 작성

### 3. `cmd/server/main.go` 초기 작성
`web` 폴더 안의 정적 파일(`index.html`)을 8080 포트로 브라우저에 띄워주는 기본 HTTP 서버 구성.

### 4. `docs/troubleshooting.md` 구조 생성
개발 과정에서 발생한 오류와 해결 내용을 날짜별로 정리하는 문서와 캡처 보관 폴더(`docs/images/`) 생성.


## 날짜: 2026-12-10

### 1. `cmd/server/wallet.go` 코드 작성
가상 포인트를 저장하고, 잔액 조회(`GET /api/wallet`)와 포인트 충전(`POST /api/wallet/charge`) 요청을 처리하는 파일.

* **에러 변수**
  * `ErrInvalidChargeAmount`: 충전 금액이 0원 이하일 때 돌려줄 에러 메시지 보관

* **포인트 저장소 구조체 및 함수**
  * `WalletStore`: 현재 잔액(`balance`)과 동시 접근을 막아주는 잠금 장치(`mu sync.Mutex`)를 묶어둔 구조체
  * `NewWalletStore()`: 빈 `WalletStore`를 새로 만들어 포인터로 반환하는 생성 함수
  * `Balance()`: 잠금(`Lock`)을 걸고 안전하게 현재 잔액을 읽어 반환
  * `Charge(amount int)`: 0원 이하인지 방어 코드로 먼저 확인한 뒤, 잠금을 걸고 잔액에 금액을 더해 반환

* **JSON 주고받기용 구조체**
  * `walletResponse`: 응답으로 보낼 잔액 데이터 (`{"balance": 50000}`)
  * `chargeRequest`: 충전 요청으로 받을 금액 데이터 (`{"amount": 50000}`)
  * `errorResponse`: 에러가 났을 때 보낼 메시지 데이터 (`{"error": "사유"}`)

* **응답 전송 보조 함수**
  * `writeJSON(...)`: 응답 헤더에 JSON 형식임을 적고, 상태 코드(200, 400 등)와 데이터를 JSON으로 변환해 전송
  * `writeError(...)`: 에러 메시지를 `errorResponse`에 담아 `writeJSON`으로 전송

* **웹 요청 처리 구조체 및 함수**
  * `WalletHandler`: 포인트 저장소(`*WalletStore`)를 들고 있으면서 실제 HTTP 요청을 처리하는 구조체
  * `NewWalletHandler(store)`: 밖에서 만든 `WalletStore`를 받아 `WalletHandler`에 연결해 주는 생성 함수
  * `HandleGetWallet(w, r)`: `GET /api/wallet` 요청이 오면 저장소에서 잔액을 꺼내 `200 OK`와 JSON으로 응답
  * `HandleChargeWallet(w, r)`: `POST /api/wallet/charge` 요청 본문(JSON)에서 금액을 읽고, 충전한 뒤 새 잔액을 응답. JSON 형식이 깨졌거나 금액이 0원 이하면 `400 Bad Request` 응답

### 2. `cmd/server/main.go` 수정
포인트 저장소와 핸들러를 생성해 연결하고, 요청 주소별로 실행할 처리기·함수를 지정한 뒤 8080 포트로 서버를 실행.

* `http.NewServeMux()`: 요청 주소와 처리 대상을 짝지어 둘 연결 표(`mux`) 생성
* `mux.HandleFunc("GET /api/wallet", ...)`: 잔액 조회 요청을 `HandleGetWallet` 함수에 연결
* `mux.HandleFunc("POST /api/wallet/charge", ...)`: 포인트 충전 요청을 `HandleChargeWallet` 함수에 연결
* `mux.Handle("GET /", ...)`: 나머지 화면 요청은 `web` 폴더의 정적 파일을 보내주는 `FileServer`에 연결
* `http.ListenAndServe(":8080", mux)`: 위 연결 표를 사용해 8080 포트에서 요청 대기

### 3. 프로젝트 문서 정리 (`docs/devlog.md`, `README.md`)
* `docs/devlog.md`: 날짜별 작성 파일, 구조체·함수 역할을 정리하는 프로젝트 진행 일지 생성
* `README.md`: 구현된 API 목록 표와 프로젝트 진행 일지 링크 추가

### 4. MariaDB 설치 및 DBeaver 연동
공용 지갑 한계를 해결하고 실제 서비스 흐름에 가깝게 회원·포인트 데이터를 관리하기 위해, 메모리 임시 저장 대신 MariaDB를 먼저 도입.

* **DB 서버 설치:** Rocky Linux 10.2 VM에 MariaDB 10.11 설치, 부팅 시 자동 실행 등록 및 초기 보안 설정 완료
* **DB 및 전용 계정 생성:** 한글 깨짐 방지를 위해 `utf8mb4` 문자셋으로 `office_license` 데이터베이스를 만들고, 이 DB만 접근 가능한 전용 계정(`license_app`) 분리 생성
* **DBeaver 원격 접속:** 리눅스 방화벽에서 3306 포트를 외부로 열지 않고, Windows DBeaver에서 SSH 터널(`192.168.70.100:22` → `localhost:3306`)을 통해 안전하게 연결

### 5. `db/schema_001.sql` 작성 및 `users` 테이블 생성
회원가입과 로그인 기능부터 단계별로 구현·검증하기 위한 1차 회원 테이블 설계도 작성 및 DB 반영. 추후 테이블이나 컬럼이 추가될 때 변경 이력을 추적할 수 있도록 번호 기반 파일 버전 관리 방식 적용.

* **설계 기준:** 초기 단계 테스트와 기능 검증에 집중하기 위해 민감 정보(주민등록번호 등)는 제외하고 아이디, 비밀번호, 이름, 생년월일, 연락처로 단순화하여 구성 (필요 시 컬럼·테이블 점진적 확장 예정)
* **주요 컬럼**
  * `id (BIGINT UNSIGNED, AUTO_INCREMENT)`: 회원을 내부적으로 구분하고 추후 지갑·주문 테이블과 연결할 고유 번호
  * `username (VARCHAR(50))`: 로그인용 아이디
  * `password_hash (VARCHAR(255))`: 비밀번호 평문 저장을 막기 위해 암호화(해시)한 문자열을 저장하는 컬럼
  * `name (VARCHAR(50))`: 회원 이름
  * `birth_date (DATE)`: 잘못된 날짜 입력을 DB 차원에서 막기 위해 날짜 타입으로 지정한 생년월일
  * `phone (VARCHAR(20))`: 앞자리 `0`이 유지되도록 문자열로 저장하는 연락처
  * `created_at (DATETIME, DEFAULT CURRENT_TIMESTAMP)`: 가입 일시 자동 기록
* **제약 조건 및 엔진 설정**
  * `PRIMARY KEY (id)`: 회원 고유 번호를 기본 식별값으로 지정
  * `UNIQUE KEY uk_users_username (username)`: 동일한 아이디 중복 가입 차단
  * `UNIQUE KEY uk_users_phone (phone)`: 하나의 연락처로 하나의 계정만 생성 가능하도록 제한
  * `ENGINE=InnoDB`, `utf8mb4`: 한글 지원 및 추후 결제·포인트 처리 시 데이터 일관성 보장을 위한 기본 엔진 지정

### 6. `web/index.html` 화면 구조 개편 및 로그인·회원가입 화면 구성
한 화면에 모든 정보가 한꺼번에 펼쳐져 있던 기존 구조를 상단 탭 전환 방식으로 바꾸고, 계정 기능을 위한 로그인·회원가입·마이페이지 화면 구성.

* **상단 바 및 탭 전환 구조**
  * 상단 우측에 고정되어 있던 공용 보유 포인트와 충전 버튼 제거
  * 비로그인 상태에서는 `로그인`·`회원가입` 버튼만 표시하고, 로그인했을 때만 `마이페이지` 탭과 회원 이름·`로그아웃` 버튼 노출
  * 첫 화면은 `홈` 탭(서비스 소개, 우측 3종 오피스 그래픽, 이용 안내)이 열리고, 누른 탭의 화면만 본문 중앙에 표시되도록 구성

  ![개편된 홈 화면과 상단 탭](./images/2026-12-10_web-home.png)<br>
  *▲ 상단 탭과 로그인·회원가입 버튼, 오피스 그래픽을 반영한 홈 화면*

* **로그인·회원가입 전용 화면 구성**
  * 팝업 대신 각각 독립된 화면(`view-login`, `view-signup`)으로 전환되도록 배치
  * `users` 테이블 컬럼에 맞춰 아이디(중복확인 버튼 포함), 비밀번호, 비밀번호 확인, 이름, 생년월일(연·월·일 드롭다운), 연락처(3칸 구분 입력) 폼을 좌우 2열로 구성
  * 아이디 중복확인 뒤 아이디를 다시 고치면 확인 상태를 초기화해 재확인하도록 방어 처리

  ![회원가입 화면](./images/2026-12-10_web-signup.png)<br>
  *▲ 좌우 2열 배치, 아이디 중복확인, 생년월일 선택, 연락처 3칸 입력을 적용한 회원가입 화면*

* **정품 인증 및 마이페이지 정리**
  * 정품 인증 화면에서 PC 이름 입력란을 빼고, 프로그램 선택과 CD-Key 인증이 끝나면 설치 파일 다운로드 버튼이 활성화되도록 변경
  * 포인트 조회·충전과 구매한 CD-Key 보관함을 로그인 전용 `마이페이지` 탭으로 이동

  ![정품 인증 화면](./images/2026-12-10_web-activate.png)<br>
  *▲ CD-Key 인증 완료 시 다운로드 버튼이 활성화되는 정품 인증 화면*

* **주요 화면 동작 함수 및 연동 예정 API**
  * `apiRequest(url, options)`: 백엔드 요청 전송과 에러 응답 처리를 공통으로 담당
  * `switchView(viewName)`: 선택한 탭이나 화면만 보여주고 나머지 화면 숨김 처리
  * `checkAuth()`, `renderAuthUI()`: 접속 시 로그인 여부를 확인하고 상단 계정 버튼과 `마이페이지` 탭 표시 전환
  * `initBirthDateSelectors()`, `initPhoneInputs()`: 생년월일 연·월별 일자 자동 계산 및 연락처 숫자만 입력·다음 칸 자동 이동 처리
  * `updateDownloadBox(productInfo)`: 정품 인증 결과에 따라 설치 파일 다운로드 버튼 활성화 상태 전환
  * 연동 예정 인증 API: `GET /api/auth/check-username`, `POST /api/auth/signup`, `POST /api/auth/login`, `POST /api/auth/logout`, `GET /api/auth/me`

## 날짜: 2026-12-13

### 1. 외부 패키지 설치 (`go.mod`, `go.sum`)
MariaDB 연결과 비밀번호 암호화를 위해 Go 외부 패키지 2종 설치.

* `github.com/go-sql-driver/mysql`: Go의 기본 `database/sql` 틀에서 MariaDB(MySQL)와 통신할 수 있게 해주는 드라이버
* `golang.org/x/crypto/bcrypt`: 회원가입 시 비밀번호 원문을 암호화(해시)해 저장하기 위한 Go 확장 암호화 패키지

### 2. `cmd/server/db.go` 작성
서버 시작 시 MariaDB(`office_license`)와 연결을 맺고 정상 통신 여부를 확인하는 파일.

* `openDB()`: 환경 변수(`DB_DSN`)를 먼저 확인하고, 값이 없으면 로컬 개발용 기본 접속 주소(`tcp(127.0.0.1:3306)/office_license`)로 DB 연결 생성
  * `sql.Open("mysql", dsn)`: DB 접속 정보를 담은 연결 관리 객체(`*sql.DB`) 생성 (특정 테이블이 아닌 `office_license` DB 전체와 연결되는 통로)
  * `SetMaxOpenConns`, `SetMaxIdleConns`, `SetConnMaxLifetime`: 동시에 열어둘 최대 연결 수와 유지 시간 설정
  * `db.Ping()`: 실제로 MariaDB에 신호를 보내 서버 실행 시점에 연결 성공 여부 확인

### 3. `cmd/server/auth.go` 작성
아이디 중복확인(`GET /api/auth/check-username`)과 회원가입(`POST /api/auth/signup`)을 처리하는 파일.

* **에러 변수**
  * `ErrDuplicateUsername`: 이미 사용 중인 아이디로 가입 요청 시 반환
  * `ErrDuplicatePhone`: 이미 가입된 연락처로 가입 요청 시 반환

* **DB 저장소 구조체 및 함수 (`AuthStore`)**
  * `AuthStore`: `db *sql.DB` 포인터를 보관하며 인증 관련 SQL 실행을 담당 (하나의 `*sql.DB`로 여러 테이블 SQL 실행 가능)
  * `NewAuthStore(db)`: 밖에서 연 DB 연결을 받아 `AuthStore`를 생성해 반환
  * `ExistsUsername(username)`: `SELECT COUNT(*)` 쿼리와 `?` 자리표시자를 사용해 아이디 존재 여부 조회
  * `CreateUser(...)`: `INSERT INTO users`로 회원 정보 저장 후 생성된 `id` 반환. MariaDB 중복 키 에러(코드 `1062`) 발생 시 아이디·연락처 중복 에러로 구분해 반환

* **웹 요청 처리 구조체 및 함수 (`AuthHandler`)**
  * `AuthHandler`: `store *AuthStore` 포인터를 인자로 넘겨받아 HTTP 요청 처리와 DB 작업 역할 분리
  * `HandleCheckUsername(w, r)`: 아이디 형식을 먼저 검사한 뒤 `ExistsUsername`으로 중복 여부를 조회해 JSON으로 응답
  * `HandleSignup(w, r)`: 요청 본문 크기 제한(`1MB`), 입력값 검증, `bcrypt` 비밀번호 암호화, DB 저장을 순서대로 처리하고 완료 시 `201 Created` 응답

* **입력값 검증 보조 함수**
  * `validateUsername(username)`: 3~50자 길이 확인 및 영문·숫자·밑줄(`_`) 외 한글·공백·특수문자 차단
  * `normalizePhone(s)`: 숫자와 하이픈(`-`) 외 문자가 섞여 있으면 거절하고, 정상 입력이면 하이픈을 제거한 숫자(10~11자리)만 반환

### 4. `cmd/server/main.go` 수정
서버 시작 시 `openDB()`로 MariaDB 연결을 확인하고, `ListenAndServe` 호출 전에 `AuthStore`·`AuthHandler`를 생성해 인증 주소 2개를 `mux`에 연결.

* `mux.HandleFunc("GET /api/auth/check-username", ...)`: 아이디 중복확인 요청 연결
* `mux.HandleFunc("POST /api/auth/signup", ...)`: 회원가입 요청 연결

### 5. `web/index.html` 화면 사용성 개선 및 회원가입 동작 검증
* **중앙 안내 팝업 전환:** 우측 하단에 잠깐 떴다 사라지던 알림창(`toast`)을 화면 중앙 안내 팝업(`alertModal`)으로 변경해 `확인` 버튼이나 `Esc` 키로 닫도록 수정 (아이디 중복확인 결과도 중앙 팝업으로 표시)
* **로그인 화면 입력값 초기화:** 로그인 화면 진입 시 기존 입력값을 비우고, 브라우저 자동완성 속성(`autocomplete="off"`, `one-time-code`)을 적용해 이전 시도 정보가 남지 않도록 개선
* **DB 저장 검증:** 브라우저 회원가입 후 DBeaver에서 `users` 테이블 조회 결과, 비밀번호 암호화(`$2a$10$...`) 저장 및 연락처 하이픈 제거 저장 확인

  ![DBeaver users 테이블 저장 확인](./images/2026-12-13_users-table-insert.png)<br>
  *▲ 회원가입 후 MariaDB users 테이블에 암호화된 비밀번호와 숫자 연락처가 저장된 모습*