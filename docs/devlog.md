# 프로젝트 진행 일지
**기간:** 2026-12-09 ~

## 날짜: 2026-12-09

### 1. 개발 환경 및 저장소 초기 구성
프로젝트를 진행할 리눅스 개발 서버와 GitHub 저장소 기본 세팅 완료.

* **개발 서버:** VMware Rocky Linux 10.2 환경 구성(RAM 8GB, CPU 4코어) 및 **SSH 키 접속** 설정
* **저장소 연동:** GitHub(`cjsarkii/personal-office-license`) 연결 및 초기 폴더 구조 푸시

---

### 2. `web/index.html` 초기 작성
퍼스널 오피스 3종(퍼스널워드·퍼스널셀·퍼스널포인트) 구매와 키 관리를 테스트할 웹 화면 구성.

* **화면 구성:** 포인트 조회·충전, 상품 구매, CD-Key 상태 조회, 프로그램별 정품 인증, 환불 탭 UI 구현
* **API 요청 구조:** 상대 경로(`/api/...`)로 백엔드에 요청을 보내고, 구매 요청 시 **중복 결제 방지용 키(`Idempotency-Key`)**를 헤더에 함께 전송하도록 작성

---

### 3. `cmd/server/main.go` 초기 작성
`web` 폴더 안의 정적 파일(`index.html`)을 **8080 포트**로 브라우저에 띄워주는 기본 HTTP 서버 구성.

---

### 4. `docs/troubleshooting.md` 구조 생성
개발 과정에서 발생한 오류와 해결 내용을 날짜별로 정리하는 문서와 캡처 보관 폴더(`docs/images/`) 생성.

## 날짜: 2026-12-10

### 1. `cmd/server/wallet.go` 초기 작성
가상 포인트를 서버 메모리에 저장하고 잔액 조회와 포인트 충전 요청을 처리하는 초기 API 구현.

* **잔액 조회 · 충전 API:** `GET /api/wallet`으로 현재 잔액을 조회하고, `POST /api/wallet/charge`로 포인트를 충전
* **동시성 · 입력 방어:** 메모리 잠금(`sync.Mutex`)으로 동시 충전 꼬임을 막고, **0원 이하 충전 요청은 오류 응답으로 차단**
* **JSON 응답 통일:** 정상 응답과 오류 사유를 일관된 JSON 형식으로 반환

---

### 2. `cmd/server/main.go` 수정
포인트 저장소와 요청 처리기를 생성해 연결하고, API 주소와 정적 화면 경로를 라우터에 등록한 뒤 **8080 포트**로 서버 실행.

* **API 연결:** `GET /api/wallet`, `POST /api/wallet/charge` 요청을 지갑 처리기로 연결
* **화면 서빙:** 나머지 `GET /` 요청은 `web` 폴더의 정적 파일을 응답하도록 연결

---

### 3. 프로젝트 문서 정리 (`docs/devlog.md`, `README.md`)
* `docs/devlog.md`: 날짜별 구현 내용과 검증 결과를 정리하는 프로젝트 진행 일지 생성
* `README.md`: 구현된 API 목록 표와 프로젝트 진행 일지 링크 추가

---

### 4. MariaDB 설치 및 DBeaver 연동
공용 지갑 한계를 해결하고 회원·포인트 데이터를 실제 DB에 보관하기 위해 **MariaDB** 도입.

* **DB 서버 설치:** Rocky Linux 10.2 VM에 MariaDB 10.11 설치, 부팅 시 자동 실행 등록 및 초기 보안 설정 완료
* **DB 및 전용 계정 생성:** 한글 깨짐 방지를 위해 **`utf8mb4` 문자셋**으로 `office_license` 데이터베이스를 만들고, 이 DB만 접근 가능한 전용 계정(`license_app`) 분리 생성
* **DBeaver 원격 접속:** 리눅스 방화벽에서 3306 포트를 외부로 열지 않고, Windows DBeaver에서 **SSH 터널**(`192.168.70.100:22` → `localhost:3306`)로 연결

---

### 5. `db/schema_001.sql` 작성 및 `users` 테이블 생성
**회원가입 · 로그인** 기능을 위한 회원 테이블을 설계하고, 한글 지원과 민감 정보 제외 기준으로 DB에 반영.

**신규 테이블 구조 (`users`)**

```mermaid
erDiagram
    users {
        BIGINT id PK "회원 고유 번호 (자동 증가)"
        VARCHAR username UK "로그인 아이디"
        VARCHAR password_hash "암호화된 비밀번호"
        VARCHAR name "회원 이름"
        DATE birth_date "생년월일"
        VARCHAR phone UK "연락처 (앞자리 0 유지)"
        DATETIME created_at "가입 일시 (자동 기록)"
    }
```

**설계 포인트 · 주의사항**

| 항목 | 내용 |
| :--- | :--- |
| **비밀번호 암호화** | 원문 대신 **암호화(해시) 값**만 `password_hash`에 저장해 DB 유출 시 평문 노출 방지 |
| **중복 가입 차단** | `username`과 `phone`에 `UNIQUE` 제약을 걸어 **아이디 중복**과 **1개 연락처당 다중 가입**을 DB 차원에서 차단 |
| **날짜 · 연락처 형식** | 생년월일은 `DATE` 타입으로 잘못된 날짜 저장을 막고, 연락처는 앞자리 `0`이 사라지지 않도록 문자열(`VARCHAR`)로 보관 |
| **가입 일시 자동 기록** | `created_at`에 `DEFAULT CURRENT_TIMESTAMP`를 지정해 가입 시각 자동 저장 |

---

### 6. `web/index.html` 화면 구조 개편 및 로그인·회원가입 화면 구성
한 화면에 모든 기능이 펼쳐져 있던 초기 구조를 **상단 탭 전환 방식**으로 바꾸고, 계정 기능을 위한 화면 구성.

* **상단 바 및 탭 전환 구조**
  * 상단 우측의 공용 보유 포인트와 충전 버튼 제거
  * 비로그인 상태에서는 `로그인`·`회원가입` 버튼만 표시하고, 로그인 시 `마이페이지` 탭과 회원 이름·`로그아웃` 버튼 노출
  * 첫 화면은 `홈` 탭이 열리고, 누른 탭의 화면만 본문 중앙에 표시되도록 구성

  ![개편된 홈 화면과 상단 탭](./images/2026-12-10_web-home.png)<br>
  *▲ 상단 탭과 로그인·회원가입 버튼, 오피스 그래픽을 반영한 홈 화면*

* **로그인·회원가입 전용 화면 구성**
  * 팝업 대신 독립된 로그인·회원가입 화면으로 전환되도록 배치
  * `users` 테이블 컬럼에 맞춰 아이디(중복확인 버튼 포함), 비밀번호, 비밀번호 확인, 이름, 생년월일(연·월·일 드롭다운), 연락처(3칸 구분 입력) 폼을 좌우 2열로 구성
  * 아이디 중복확인 뒤 아이디를 다시 고치면 확인 상태를 초기화해 재확인하도록 방어 처리

  ![회원가입 화면](./images/2026-12-10_web-signup.png)<br>
  *▲ 좌우 2열 배치, 아이디 중복확인, 생년월일 선택, 연락처 3칸 입력을 적용한 회원가입 화면*

* **정품 인증 및 마이페이지 정리**
  * 정품 인증 화면에서 PC 이름 입력란을 빼고, 프로그램 선택과 CD-Key 인증 완료 시 **설치 파일 다운로드 버튼이 활성화**되도록 변경
  * 포인트 조회·충전과 구매한 CD-Key 보관함을 로그인 전용 `마이페이지` 탭으로 이동

  ![정품 인증 화면](./images/2026-12-10_web-activate.png)<br>
  *▲ CD-Key 인증 완료 시 다운로드 버튼이 활성화되는 정품 인증 화면*

## 날짜: 2026-12-13

### 1. 외부 패키지 설치 (`go.mod`, `go.sum`)
MariaDB 연결과 비밀번호 암호화를 위해 Go 외부 패키지 2종 설치.

* `github.com/go-sql-driver/mysql`: Go 기본 `database/sql`에서 MariaDB(MySQL)와 통신하기 위한 드라이버
* `golang.org/x/crypto/bcrypt`: 회원가입 시 **비밀번호 원문을 암호화(해시)**해 저장하기 위한 암호화 패키지

---

### 2. `cmd/server/db.go` 작성
서버 시작 시 **MariaDB와 연결을 맺고 정상 통신 여부를 확인**하는 DB 연결 기능 구성.

* **접속 주소 관리:** 환경 변수(`DB_DSN`)를 우선 사용하고, 값이 없으면 로컬 개발용 기본 TCP 주소(`127.0.0.1:3306`)로 연결
* **연결 풀 · 기동 검증:** 최대 동시 연결 수와 유지 시간을 설정하고, 서버 시작 시점에 DB 응답(`Ping`)으로 실제 연결 성공 여부 확인

---

### 3. `cmd/server/auth.go` 작성 (아이디 중복확인 · 회원가입)
회원가입 전 **아이디 중복 여부 확인**과 입력값 검증 · 비밀번호 암호화를 거쳐 **신규 계정을 등록**하는 인증 기능 구현.

* **입력값 검증:** 아이디는 **3~50자 영문·숫자·밑줄(`_`)만 허용**하고, 연락처는 숫자와 하이픈 외 문자가 섞이면 오류로 거절한 뒤 하이픈을 빼고 저장
* **보안 · 방어:** 요청 본문 크기를 **`1MB`로 제한**하고, 비밀번호는 **`bcrypt`로 암호화**해 저장
* **중복 차단:** MariaDB 중복 오류(`1062`) 발생 시 아이디 중복과 연락처 중복을 구분해 안내 응답

---

### 4. `web/index.html` 사용성 개선 및 회원가입 동작 검증
* **중앙 안내 팝업 전환:** 우측 하단에 잠깐 떴다 사라지던 알림창을 **화면 중앙 안내 팝업**으로 변경해 `확인` 버튼이나 `Esc` 키로 닫도록 수정

  ![중앙 안내 팝업 적용 화면](./images/2026-12-13_alert-modal.png)<br>
  *▲ 화면 중앙 안내 팝업으로 개선한 모습*

* **로그인 입력값 초기화:** 로그인 화면 진입 시 이전 입력값을 비우고, 브라우저 자동 채우기 방지 속성 적용
* **DB 저장 검증:** 브라우저 회원가입 후 DBeaver에서 `users` 테이블을 조회해 **비밀번호 암호화(`$2a$10$...`)**와 연락처 숫자 저장 확인

  ![DBeaver users 테이블 저장 확인](./images/2026-12-13_users-table-insert.png)<br>
  *▲ 회원가입 후 MariaDB users 테이블에 암호화된 비밀번호와 숫자 연락처가 저장된 모습*

---

### 5. 스키마 주석 정리 및 `sessions` 테이블 생성 (`db/schema_001.sql`, `db/schema_002.sql`)
**로그인 상태를 DB에서 관리**하기 위해 세션 테이블을 생성하고, 기존 스키마의 테이블 · 컬럼 설명 주석을 정리.

**신규 테이블 구조 (`sessions`)**

```mermaid
erDiagram
    sessions {
        CHAR session_id PK "무작위 64자 세션 키"
        BIGINT user_id FK "로그인한 회원 번호"
        DATETIME expires_at "세션 만료 시각"
        DATETIME created_at "세션 생성 일시"
    }
```

**테이블 연결 관계**

```mermaid
erDiagram
    direction LR
    users ||--o{ sessions : "회원 1명당 여러 세션 가능"

    users {
        BIGINT id PK
        VARCHAR username UK
        VARCHAR phone UK
    }
    sessions {
        CHAR session_id PK
        BIGINT user_id FK
        DATETIME expires_at
    }
```

**설계 포인트 · 주의사항**

| 항목 | 내용 |
| :--- | :--- |
| **무작위 64자 세션 키** | `session_id`를 `CHAR(64)` 기본 키로 두어 **추측 불가능한 세션 식별자**를 빠르게 단건 조회 |
| **회원 삭제 연동** | `user_id` 외래 키에 `ON DELETE CASCADE`를 적용해 **회원 삭제 시 연결된 세션도 함께 정리** |
| **조회 · 정리 인덱스** | 특정 회원의 세션 조회(`user_id`)와 **만료 세션 정리**(`expires_at`) 속도를 확보하기 위해 인덱스 2개 추가 |
| **스키마 주석 통일** | `db/schema_001.sql`과 `db/schema_002.sql`에 테이블 목적·컬럼 역할·제약 조건 설명 주석(`--`) 일괄 기록 |

---

### 6. 로그인 · 유지 · 로그아웃 API 구현 (`cmd/server/auth.go`, `cmd/server/main.go`)
**세션 쿠키 방식**으로 **로그인 · 로그인 상태 유지 확인 · 로그아웃**을 처리하는 회원 인증 흐름 구현.

* **로그인 (`POST /api/auth/login`):** 아이디 조회와 `bcrypt` 비밀번호 대조 후 **추측 불가능한 무작위 64자 세션 키**를 `sessions` 테이블에 저장하고, **24시간 `HttpOnly` 쿠키** 발급
* **로그인 유지 (`GET /api/auth/me`):** 쿠키의 세션 키가 DB에 살아 있는지 확인해 회원 정보 반환 (만료 시 브라우저 쿠키도 함께 삭제)
* **로그아웃 (`POST /api/auth/logout`):** DB에서 해당 세션 행을 즉시 삭제하고 브라우저 쿠키도 함께 만료 처리

---

### 7. 웹 로그아웃 연동 및 세션 동작 검증
* **로그아웃 연동:** 상단 로그아웃 버튼 클릭 시 `POST /api/auth/logout` 호출 후 화면 메모리 상태(회원 정보·잔액·보관함) 초기화 및 홈 화면 이동
* **동작 검증:** 로그인 시 `HttpOnly` 쿠키 발급 및 DBeaver `sessions` 행 생성, **새로고침(F5) 시 로그인 유지**, 로그아웃 시 DB 행·브라우저 쿠키 동시 삭제 확인

  | 브라우저 쿠키 발급 | DBeaver `sessions` 저장 |
  | :---: | :---: |
  | ![세션 쿠키 발급 확인](./images/2026-12-13_session-cookie.png) | ![sessions 테이블 저장 확인](./images/2026-12-13_sessions-table.png) |
  | *▲ 개발자 도구에서 확인한 HttpOnly 세션 쿠키* | *▲ MariaDB sessions 테이블에 저장된 세션 행* |

---

### 8. 문서 정리 (`README.md`, `docs/checkpoint_01_auth_http.md`, `docs/troubleshooting.md`)
* `README.md`: 기록 문서를 전체 기록·중간 기록으로 분리하고, API 목록을 메서드(`GET`/`POST`)별 2열 표로 재정리
* `docs/checkpoint_01_auth_http.md`: 세션 쿠키 도입 배경, 인증 흐름, 브라우저·Go 소켓 통신 원리를 도식화한 **1차 중간 점검 문서** 작성
* `docs/troubleshooting.md`: 로그인 유지 방식 비교 결정 및 24시간 쿠키 공용 PC 보안 한계 기록

## 날짜: 2026-12-14

### 1. `wallets` 테이블 생성 및 회원가입 시 0원 지갑 동시 생성
**회원별 포인트 관리**를 위해 지갑 테이블을 생성하고, 회원가입 시 **트랜잭션**으로 회원 저장과 **0원 지갑 생성**을 함께 처리.

**신규 테이블 구조 (`wallets`)**

```mermaid
erDiagram
    wallets {
        BIGINT user_id PK,FK "회원 번호 (1인 1지갑)"
        BIGINT balance "보유 포인트 (기본값 0원)"
        DATETIME created_at "지갑 생성 일시"
        DATETIME updated_at "잔액 최종 변경 일시"
    }
```

**테이블 연결 관계**

```mermaid
erDiagram
    direction LR
    users ||--o{ sessions : "회원 1명당 여러 세션 가능"
    users ||--|| wallets : "회원 1명당 지갑 1개"

    users {
        BIGINT id PK
        VARCHAR username UK
        VARCHAR phone UK
    }
    sessions {
        CHAR session_id PK
        BIGINT user_id FK
        DATETIME expires_at
    }
    wallets {
        BIGINT user_id PK,FK
        BIGINT balance
    }
```

**설계 포인트 · 주의사항**

| 항목 | 내용 |
| :--- | :--- |
| **1인 1지갑 보장** | `user_id`를 기본 키(`PK`)이자 외래 키(`FK`)로 지정해 **회원 1명당 지갑 1개**만 생성되도록 제한 |
| **음수 잔액 차단** | `balance`에 `CHECK (balance >= 0)` 제약을 걸어 코드 오류가 나도 **0원 미만 잔액 저장**을 DB 차원에서 차단 |
| **회원 삭제 연동** | 외래 키에 `ON DELETE CASCADE`를 적용해 회원 삭제 시 해당 지갑 행도 함께 정리 |
| **회원가입 트랜잭션** | 회원가입 시 `users` 저장과 **0원 지갑 생성**을 하나의 트랜잭션으로 묶어 중간 실패 시 자동 취소 |

---

### 2. `cmd/server/wallet.go` 회원별 DB 지갑 전환 및 동작 검증
1인용 메모리 지갑을 제거하고, **세션 쿠키로 본인 확인 후 MariaDB `wallets` 테이블을 조회·충전**하는 구조로 전환.

* **본인 지갑 전용 접근:** 세션 쿠키로 로그인 회원을 확인해 본인 지갑만 조회·충전 가능하며, 비로그인·만료 쿠키 요청은 차단
* **동시 충전 보호:** Go 메모리 잠금 대신 **DB 트랜잭션과 행 잠금(`SELECT ... FOR UPDATE`)**으로 동시 충전 누락 방지
* **금액 한도 · 본문 방어:** 요청 본문 `1MB` 제한, 음수·0원 차단, **1회 최대 100만 원 · 최대 보유 1억 원** 상한 검증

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

4. **비로그인 상태 `curl` 호출 시 차단 확인**

  | 비로그인 포인트 조회 요청 | 비로그인 포인트 충전 요청 |
  | :---: | :---: |
  | ![비로그인 포인트 조회 API 차단](./images/2026-12-14_wallet-401-block-view.png) | ![비로그인 포인트 충전 API 차단](./images/2026-12-14_wallet-401-block-plus.png) |

5. **음수(`-10000`) 및 1회 한도 초과(`2000000`) 충전 시 차단 확인**

  | 음수 값 충전 요청 | 한도 초과 충전 요청 |
  | :---: | :---: |
  | ![음수 충전 차단](./images/2026-12-14_wallet-400-limit-mi.png) | ![한도 초과 충전 차단](./images/2026-12-14_wallet-400-limit-pl.png) |

---

### 3. DB 스키마 파일명 정리 및 `products` 테이블 생성
기존 스키마 파일명 끝에 테이블명을 붙여 한눈에 구분되도록 정리(`예: schema_001_users.sql`)하고, 퍼스널 오피스 **9종 상품 · 가격 · 재고**를 관리할 `db/schema_004_products.sql` 작성 및 MariaDB 반영.

**신규 테이블 구조 (`products`)**

```mermaid
erDiagram
    products {
        VARCHAR product_code PK "상품 코드 (WORD-STD 등 9종)"
        VARCHAR product_family "제품군 (WORD · CELL · POINT)"
        VARCHAR tier "에디션 등급 (STD · PRO · ENT)"
        VARCHAR product_name "화면 표시 상품명"
        BIGINT price "판매 가격 (원)"
        INT stock "잔여 재고 (초기 각 10개)"
        INT sort_order "스토어 노출 순서 (1~9)"
        DATETIME created_at "등록 일시"
        DATETIME updated_at "수정 일시"
    }
```

**설계 포인트 · 주의사항**

| 항목 | 내용 |
| :--- | :--- |
| **가격 · 재고 음수 방지** | `price`와 `stock`에 `CHECK (>= 0)` 제약을 걸어 **음수 가격 저장이나 재고 초과 차감**을 DB 차원에서 차단 |
| **노출 순서 고정** | 기본 키(`product_code`) 알파벳순으로 조회되는 문제를 막기 위해 **`sort_order` 컬럼**(1~9)을 두고 정렬 기준으로 활용 |
| **조회 인덱스** | `(product_family, sort_order)` 복합 인덱스를 추가해 제품군별 정렬 조회 속도 확보 |

---

### 4. `web/index.html` 3파일 분리 (`index.html`, `style.css`, `app.js`)
한 파일에 섞여 길어지던 웹 화면 코드를 **구조(`web/index.html`) · 스타일(`web/style.css`) · 스크립트(`web/app.js`)** 3개 파일로 분리하고 개발자 도구 네트워크 탭에서 정상 로딩 확인.

---

### 5. `cmd/server/product.go` 작성 및 스토어 화면 DB 연동
`products` 테이블에서 **9종 상품과 실시간 재고를 조회하는 API를 구현**하고, 프론트엔드 임시 하드코딩 목록 대신 **실제 DB 데이터**를 받아 스토어 화면에 표시하도록 연동.

```mermaid
flowchart LR
    A[web/app.js<br/>스토어 화면] -->|GET /api/products| B[product.go<br/>상품 조회 API]
    B -->|SELECT ORDER BY sort_order| C[(MariaDB<br/>products)]
    C -->|9종 상품 · 재고| B
    B -->|JSON 응답| A
```

* **비로그인 허용 조회:** `GET /api/products`는 로그인 없이도 접근 가능하며, **`ORDER BY sort_order ASC`**로 항상 `STANDARD → PRO → ENTERPRISE` 순서 보장
* **실시간 재고 반영:** 프론트엔드 임시 가격·재고를 제거하고 초기 실행과 스토어 탭 전환 시마다 DB 최신 재고를 불러와 품절(빨강·구매 비활성화)·잔여 수량 즉시 표시

**동작 검증**

1. **DB 반영 확인:** `products` 테이블 생성 및 9종 상품·초기 재고(10개)·`sort_order`(1~9) 확인

  ![products 테이블 반영 확인](./images/2026-12-14_products_db.png)

2. **API 응답 및 메서드 차단 확인:** `curl`로 `GET /api/products` 9종 순서 정상 응답, 허용되지 않은 `POST /api/products` 메서드 차단 확인

  | GET /api/products 정상 응답 | POST /api/products 메서드 차단 |
  | :--- | :--- |
  | ![GET /api/products 정상 응답](./images/2026-12-14_products_get_200.png) | ![POST /api/products 메서드 차단](./images/2026-12-14_products_post_405.png) |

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

  * **스토어 탭 재진입 및 실시간 반영 확인:** 스토어 탭으로 돌아오자 새로고침 없이 `GET /api/products`가 자동 호출되며 **품절(빨강 · 구매 버튼 비활성화) · 잔여 3개(노랑) · 잔여 10개(초록)**로 즉시 갱신 (확인 후 재고 10개 복구)

    ![스토어 탭 전환 후 실시간 반영](./images/2026-12-14_products_store_after.png)<br>
    *▲ 스토어 탭 전환만으로 GET /api/products 호출 및 변경된 재고(품절 / 3 / 10) 즉시 반영*

## 날짜: 2026-12-15

### 1. `orders` · `license_keys` 테이블 설계 및 생성
**상품 구매 이력**과 **발급된 CD-Key**를 안전하게 보관할 주문 · 라이선스 테이블을 설계하고 DB에 반영.

**신규 테이블 구조 (`orders` · `license_keys`)**

```mermaid
erDiagram
    orders {
        BIGINT id PK "주문 고유 번호"
        BIGINT user_id FK "구매 회원 번호"
        VARCHAR product_code FK "구매 상품 코드"
        BIGINT price "구매 당시 결제 금액"
        VARCHAR status "주문 상태 (PAID · REFUNDED)"
        VARCHAR idempotency_key "중복 결제 방지 키"
        DATETIME created_at "주문 일시"
        DATETIME refunded_at "환불 완료 시각 (초기 NULL)"
    }
    license_keys {
        BIGINT id PK "라이선스 고유 번호"
        VARCHAR license_key UK "발급된 CD-Key"
        BIGINT order_id UK,FK "연결 주문 번호 (1주문 1키)"
        BIGINT user_id FK "소유 회원 번호"
        VARCHAR product_code FK "대상 상품 코드"
        VARCHAR status "키 상태 (UNUSED · ACTIVATED · REVOKED)"
        DATETIME created_at "발급 일시"
        DATETIME activated_at "정품 인증 시각 (초기 NULL)"
        DATETIME revoked_at "환불 회수 시각 (초기 NULL)"
    }
```

**테이블 연결 관계**

```mermaid
erDiagram
    direction LR
    users ||--o{ orders : "회원이 여러 주문 가능"
    products ||--o{ orders : "상품이 여러 주문에 포함"
    orders ||--|| license_keys : "주문 1건당 CD-Key 1개"
    users ||--o{ license_keys : "키 소유 회원"
    products ||--o{ license_keys : "발급 대상 상품"

    users {
        BIGINT id PK
    }
    products {
        VARCHAR product_code PK
    }
    orders {
        BIGINT id PK
        BIGINT user_id FK
        VARCHAR product_code FK
    }
    license_keys {
        BIGINT id PK
        VARCHAR license_key UK
        BIGINT order_id UK,FK
        BIGINT user_id FK
        VARCHAR product_code FK
    }
```

**설계 포인트 · 주의사항**

| 항목 | 내용 |
| :--- | :--- |
| **결제 금액 별도 저장** | `orders.price`에 **구매 당시 결제 금액**을 따로 기록해 추후 상품 가격이 바뀌어도 원래 결제 금액 기준으로 환불 가능 |
| **중복 결제 차단** | `orders`에 `(user_id, idempotency_key)` `UNIQUE` 제약을 걸어 **같은 회원의 동일 요청 키 재결제**를 DB 차원에서 차단 |
| **1주문 1키 보장** | `license_keys`의 `license_key`와 `order_id`에 각각 `UNIQUE` 제약을 걸어 **중복 키 발급 차단**과 **주문 1건당 키 1개** 보장 |
| **허용 상태 제한** | `CHECK` 제약으로 주문은 `PAID` · `REFUNDED`, 키는 `UNUSED` · `ACTIVATED` · `REVOKED` 외의 값 저장 차단 |
| **이력 삭제 보호** | 회원·상품·주문 외래 키에 **삭제 제한**(`ON DELETE RESTRICT`)을 적용해 구매·발급 기록이 남은 데이터의 임의 삭제 방지 |
| **조회 인덱스** | 회원별 최신 내역 조회 속도를 위해 `orders`와 `license_keys`에 각각 `(user_id, created_at)` 인덱스 추가 |

---

### 2. 학습 노트 신설 (`docs/study_notes.md`, `README.md`)
진행 일지·트러블슈팅과 별개로 개발 중 생소한 개념과 동작 원리를 쉽게 정리해 두기 위해 학습 노트 문서를 추가.

* `docs/study_notes.md`: DB 인덱스(`KEY`), `UNIQUE KEY`, `CONSTRAINT`의 역할과 동작 흐름을 표·다이어그램·코드 예시로 정리
* `README.md`: 기록 문서(전체 기록) 목록에 학습 노트 링크 추가

---

### 3. Go 공용 기능 분리 (`response.go` · `auth.go` · `wallet.go`)
JSON 응답 전송이나 로그인 쿠키 확인처럼 여러 API에서 반복해서 쓰는 공용 코드를 역할별 파일로 분리해 중복과 수정 누락 위험 제거.

| 파일 | 변경 내용 |
| :--- | :--- |
| `cmd/server/response.go` | 지갑 파일에 있던 **JSON 정상·오류 응답 처리**를 전용 파일로 분리 |
| `cmd/server/auth.go` | **로그인 세션 쿠키 확인 로직**을 공용 함수로 모아 모든 인증 필요 API가 함께 사용하도록 통일 |
| `cmd/server/wallet.go` | 중복 코드를 제거하고 공용 응답·인증 함수를 호출하도록 정리 |

---

### 4. `cmd/server/order.go` 작성 및 상품 구매 API(`POST /api/orders`) 구현
로그인한 회원이 **가상 포인트로 상품을 구매**하고, 결제와 동시에 **전용 CD-Key를 발급**받는 주문 처리 기능 구현.

```mermaid
flowchart LR
    A["클라이언트<br/>POST /api/orders<br/>(쿠키 · Idempotency-Key)"] --> B["order.go<br/>주문 처리 API"]
    B --> C["1. 지갑 잠금<br/>(wallets FOR UPDATE)"]
    C --> D["2. 중복 키 확인<br/>(orders 일반 조회)"]
    D --> E["3. 상품 잠금 · 검증<br/>(products FOR UPDATE)"]
    E --> F["4. 차감 · 저장 확정<br/>(지갑 · 재고 · 주문 · 키)"]
```

* **단일 트랜잭션 처리:** 지갑 잔액 차감, 상품 재고 차감, 주문 저장, CD-Key 발급을 **하나의 트랜잭션**으로 묶어 중간 실패 시 전체 취소
* **교착 상태 · 초과 판매 방지:** 항상 **`wallets` → `products` 순서로 `FOR UPDATE` 행 잠금**을 걸어 동시 구매 경합과 재고 초과 판매 차단
* **중복 결제 방지 (`Idempotency-Key`):** 같은 키·같은 상품 재요청 시 추가 차감 없이 기존 결과를 그대로 재응답하고, 다른 상품으로 변조 시 차단
* **CD-Key 생성:** 혼동 쉬운 글자(`0`, `1`, `O`, `I`, `L`)를 제외한 **`{제품군}-XXXX-XXXX-XXXX`** 형식으로 발급하며, 키 중복(`1062`) 시 최대 3회 재시도

**동작 검증 (`go run -race ./cmd/server` — 테스트 계정 `buyer_a`, `buyer_b` 쿠키 발급 후 검증)**

1. **기본 방어 코드 차단 확인:** 비로그인, `Idempotency-Key` 헤더 누락, 없는 상품 코드, 잔액 부족 요청 차단 확인

    | 비로그인 요청 차단 | Idempotency-Key 누락 차단 |
    | :--- | :--- |
    | ![비로그인 주문 차단](./images/2026-12-15_order_err_401.png) | ![Idempotency-Key 누락 차단](./images/2026-12-15_order_err_no_key.png) |

    | 없는 상품 코드 차단 | 잔액 부족 차단 |
    | :--- | :--- |
    | ![없는 상품 코드 차단](./images/2026-12-15_order_err_not_found.png) | ![잔액 부족 차단](./images/2026-12-15_order_err_balance.png) |

2. **정상 구매 및 4개 테이블 반영 확인:** `buyer_a` 50,000포인트 충전 후 `WORD-STD` 구매 시 정상 응답과 함께 지갑 차감, 재고 1개 감소, `orders`(`PAID`) 및 `license_keys`(`UNUSED`) 동시 생성 확인

    | 정상 구매 응답 | 4개 테이블 동시 반영 (MariaDB) |
    | :--- | :--- |
    | ![정상 구매 응답](./images/2026-12-15_order_create_201.png) | ![구매 후 4개 테이블 반영](./images/2026-12-15_order_create_db.png) |

3. **`Idempotency-Key` 중복 결제 방지 확인**
  * 같은 키·같은 상품 재요청 시 추가 차감 없이 기존 주문 번호와 CD-Key 재응답, 같은 키·다른 상품 요청 시 차단
  * 동일 키로 **5개 요청을 동시 전송해도 1건만 결제**되고 나머지 4건은 재응답으로 처리되어 딱 1번만 차감됨을 확인

    | 단건 재요청 · 타 상품 변조 차단 | 동일 키 5건 동시 요청 (결제 1건 · 재응답 4건) |
    | :--- | :--- |
    | ![중복 키 재요청 및 변조 차단](./images/2026-12-15_order_idem_single.png) | ![동일 키 5건 동시 요청](./images/2026-12-15_order_idem_burst.png) |

4. **재고 1개 동시 경합 확인:** `WORD-STD` 재고 1개 상태에서 `buyer_a` · `buyer_b` 동시 구매 시 `-race` 경고 없이 **1명만 구매 성공**, 나머지 **1명은 품절 차단** 확인

  | 재고 1개 동시 구매 응답 (성공 1건 · 품절 1건) | 경합 후 DB 잔액 · 재고 확인 |
  | :--- | :--- |
  | ![재고 1개 동시 경합](./images/2026-12-15_order_race_after.png) | ![경합 후 DB 잔액 재고](./images/2026-12-15_order_race_db.png) |

---

### 5. 내 주문 · CD-Key 목록 조회 API(`GET /api/orders`) 구현 및 마이페이지 보관함 연동
로그인한 회원이 **본인의 구매 내역과 발급된 CD-Key 목록**을 DB에서 직접 불러오도록 구현하고, **마이페이지 보관함과 스토어 재고를 DB 기준으로 동기화**.

```mermaid
flowchart LR
    A["web/app.js<br/>새로고침 · 마이페이지 · 구매 직후"] -->|GET /api/orders| B["order.go<br/>주문 목록 조회 API"]
    B -->|SELECT JOIN<br/>최신순 조회| C[("MariaDB<br/>orders · license_keys · products")]
    C -->|본인 주문 · 키 목록| B
    B -->|JSON 응답| A
```

* **본인 주문 최신순 조회:** `orders` · `license_keys` · `products` 3개 테이블을 조인해 로그인 회원의 보유 키를 최신순으로 반환
* **화면 자동 동기화:** 새로고침(F5), 로그인 직후, 마이페이지 진입, 상품 구매 완료 시마다 DB에서 최신 주문 목록과 잔여 재고를 다시 불러와 보관함과 재고 표시 일치

**동작 검증 (`go run -race ./cmd/server`)**

1. **브라우저 상품 구매 및 실시간 재고 감소 확인:** 스토어에서 `퍼스널워드 프로` 구매 완료 팝업과 잔여 재고 감소(10개 → 9개) 및 잔액 부족 시 구매 차단 확인

  | 상품 구매 완료 팝업 | 구매 후 스토어 실시간 재고 감소 | 보유 포인트 부족 시 차단 |
  | --- | --- | --- |
  | ![상품 구매 완료 팝업](./images/2026-12-15_browser_order_success.png) | ![구매 후 재고 감소](./images/2026-12-15_browser_stock_decreased.png) | ![포인트 부족 차단](./images/2026-12-15_browser_insufficient_balance.png) |

2. **마이페이지 보관함 새로고침 유지 및 키 복사 확인:** 새로고침(F5) 후에도 구매한 CD-Key·주문번호·구매일시 유지 및 키 복사 버튼 정상 동작 확인

    | 새로고침 후 마이페이지 보관함 유지 | CD-Key 복사 완료 팝업 |
    | --- | --- |
    | ![마이페이지 보관함 유지](./images/2026-12-15_mypage_orders_persist.png) | ![CD-Key 복사 완료 팝업](./images/2026-12-15_mypage_copy_key.png) |

---

### 6. 조회 · 인증 · 환불 입력 형식 통일 (CD-Key 기준 개선)
초기 화면의 입력 예시가 실제 발급 형식과 다르고 환불 신청 탭만 주문번호 입력을 요구하던 부분을 **CD-Key 입력 기준으로 통일**.

* 라이선스 조회·정품 인증·환불 신청 **3개 탭의 입력 예시 문구를 `예: WORD-XXXX-XXXX-XXXX`로 통일**
* 환불 신청 입력 기준을 주문번호에서 **CD-Key 입력**으로 통일

    | 개선 전 (Before) | 개선 후 (After) |
    | --- | --- |
    | ![환불 신청 변경 전](./images/2026-12-15_refund_input_before.png) | ![환불 신청 변경 후](./images/2026-12-15_refund_input_after.png) |
    | *▲ 기존 주문번호 입력 방식과 임시 예시 문구* | *▲ CD-Key 입력 기준과 실제 발급 형식으로 통일* |

---

### 7. `cmd/server/license.go` 작성 및 라이선스 상태 조회 API(`GET /api/keys/status`) 구현
**비로그인 상태**에서도 CD-Key의 **제품군 · 제품 단계 · 현재 상태 · 마스킹된 소유자 이름**을 확인할 수 있는 상태 조회 기능 구현.

```mermaid
flowchart LR
    A["web/app.js<br/>라이선스 조회 탭"] -->|GET /api/keys/status?key=...| B["license.go<br/>라이선스 조회 API"]
    B -->|SELECT JOIN| C[("MariaDB<br/>license_keys · products · users")]
    C -->|제품 · 상태 · 소유자| B
    B -->|소유자 마스킹 후 JSON| A
```

* **비로그인 허용 조회:** 입력 키의 공백 제거·대문자 정규화 및 길이 검사 후 제품 정보, 상태(`UNUSED`/`ACTIVATED`/`REVOKED`), 소유자 이름 조회
* **개인정보 보호:** 소유자 이름은 한글 글자 단위로 분리해 **첫 글자(성)만 남기고 나머지는 `*`로 마스킹** (예: `최**`)
* **중앙 결과 팝업 · 잔류 방지:** 조회 결과를 중앙 팝업창으로 표시하고, 확인 버튼이나 `Esc` 키로 닫을 때 입력창의 CD-Key 자동 삭제

**동작 검증 (`go run -race ./cmd/server`)**

1. **브라우저 라이선스 상태 조회 팝업 확인:** CD-Key 입력 후 중앙 팝업에 제품군(`퍼스널워드 (WORD)`), 제품 단계(`프로 (PRO)`), 상태(`미사용 (UNUSED)`), 소유자 마스킹(`최**`) 표시 및 닫기 시 입력창 자동 초기화 확인

    ![라이선스 상태 조회 결과 팝업](./images/2026-12-15_license_lookup_modal.png)<br>
    *▲ 비로그인 포함 조회 가능한 중앙 결과 팝업과 소유자 이름 마스킹 표시*

2. **브라우저 없는 키 · 빈 키 조회 차단 확인:** 존재하지 않는 CD-Key 조회 시 오류 안내 팝업 표시 및 빈 값 입력 시 조회 차단 확인

    | 존재하지 않는 키 조회 시 오류 안내 | 빈 키 입력 시 조회 차단 |
    | --- | --- |
    | ![없는 키 조회 오류 팝업](./images/2026-12-15_license_lookup_not_found.png) | ![빈 키 입력 조회 차단](./images/2026-12-15_license_lookup_empty.png) |

## 날짜: 2026-12-16

### 1. 프로그램별 정품 인증 API(`POST /api/keys/activate`) 구현
**구매한 회원 본인**이 선택한 프로그램과 CD-Key가 일치할 때만 **정품 인증을 확정**하고, **설치 파일 다운로드 버튼을 활성화**하는 인증 기능 구현.

```mermaid
flowchart LR
    A["web/app.js<br/>정품 인증 탭"] -->|"POST /api/keys/activate<br/>(쿠키 · 프로그램 · 키)"| B["license.go<br/>정품 인증 API"]
    B --> C["1. 키 행 잠금<br/>(license_keys FOR UPDATE)"]
    C --> D["2. 소유자 · 프로그램 · 상태 검증"]
    D --> E["3. ACTIVATED · activated_at 확정<br/>(다운로드 활성화 · 보관함 동기화)"]
```

* **구매자 본인 전용 · 동시성 보호:** 세션 쿠키 확인 후 트랜잭션 안에서 **`license_keys` 행만 `FOR UPDATE`로 잠가** 같은 키의 동시 인증 경합 차단
* **단계별 엄격 검증:** 키 존재 → **소유자 일치** → 제품군(`WORD`/`CELL`/`POINT`) 일치 → 미사용(`UNUSED`) 상태 순으로 검증해 타인 키 정보 노출까지 방지
* **상태 확정 및 웹 연동:** `ACTIVATED`와 `activated_at = NOW()`를 기록하고, 인증 성공 시 하단 다운로드 버튼 활성화와 마이페이지 보관함 즉시 동기화

**동작 검증 (`go run -race ./cmd/server`)**

1. **브라우저 정상 인증 및 마이페이지 보관함 반영 확인:** 로그인 후 미사용(`UNUSED`) 키를 인증하면 설치 파일 다운로드 버튼이 활성화되고, 마이페이지 보관함의 키 상태가 **`ACTIVATED`**로 갱신됨을 확인

    | 정품 인증 완료 및 다운로드 버튼 활성화 | 마이페이지 보관함 반영 |
    | --- | --- |
    | ![정품 인증 완료 화면](./images/2026-12-16_activate_success.png) | ![마이페이지 ACTIVATED 반영](./images/2026-12-16_activate_mypage.png) |

2. **브라우저 예외 요청 차단 확인:** 다른 회원이 구매한 CD-Key 입력, 선택한 프로그램과 다른 CD-Key 입력, 이미 인증이 끝난 CD-Key 재입력 시 각각 안내 팝업으로 차단됨을 확인

    | 타인 소유 키 차단 | 프로그램 불일치 차단 | 이미 인증된 키 재시도 차단 |
    | --- | --- | --- |
    | ![타인 소유 키 차단 팝업](./images/2026-12-16_activate_other_owner.png) | ![프로그램 불일치 차단 팝업](./images/2026-12-16_activate_mismatch.png) | ![이미 인증된 키 차단 팝업](./images/2026-12-16_activate_already.png) |

3. **동일 키 5건 동시 인증 경합 및 DB 반영 확인:** 같은 미사용 키로 5개 요청을 동시에 전송해도 `-race` 경고 없이 **1건만 성공**하고 나머지 **4건은 차단**되며, MariaDB `license_keys`에 `ACTIVATED`와 `activated_at` 시각이 정확히 기록됨을 확인

    | 동일 키 5건 동시 인증 경합 (성공 1건 · 차단 4건) | 재요청 차단 및 DB 반영 확인 |
    | --- | --- |
    | ![동시 인증 5건 경합](./images/2026-12-16_activate_race.png) | ![재요청 차단 및 DB 반영](./images/2026-12-16_activate_db.png) |

---

### 2. 정품 인증 비로그인 UI 및 CD-Key 입력창 잔류 값 초기화 개선
* **비로그인 안내 박스 추가:** 비로그인 상태에서 입력 폼과 다운로드 박스가 노출되어 키를 입력한 뒤에야 로그인 필요 안내를 받던 흐름을 개선해, 환불 신청 탭과 동일하게 **안내 문구와 로그인 이동 버튼만 표시**

    | 개선 전 (Before) | 개선 후 (After) |
    | --- | --- |
    | ![비로그인 정품 인증 개선 전](./images/2026-12-16_activate_guest_before.png) | ![비로그인 정품 인증 개선 후](./images/2026-12-16_activate_guest_after.png) |
    | *▲ 비로그인 상태에서도 입력 폼과 다운로드 박스가 그대로 노출* | *▲ 비로그인 시 안내 문구와 로그인 이동 버튼만 표시* |

* **CD-Key 입력창 잔류 값 초기화:**
  * 조회·인증·환불 3개 탭 입력창에 **`autocomplete="off"`**를 적용하고 빈 값 안내를 중앙 팝업으로 통일
  * 탭을 떠나는 시점, 정품 인증 성공 직후, 로그아웃 시 입력창과 다운로드 박스를 자동 초기화해 잔류 키 노출 방지 (마이페이지 자동 채우기 기능은 그대로 유지)

---

### 3. 마이페이지 보관함 키 상태별 다운로드 버튼 개선
정품 인증 후 탭 이동이나 새로고침 시 다운로드 경로가 사라지던 한계를 보완해, **마이페이지 보관함에서 키 상태에 맞춰 언제든 다시 다운로드**할 수 있도록 개선.

* **상태별 버튼 분기:** 마이페이지 보관함 우측 버튼을 DB 키 상태에 맞춰 **`UNUSED` → 정품 인증**, **`ACTIVATED` → 다운로드**, **`REVOKED` → 환불 완료**로 자동 전환하도록 `web/app.js` 수정 (환불 완료 버튼은 클릭 비활성화)
* **상시 다운로드 안내 보강:** 정품 인증 완료 팝업과 다운로드 박스 문구에 **마이페이지 보관함 상시 다운로드 경로** 안내 추가

---

### 4. 주문 환불 API(`POST /api/orders/refund`) 구현
로그인한 회원이 **본인이 구매한 미사용 CD-Key**로 주문을 취소하면 **결제 포인트와 상품 재고를 복구하고 키를 회수**하는 주문 환불 기능 구현.

```mermaid
flowchart LR
    A["web/app.js<br/>환불 신청 탭"] -->|"POST /api/orders/refund<br/>(쿠키 · CD-Key)"| B["order.go<br/>주문 환불 API"]
    B --> C["1. 지갑 · 키 · 주문 행 잠금<br/>(wallets → license_keys → orders)"]
    C --> D["2. 소유자 · UNUSED · PAID 검증"]
    D --> E["3. 4개 테이블 일괄 복구 확정<br/>(재고 · 포인트 · REFUNDED · REVOKED)"]
```

* **단일 트랜잭션 · 잠금 순서 고정:** 기존 구매 API와 잠금 방향이 엇갈려 교착 상태(Deadlock)가 발생하지 않도록 **지갑(`wallets`) → 키(`license_keys`) → 주문(`orders`) → 상품(`products`)** 순서로 행 잠금(`FOR UPDATE`)을 고정해 처리
* **엄격한 소유자 · 상태 검증:** 타인의 키 정보 노출을 막기 위해 **소유자 일치 여부를 키 상태보다 먼저 검사**하고, 미사용(`UNUSED`) 및 결제 완료(`PAID`) 상태인 주문만 환불 허용
* **결제 당시 금액 기준 일괄 복구:** 추후 상품 가격이 바뀌어도 **주문에 기록된 결제 당시 금액** 그대로 포인트를 복구하고, `products` 재고 1개 복구, `orders` 상태 `REFUNDED` · 환불 시각 기록, `license_keys` 상태 `REVOKED` · 회수 시각 기록을 한 번에 확정
* **화면 동기화 보강:** 환불 신청 탭에서 빈 값 입력 시 중앙 안내 팝업을 띄우도록 통일하고, 환불 완료 시 보유 포인트 · 스토어 재고 · 마이페이지 보관함의 **환불 회수(`REVOKED`) 표시와 비활성화 버튼**을 즉시 동기화

**동작 검증 (`go run -race ./cmd/server`)**

1. **브라우저 환불 처리 및 상태 연동 확인:** 미사용 키 환불 시 보유 포인트가 즉시 복구되고, 마이페이지 보관함이 **`REVOKED` 배지와 비활성화된 환불 완료 버튼**으로 전환되며, 라이선스 상태 조회 팝업에서도 **환불 회수(`REVOKED`)** 상태로 일치함을 확인

    | 환불 후 마이페이지 보관함 반영 | 환불 키 라이선스 상태 조회 |
    | :---: | :---: |
    | ![환불 후 마이페이지 보관함](./images/2026-12-16_refund_mypage.png) | ![환불 키 라이선스 상태 조회](./images/2026-12-16_refund_lookup.png) |

2. **브라우저 예외 요청 차단 확인:** 타인 소유 키, 이미 정품 인증이 끝난 키, 이미 환불된 키로 환불을 시도하거나 환불 회수된 키로 정품 인증을 시도할 때 모두 안내 팝업으로 차단됨을 확인

    | 타인 소유 키 환불 차단 | 인증 완료 키 환불 차단 |
    | :---: | :---: |
    | ![타인 소유 키 환불 차단](./images/2026-12-16_refund_not_owner.png) | ![인증 완료 키 환불 차단](./images/2026-12-16_refund_activated.png) |

    | 중복 환불 요청 차단 | 환불 회수 키 정품 인증 차단 |
    | :---: | :---: |
    | ![중복 환불 요청 차단](./images/2026-12-16_refund_duplicate.png) | ![환불 회수 키 정품 인증 차단](./images/2026-12-16_refund_activate_blocked.png) |

3. **동시성 경합 및 DB 반영 확인:** 동일 미사용 키에 5건 동시 환불 요청 시 `-race` 경고 없이 **1건만 성공**하고 나머지 **4건은 차단**됨을 확인. 또한 동일 키에 정품 인증과 환불을 동시에 요청해도 **인증 1건만 성공**하고 **환불은 차단**되며, MariaDB `orders`와 `license_keys`에 환불 상태와 처리 시각이 정확히 기록됨을 확인

    | 동일 키 5건 동시 환불 경합 (성공 1건 · 차단 4건) | 정품 인증 · 환불 동시 경합 (인증 성공 · 환불 차단) |
    | :---: | :---: |
    | ![동일 키 5건 동시 환불 경합](./images/2026-12-16_refund_race_5req.png) | ![정품 인증 환불 동시 경합](./images/2026-12-16_refund_activate_race.png) |

    | MariaDB `orders` 테이블 반영 (`REFUNDED`) | MariaDB `license_keys` 테이블 반영 (`REVOKED`) |
    | :---: | :---: |
    | ![orders 테이블 반영](./images/2026-12-16_refund_db_orders.png) | ![license_keys 테이블 반영](./images/2026-12-16_refund_db_keys.png) |

---

### 5. 설치 파일 실제 다운로드 API(`GET /api/keys/download`) 구현

**구매한 회원 본인**이 **정품 인증을 마친 CD-Key**로 요청할 때만 비공개 폴더에 보관된 **상품별 테스트 설치 파일**을 내려받도록 구현.

```mermaid
flowchart LR
    A["web/app.js<br/>정품 인증 · 마이페이지"] -->|"GET /api/keys/download<br/>(쿠키 · CD-Key)"| B["license.go<br/>설치 파일 다운로드 API"]
    B --> C["1. 본인 소유 · ACTIVATED 검증<br/>(MariaDB license_keys)"]
    C --> D["2. 상품 코드별 허용 파일 매핑<br/>(비공개 downloads 폴더)"]
    D --> E["3. 첨부 파일 응답 전송<br/>(캐시 금지 · 파일 저장)"]
```

* **비공개 폴더 격리 · 경로 조작 차단:** 정적 웹 폴더 바깥의 **비공개 폴더**에 9종 테스트 설치 파일을 분리 배치하고, 사용자가 파일명을 직접 넘기지 못하도록 DB의 **상품 코드 기준 허용 목록**으로만 실제 파일을 연결
* **엄격한 본인 소유 · 인증 상태 검증:** 로그인 세션 확인 후 **소유자 일치 여부를 키 상태보다 먼저 검사**해 타인의 키 상태 유출을 막고, **정품 인증 완료(ACTIVATED)** 상태인 키만 다운로드 허용
* **첨부 파일 저장 · 캐시 방지:** 응답 헤더에 **첨부 파일 저장 지시**와 **브라우저 캐시 저장 금지**를 적용해 화면에 텍스트가 바로 열리지 않고 파일로 저장되도록 처리
* **화면 연동 및 안내 정리:** 정품 인증 직후 다운로드 버튼과 마이페이지 보관함 다운로드 버튼이 실제 파일을 내려받도록 연결하고, 브라우저 저장 창이 바로 뜨므로 중복되던 완료 안내 팝업은 제거

**동작 검증 (`go run -race ./cmd/server`)**

1. **브라우저 정상 다운로드 및 설치 파일 내용 확인:** 마이페이지 보관함에서 인증 완료 키의 다운로드 버튼 클릭 시 브라우저 파일 저장 창이 열리고, 내려받은 파일에 해당 상품명과 상품 코드가 정상 기록됨을 확인

   | 브라우저 파일 다운로드 창 표시 | 내려받은 테스트 설치 파일 내용 |
   | :--- | :--- |
    | ![브라우저 파일 다운로드 창 표시](./images/2026-12-16_download_browser_dialog.png) | ![내려받은 테스트 설치 파일 내용](./images/2026-12-16_download_file_content.png) |

2. **비공개 폴더 직접 경로 접근 및 비로그인 · 빈 키 차단 확인:** API를 거치지 않고 비공개 폴더 경로로 직접 접근하거나, 비로그인 상태 · 빈 키로 요청 시 모두 차단됨을 확인

    | 비공개 폴더 직접 경로 접근 차단 | 비로그인 · 빈 키 요청 차단 |
    | :--- | :--- |
    | ![비공개 폴더 직접 경로 접근 차단](./images/2026-12-16_download_direct_path_block.png) | ![비로그인 · 빈 키 요청 차단](./images/2026-12-16_download_auth_empty_block.png) |

3. **로그인 상태 예외 키 차단 확인:** 존재하지 않는 키, 타인 소유 키, **미사용(UNUSED)** 키, **환불 회수(REVOKED)** 키로 요청 시 모두 오류 응답으로 차단됨을 확인

    | 존재하지 않는 키 차단 | 타인 소유 키 차단 |
    | :--- | :--- |
    | ![존재하지 않는 키 차단](./images/2026-12-16_download_not_found_block.png) | ![타인 소유 키 차단](./images/2026-12-16_download_other_owner_block.png) |

    | 미사용(UNUSED) 키 차단 | 환불 회수(REVOKED) 키 차단 |
    | :--- | :--- |
    | ![미사용 키 차단](./images/2026-12-16_download_unused_block.png) | ![환불 회수 키 차단](./images/2026-12-16_download_revoked_block.png) |

4. **본인 인증 완료 키 정상 응답 확인:** 본인 소유의 **인증 완료(ACTIVATED)** 키로 요청 시 첨부 파일 저장 · 캐시 금지 헤더와 함께 해당 상품 설치 파일 본문이 정상 응답됨을 확인

    ![본인 인증 완료 키 정상 다운로드 헤더 · 본문 응답](./images/2026-12-16_download_curl_success.png)<br>
    *▲ 본인 소유의 인증 완료(ACTIVATED) 키 요청 시 첨부 파일 저장 · 캐시 금지 헤더와 파일 본문 정상 응답*

## 날짜: 2026-12-17

### 1. 백엔드 코드 구조 리팩토링 (internal 패키지 분리)

`cmd/server` 한 폴더에 모여 있던 백엔드 코드를 **역할별 3개 내부 패키지**로 분리하고, 실행 진입점은 조립과 서버 실행만 담당하도록 구조 개편.

```mermaid
flowchart LR
    M["cmd/server<br/>조립 · 서버 실행"] --> H["internal/handler<br/>요청 검사 · 쿠키 · 응답"]
    H --> S["internal/store<br/>MariaDB SQL · 트랜잭션"]
    H --> D["internal/model<br/>공용 데이터 · 고정 오류"]
    S --> D
```

* **데이터 모델 분리** (`internal/model`): 인증 · 지갑 · 상품 · 주문 · 라이선스 5개 파일에 외부 의존 없는 **공용 데이터 모양과 고정 오류 문구**만 분리 배치
* **DB 저장소 분리** (`internal/store`): DB 연결 풀과 기능별 **MariaDB SQL · 트랜잭션 처리**만 6개 파일로 분리해 웹 요청 코드와 격리
* **HTTP 요청 처리 분리** (`internal/handler`): 공용 JSON 응답, 로그인 쿠키 확인, 입력 검증, 파일 전송 등 **브라우저 요청 · 응답 처리**만 6개 파일로 분리
* **실행 진입점 정리** (`cmd/server`): 역할을 넘긴 기존 7개 파일을 삭제하고 `main.go` 1개만 남겨 **DB 연결 · 부품 조립 · 주소 연결 · 서버 실행**만 담당하도록 정리
* **의존성 목록 정리** (`go.mod`): `go mod tidy` 실행으로 **직접 사용 패키지**와 드라이버 내부용 **간접 의존 패키지** 구분 정리

---

### 2. 서버 운영 안정화 (타임아웃 · 우아한 종료 · DB Context 전달 · 내부 오류 로그 통일)

비정상 연결 점유, 강제 종료, DB 연결 풀 고갈, 오류 원인 누락을 막기 위한 서버 운영 안정화 작업 진행.

```mermaid
flowchart LR
    A["브라우저 요청<br/>(단계별 타임아웃)"] --> B["요청 처리 계층<br/>(Context 전달 · 공용 오류 처리)"]
    B --> C["저장소 계층<br/>(Context 연동 조회 · 트랜잭션)"]
    C --> D[("MariaDB<br/>(연결 풀 · 5초 연결 점검)")]
    B -. "서버 내부 오류" .-> E["표준 에러 통일 로그<br/>(외부에는 안전 문구만 응답)"]
```

* **웹 서버 단계별 타임아웃 적용:** 요청 헤더 수신 5초, 요청 전체 수신 15초, 처리 및 응답 전송 30초, 유휴 연결 유지 60초 상한을 지정해 멈춘 연결의 자원 점유 차단
* **우아한 종료 적용:** 중단 신호(SIGINT)와 종료 신호(SIGTERM) 수신 시 새 요청 수락을 먼저 멈추고, 처리 중인 요청을 최대 10초 대기 후 정리하며 MariaDB 연결 풀까지 닫고 안전 종료 (시간 초과 시 강제 정리로 전환)
* **DB 쿼리 Context 전달:** 서버 시작 시 MariaDB 연결 점검에 5초 시간 제한을 적용하고, 요청 처리 계층에서 저장소 계층의 모든 조회 · 쓰기 · 트랜잭션까지 브라우저 연결 취소 신호(Context)를 전달해 연결 끊김 시 DB 쿼리와 행 잠금 대기를 즉시 중단
* **서버 내부 오류 로그 통일:** 모든 기능의 서버 내부 오류 처리를 공용 흐름으로 통합해 외부 응답에는 내부 정보를 숨긴 안전한 한글 문구만 내려보내고, 서버 터미널에는 요청 방식 · 요청 경로 · 실제 원인을 통일된 형식으로 출력 (브라우저 연결 끊김은 별도 취소 로그로 분리)

**동작 검증**

1. **구조 개선 후 서버 동작 및 우아한 종료 확인:** 전체 빌드, 문법 점검, 동시성 감시(-race) 서버 실행 및 주요 기능 정상 동작을 확인하고, 실행 중인 터미널에 중단 신호 입력 시 진행 중인 요청 마무리 안내와 함께 안전하게 종료됨을 확인

    ![중단 신호 입력 시 우아한 종료](./images/2026-12-17_stabilize_graceful_shutdown.png)<br>
    *▲ 동시성 감시 서버 실행 후 중단 신호 입력 시 진행 중인 요청 마무리 안내와 함께 안전 종료 확인*

2. **MariaDB 중단 · 복구 시 서버 내부 오류 로그 및 자동 복구 확인:** MariaDB를 일시 중단한 뒤 상품 목록을 요청하면 외부에는 안전한 안내 문구만 응답하고, 서버 터미널에는 요청 방식 · 경로 · 실제 연결 실패 원인이 통일된 형식으로 출력됨을 확인. MariaDB 재시작 후 서버 재기동 없이 즉시 정상 응답으로 복구됨을 확인

    | 외부 응답 (안전한 안내 문구 및 자동 복구) | 서버 터미널 (통일된 내부 오류 로그 출력) |
    | --- | --- |
    | ![MariaDB 중단 및 복구 외부 응답](./images/2026-12-17_stabilize_db_stop_curl.png) | ![MariaDB 중단 시 서버 내부 오류 로그](./images/2026-12-17_stabilize_db_stop_log.png) |

---

### 3. 학습 노트 보강 (docs/study_note.md)

서버 안정화 과정에서 다룬 운영 개념과 동작 원리를 쉬운 상황 예시와 도식으로 학습 노트에 추가 정리.

* **웹 서버 타임아웃 · 우아한 종료 (6~7번):** 무제한 대기의 위험과 단계별 시간 제한 기준, 종료 신호 수신 후 진행 중인 요청을 마무리하고 종료하는 흐름 정리
* **DB 연결 풀 · Context 전달 (8~9번):** 소켓 재사용과 개수 변화 흐름, 브라우저 연결 끊김 감지와 서버 시작 시 DB 무한 대기 방지 원리 정리
* **서버 내부 오류 로그 통일 (10번):** 사용자 요청 오류와 서버 내부 오류의 구분 기준, 표준 출력 기반 로그 수집 방식 정리