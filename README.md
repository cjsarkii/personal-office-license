# Go 기반 가벼운 이커머스 백엔드 프로젝트
> **CD-Key 구매 · 발급 · 상태 조회 · 정품 인증 · 설치 파일 다운로드 · 환불**

가상의 오피스 프로그램(퍼스널워드 · 퍼스널셀 · 퍼스널포인트)을 판매하는 웹사이트의 Go 백엔드 프로젝트.
회원이 가상 포인트를 충전해 상품을 구매하면 전용 CD-Key가 발급되며, 발급된 키의 상태 조회·프로그램별 정품 인증·설치 파일 다운로드 및 미사용 키 환불(포인트·재고 복구 및 키 회수) 흐름을 구현한다.

## 기술 스택
- **Backend:** Go (`net/http`, `database/sql`, `crypto/rand`, `bcrypt`)
- **Frontend:** Vanilla HTML / CSS / JavaScript
- **Infra & DB:** Rocky Linux 10.2 (VMware), MariaDB, Nginx

## 프로젝트 진행 간 작성한 기록

### 전체 기록

| 구분 | 내용 |
| :--- | :--- |
| [프로젝트 진행 일지](./docs/devlog.md) | 날짜별 구현 기능, 테이블 설계, 동작 검증 내역 기록 |
| [발생한 문제와 해결 과정 기록](./docs/troubleshooting.md) | 개발 중 겪은 오류 해결, 구조 개선, 방식 비교와 결정 이유 기록 |
| [학습 노트](./docs/study_notes.md) | 처음 접한 DB·Go 키워드와 동작 원리를 쉬운 상황과 예시로 정리 |

### 중간 기록

| 구분 | 내용 |
| :--- | :--- |
| [1차 중간 점검 (인증 · HTTP 통신 흐름 정리)](./docs/checkpoint_01_auth_http.md) | 회원 인증(세션 쿠키)과 브라우저 ↔ Go 소켓 통신 전체 흐름 복기 |
| [2차 중간 점검 (거래 · 라이선스 핵심 기능과 동시성 제어)](./docs/checkpoint_02_order_concurrency.md) | 충전 · 구매 · 조회 · 인증 · 환불 흐름과 다중 접속 · 재고 경합 · 교착 상태 방어 원리 복기 |
## API 목록
**공통 에러 응답:** 상황별 HTTP 상태 코드(`400`, `401`, `403`, `404`, `405`, `409` 등)와 `{"error": "사유"}` 반환
### GET
| 경로 | 역할 |
| --- | --- |
| `/api/wallet` | 세션 쿠키 확인 후 로그인한 회원의 포인트 잔액 조회 |
| `/api/auth/check-username` | 아이디 형식 검사 및 중복 확인 |
| `/api/auth/me` | 세션 쿠키 유효성 검사 및 현재 로그인 회원 정보 반환 |
| `/api/products` | 9종 상품 목록·가격·실시간 잔여 재고 조회 (비로그인 허용) |
| `/api/orders` | 세션 쿠키 확인 후 로그인한 회원의 주문 · CD-Key 목록 최신순 조회 |
| `/api/keys/status` | CD-Key의 제품군 · 단계 · 상태 · 마스킹된 소유자 조회 (비로그인 허용) |
| `/api/keys/download` | 세션 쿠키 확인 후 구매자 본인 소유 · 정품 인증 완료(`ACTIVATED`)된 CD-Key의 설치 파일 다운로드 |

### POST
| 경로 | 역할 |
| --- | --- |
| `/api/wallet/charge` | 세션 쿠키 확인 후 로그인한 회원의 포인트 충전 |
| `/api/auth/signup` | 회원가입 (비밀번호 암호화, 회원 저장 및 0원 지갑 동시 생성) |
| `/api/auth/login` | 로그인 검증, DB 세션 생성 및 `HttpOnly` 세션 쿠키 발급 |
| `/api/auth/logout` | DB 세션 삭제 및 브라우저 세션 쿠키 즉시 만료 |
| `/api/orders` | 세션 쿠키·`Idempotency-Key` 확인 후 상품 구매, 포인트·재고 차감 및 CD-Key 발급 |
| `/api/keys/activate` | 세션 쿠키 확인 후 구매자 본인 소유의 CD-Key 프로그램 일치 검증 및 정품 인증 처리 |
| `/api/orders/refund` | 세션 쿠키 확인 후 구매자 본인 소유의 미사용 CD-Key 환불, 포인트·재고 복구 및 키 회수 처리 |

## 커밋 메시지 접두사
- `feat:` 새로운 기능 추가
- `fix:` 버그 수정
- `refactor:` 기능 변화 없는 코드 구조 개선
- `infra:` 서버, 방화벽, Nginx, 배포 설정
- `docs:` README, 진행 기록, 문제 해결 문서
- `chore:` `.gitignore`, 패키지 설정 등 기타
- `comment:` 코드 주석 추가 및 수정
- `db:` DB 스키마 생성, 테이블 구조 변경(테이블/컬럼 추가) 등