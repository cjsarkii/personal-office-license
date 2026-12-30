# 1단계: Go 실행 파일 빌드 전용 공간
FROM golang:1.27.5 AS builder

WORKDIR /app

# 패키지 목록만 먼저 복사하고 다운로드 (코드만 바뀔 때 빌드 캐시 재활용)
COPY go.mod go.sum ./
RUN go mod download

# Go 백엔드 소스 코드만 복사 후 정적 실행 파일 빌드
COPY cmd/ ./cmd/
COPY internal/ ./internal/
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/server

# 2단계: 실제 실행용 리눅스
FROM alpine:latest

# 한국 시간대 적용 정보 설치
RUN apk add --no-cache tzdata
ENV TZ=Asia/Seoul

WORKDIR /app

# 1단계에서 만든 실행 파일과 실행 시 필요한 정적 폴더 복사
COPY --from=builder /app/server ./server
COPY web/ ./web/
COPY downloads/ ./downloads/

EXPOSE 8080

CMD [ "./server" ]