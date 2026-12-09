# 커밋 메세지 접두사
- feat: 새로운 기능 추가
- fix: 버그 수정
- refactor: 기능 변화 없는 코드 구조 개선
- infra: 서버, 방화벽, Nginx, 배포 설정
- docs: README, 진행 기록, 트러블 슈팅 문서
- chore: .gitignore, 패키지 설정 등 기타

# Personal Office — 디지털 라이선스 스토어 & CD-Key 인증 서버

퍼스널 오피스 제품군(퍼스널워드 · 퍼스널셀 · 퍼스널포인트)의 가상 포인트 구매, CD-Key 발급, 프로그램별 정품 기기 인증 및 환불 회수를 구현하는 Go 백엔드 프로젝트입니다.

## 기술 스택
- **Backend:** Go (`net/http`, `sync`, `crypto/rand`)
- **Frontend:** Vanilla HTML / CSS / JavaScript
- **Infra & DB:** Rocky Linux 10.2 (VMware), MariaDB, Nginx

## 구현 로드맵
- [x] Rocky Linux 10.2 가상 서버 및 SSH 키 기반 일반 계정 환경 구축
- [x] 퍼스널 오피스 스토어 UI (`web/index.html`) 초안 완성
- [ ] 1단계: Go 인메모리 백엔드 (충전 · 구매 · 조회 · 정품 인증 · 환불 API)
- [ ] 2단계: MariaDB 영속화 및 트랜잭션 · 동시성 제어
- [ ] 3단계: Nginx 리버스 프록시 및 외부 HTTPS 접속 구성
