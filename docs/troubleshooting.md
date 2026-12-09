# 발생한 문제와 해결 과정 기록

프로젝트를 진행하면서 만나게 된 문제와 원인, 해결방법 기록

---

## 날짜: 2026-12-09

### 1. `go run .` 실행 오류와 브라우저 404 화면

- **문제**
  1. 프로젝트 최상단 폴더(`personal-office-license`)에서 `go run .`을 입력하자 Go 파일이 없다(`no Go files`)는 오류가 났다.

     ![no Go files 오류](./images/2026-12-09_no-Go-files.png)

  2. 그래서 `cmd/server` 폴더 안으로 들어가 `go run .`을 실행했더니 서버는 켜졌지만, 브라우저(`localhost:8080`)에서 `404 page not found`만 떴다.

     ![404 에러 화면](./images/2026-12-09_404-error.png)

- **원인**
  1. `go run .`은 현재 폴더 바로 안에 있는 `.go` 파일만 실행한다. 하위 폴더(`cmd/server`) 안쪽까지는 찾아보지 않는다.
  2. `main.go`에 적은 `http.Dir("web")`는 `main.go` 파일 위치가 아니라 **명령어를 실행한 위치**를 기준으로 `web` 폴더를 찾는다. `cmd/server` 안에서 실행하다 보니 `cmd/server/web`을 찾게 되었고, 거기엔 파일이 없어서 404가 떴다.

- **해결:**
  항상 프로젝트 최상단 폴더에서 실행할 경로를 적어서 실행한다.
  ```bash
  cd ~/personal-office-license
  go run ./cmd/server
  ```

- **기억할 점:**
  `cmd/server` 구조를 쓸 때는 최상단 폴더에서 `go run ./cmd/server`로 실행해야 `web` 같은 다른 폴더 경로가 안 꼬인다.