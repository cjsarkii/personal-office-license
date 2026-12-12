# Go기반 CD-Key 조회, 구매, 발급, 인증 프로젝트

퍼스널 오피스 제품군(퍼스널워드 · 퍼스널셀 · 퍼스널포인트)의 가상 포인트 구매, CD-Key 발급, 프로그램별 정품 인증 및 환불 회수를 구현하는 Go 백엔드 프로젝트.

## 기술 스택
- **Backend:** Go (`net/http`, `sync`, `crypto/rand`)
- **Frontend:** Vanilla HTML / CSS / JavaScript
- **Infra & DB:** Rocky Linux 10.2 (VMware), MariaDB, Nginx

## 기록

* [프로젝트 진행 일지](docs/devlog.md)
* [발생한 문제와 해결 과정 기록](docs/troubleshooting.md)

## API 목록

| 메서드 | 경로 | 역할 | 요청 예시 | 응답 예시 |
| :--- | :--- | :--- | :--- | :--- |
| `GET` | `/api/wallet` | 현재 가상 포인트 잔액 조회 | 없음 | `{"balance": 0}` |
| `POST` | `/api/wallet/charge` | 가상 포인트 충전 | `{"amount": 50000}` | `{"balance": 50000}` |
| `GET` | `/api/auth/check-username` | 아이디 형식 검사 및 중복 확인 | 쿼리: `?username=rocky` | `{"available": true}` |
| `POST` | `/api/auth/signup` | 회원가입 (`users` 테이블 저장, 비밀번호 암호화) | `{"username": "rocky", "password": "...", "name": "홍길동", "birth_date": "1994-07-15", "phone": "010-1234-5678"}` | `{"id": 1, "username": "rocky", "name": "홍길동"}` |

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