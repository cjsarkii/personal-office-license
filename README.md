# Go 기반 가벼운 이커머스 백엔드 프로젝트

**CD-Key 구매 · 발급 · 상태 조회 · 정품 인증 · 설치 파일 다운로드 · 환불**

| 구분 | 내용 |
| :--- | :--- |
| **개발 기간** | 2026-12-09 ~ 2026-12-23 (약 2주) |
| **개발 인원** | 개인 프로젝트 (1인) |
| **주요 역할** | 백엔드 API · DB 스키마 설계 · 운영 배포 (HTTPS · Nginx · systemd) · 부하 테스트 |

## 기술 스택

- **Backend:** Go 1.27 (`net/http`, `database/sql`, `crypto/rand`, `bcrypt`)
- **Frontend:** Vanilla HTML / CSS / JavaScript
- **Database:** MariaDB 10.11 (InnoDB 트랜잭션 · 행 잠금)
- **Infra & Deploy:** Rocky Linux 10.2 (VMware), Nginx (리버스 프록시 · HTTPS · 요청 속도 제한), Certbot (Let's Encrypt), `systemd`, SELinux, `firewalld`
- **Load Test:** k6, Python 3

## 운영 아키텍처

```mermaid
flowchart LR
    U["외부 브라우저<br/>(HTTPS 443)"] --> FW["방화벽 · 포트포워딩<br/>(80 · 443)"]
    FW --> NGX["Nginx<br/>(HTTPS · 속도 제한)"]
    NGX -->|"내부 중계<br/>(127.0.0.1:8080)"| GO["Go 백엔드<br/>(systemd · SELinux)"]
    GO -->|"연결 풀 25 / 25"| DB[("MariaDB<br/>(트랜잭션 · 행 잠금)")]
```

## 주요 구현 내용

- **인증 · 세션 관리:** `bcrypt` 비밀번호 암호화, `HttpOnly` · `Secure` (환경변수 분기) 세션 쿠키, 계정당 최대 3개 세션 제한 · 조건부 연장 (낙관적 잠금) · 1시간 주기 백그라운드 만료 세션 청소
- **거래 · 동시성 제어:** `Idempotency-Key` 중복 결제 방지, 동일 상품 중복 구매 차단 및 스토어 보유 상태 표시, 1,000원 단위 자유 포인트 충전 (화면 2단계 확인 + 백엔드 상단 검증), `FOR UPDATE` 행 잠금과 잠금 순서 고정 (`wallets -> products`)으로 초과 판매 · 교착 상태 방지
- **운영 배포 · 보안:** `cmd/server` · `internal/{model,store,handler}` 계층 분리, HTTP 단계별 타임아웃 및 `SIGINT`/`SIGTERM` 우아한 종료, `systemd` 상시 실행, SELinux (`Enforcing`) 유지, Nginx 2단계 요청 속도 제한 및 무료 공인 인증서 기반 HTTPS 적용
- **부하 테스트 · 튜닝:** k6로 Nginx 요청 속도 제한, 읽기 임계점, MariaDB 연결 풀 4종 비교 (최적값 `25 / 25` 확정 · 운영 반영), 단일·200계정 분산 충전 및 200명 한정 재고 동시 구매 경합 정합성 검증 완료

## 프로젝트 구조

```text
personal-office-license/
├── cmd/server/          # 서버 진입점, 환경변수 검증, 라우팅, 우아한 종료
├── internal/
│   ├── model/           # 요청 · 응답 구조체 및 공용 에러 정의
│   ├── store/           # MariaDB 연결 풀, 트랜잭션, 행 잠금 쿼리
│   └── handler/         # HTTP 인증, 입력 검증, 상태 코드 매핑, 파일 전송
├── db/                  # 테이블별 스키마 SQL (users ~ license_keys)
├── web/                 # 정적 웹 화면 (HTML · CSS · JS)
├── downloads/           # 정품 인증 완료 키 전용 비공개 테스트 설치 파일
├── deploy/              # 운영 설정 원본 (systemd · Nginx · env.example)
├── scripts/loadtest/    # k6 부하 테스트 스크립트 및 테스트 계정 준비 도구
└── docs/                # 진행 일지, 트러블슈팅, 학습 노트, 부하 테스트 기록
```

## 프로젝트 진행 간 작성한 기록

### 전체 기록

| 구분 | 내용 |
| :--- | :--- |
| [프로젝트 진행 일지](./docs/devlog.md) | 날짜별 구현 기능, 테이블 설계, 운영 배포, 동작 검증 내역 기록 |
| [발생한 문제와 해결 과정 기록](./docs/troubleshooting.md) | 개발 · 배포 중 겪은 오류 해결, 구조 개선, 방식 비교와 결정 이유 기록 |
| [학습 노트](./docs/study_note.md) | 처음 접한 Go · DB · 리눅스 · 네트워크 · 부하 테스트 개념을 쉬운 상황과 예시로 정리 |
| [부하 테스트 점검 기록](./docs/load_test.md) | Nginx 속도 제한, 읽기 임계점, DB 연결 풀 비교 튜닝, 쓰기 행 잠금 경합 실측 결과 정리 |

### 중간 기록

| 구분 | 내용 |
| :--- | :--- |
| [1차 중간 점검 (인증 · HTTP 통신 흐름 정리)](./docs/checkpoint_auth_http.md) | 회원 인증 (세션 쿠키)과 브라우저 ↔ Go 소켓 통신 전체 흐름 복기 |
| [2차 중간 점검 (거래 · 라이선스 핵심 기능과 동시성 제어)](./docs/checkpoint_order_concurrency.md) | 충전 · 구매 · 조회 · 인증 · 환불 흐름과 다중 접속 · 재고 경합 · 교착 상태 방어 원리 복기 |

## API 목록

**공통 에러 응답:** 상황별 HTTP 상태 코드 (400, 401, 403, 404, 405, 409, 429 등)와 `{"error": "사유"}` 반환

### GET

| 경로 | 역할 |
| :--- | :--- |
| `/api/wallet` | 세션 쿠키 확인 후 로그인한 회원의 포인트 잔액 조회 |
| `/api/auth/check-username` | 아이디 형식 검사 및 중복 확인 |
| `/api/auth/me` | 세션 쿠키 유효성 검사 및 현재 로그인 회원 정보 반환 |
| `/api/products` | 9종 상품 목록 · 가격 · 실시간 잔여 재고 조회 (비로그인 허용) |
| `/api/orders` | 세션 쿠키 확인 후 로그인한 회원의 주문 · CD-Key 목록 최신순 조회 |
| `/api/keys/status` | CD-Key의 제품군 · 단계 · 상태 · 마스킹된 소유자 조회 (비로그인 허용) |
| `/api/keys/download` | 세션 쿠키 확인 후 구매자 본인 소유 · 정품 인증 완료 (`ACTIVATED`) CD-Key의 설치 파일 다운로드 |

### POST

| 경로 | 역할 |
| :--- | :--- |
| `/api/wallet/charge` | 세션 쿠키 확인 후 로그인한 회원의 1,000원 단위 포인트 충전 (1회 1,000원 ~ 1,000,000원) |
| `/api/auth/signup` | 회원가입 (비밀번호 암호화, 회원 저장 및 0원 지갑 동시 생성) |
| `/api/auth/login` | 로그인 검증, DB 세션 생성 (최대 3개 유지) 및 `HttpOnly` · `Secure` 세션 쿠키 발급 |
| `/api/auth/logout` | DB 세션 삭제 및 브라우저 세션 쿠키 즉시 만료 |
| `/api/orders` | 세션 쿠키 · `Idempotency-Key` · 중복 보유 확인 후 상품 구매, 포인트 · 재고 차감 및 CD-Key 발급 |
| `/api/keys/activate` | 세션 쿠키 확인 후 구매자 본인 소유 CD-Key의 프로그램 일치 검증 및 정품 인증 처리 |
| `/api/orders/refund` | 세션 쿠키 확인 후 구매자 본인 소유 미사용 CD-Key 환불, 포인트 · 재고 복구 및 키 회수 처리 |

## 커밋 메시지 접두사

- `feat:` 새로운 기능 추가
- `fix:` 버그 수정
- `refactor:` 기능 변화 없는 코드 구조 개선
- `infra:` 서버, 방화벽, Nginx, 배포 설정
- `docs:` README, 진행 기록, 문제 해결 문서
- `chore:` `.gitignore`, 패키지 설정 등 기타
- `comment:` 코드 주석 추가 및 수정
- `db:` DB 스키마 생성, 테이블 구조 변경 (테이블/컬럼 추가) 등