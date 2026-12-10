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
