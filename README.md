# Go기반 CD-Key 조회, 구매, 발급, 인증 프로젝트

퍼스널 오피스 제품군(퍼스널워드 · 퍼스널셀 · 퍼스널포인트)의 가상 포인트 구매, CD-Key 발급, 프로그램별 정품 인증 및 환불 회수를 구현하는 Go 백엔드 프로젝트.

## 기술 스택
- **Backend:** Go (`net/http`, `sync`, `crypto/rand`)
- **Frontend:** Vanilla HTML / CSS / JavaScript
- **Infra & DB:** Rocky Linux 10.2 (VMware), MariaDB, Nginx

## 프로젝트 진행 간 작성한 기록
### 전체 기록
* [프로젝트 진행 일지](docs/devlog.md)
* [발생한 문제와 해결 과정 기록](docs/troubleshooting.md)

### 중간 기록
* [1차 중간 점검 (인증 · HTTP 통신 원리)](docs/checkpoint_01_auth_http.md)

## API 목록

### GET
| 경로 | 역할 |
| --- | --- |
| `/api/wallet` | 현재 가상 포인트 잔액 조회 |
| `/api/auth/check-username` | 아이디 형식 검사 및 중복 확인 |
| `/api/auth/me` | 세션 쿠키 유효성 검사 및 현재 로그인 회원 정보 반환 |

### POST
| 경로 | 역할 |
| --- | --- |
| `/api/wallet/charge` | 가상 포인트 충전 |
| `/api/auth/signup` | 회원가입 (`users` 테이블 저장, 비밀번호 암호화) |
| `/api/auth/login` | 로그인 검증, DB 세션 생성 및 `HttpOnly` 세션 쿠키 발급 |
| `/api/auth/logout` | DB 세션 삭제 및 브라우저 세션 쿠키 즉시 만료 |

- **공통 에러 응답:** 상황별 HTTP 상태 코드(`400`, `401`, `404`, `405`, `409` 등)와 `{"error": "사유"}` 반환

* **공통 에러 응답:** 상황별 HTTP 상태 코드(`400`, `404`, `405`,`409` 등)와 `{"error": "사유"}` 반환

## 커밋 메시지 접두사
- `feat:` 새로운 기능 추가
- `fix:` 버그 수정
- `refactor:` 기능 변화 없는 코드 구조 개선
- `infra:` 서버, 방화벽, Nginx, 배포 설정
- `docs:` README, 진행 기록, 문제 해결 문서
- `chore:` `.gitignore`, 패키지 설정 등 기타
- `comment:` 코드 주석 추가 및 수정
- `db:` DB스키마 생성, 테이블 구조 변경(테이블/컬럼 추가) 등