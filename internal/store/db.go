package store

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	// MariaDB 드라이버를 database/sql에 자동 등록하기 위해 빈 이름(_)으로 불러온다.
	_ "github.com/go-sql-driver/mysql"
)

// OpenDB는 MariaDB 연결 풀을 초기화하고 실제 연결 가능 여부를 점검한다.
// cmd/server/main.go에서 호출할 수 있도록 대문자로 선언
func OpenDB() (*sql.DB, error) {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "license_app:rocky@tcp(127.0.0.1:3306)/office_license?charset=utf8mb4&parseTime=true&loc=Local"
	}

	maxOpen, err := parsePoolIntEnv("DB_MAX_OPEN_CONNS", 10, 1)
	if err != nil {
		return nil, err
	}
	maxIdle, err := parsePoolIntEnv("DB_MAX_IDLE_CONNS", 5, 0)
	if err != nil {
		return nil, err
	}
	if maxIdle > maxOpen {
		return nil, fmt.Errorf("DB_MAX_IDLE_CONNS(%d)는 DB_MAX_OPEN_CONNS(%d)보다 클 수 없습니다", maxIdle, maxOpen)
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("DB 설정 오류: %w", err)
	}

	db.SetMaxOpenConns(maxOpen)
	db.SetMaxIdleConns(maxIdle)
	db.SetConnMaxLifetime(5 * time.Minute)

	// 서버 시작 시 DB 응답이 무한 대기하지 않도록 5초 제한
	pingCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(pingCtx); err != nil {
		db.Close()
		return nil, fmt.Errorf("MariaDB 연결 실패: %w", err)
	}

	log.Printf("MariaDB 연결 풀 설정: maxOpen=%d, maxIdle=%d", maxOpen, maxIdle)
	return db, nil
}

// parsePoolIntEnv는 연결 풀 관련 환경변수를 정수로 파싱하고 최소값 기준을 검증한다.
func parsePoolIntEnv(key string, defaultVal int, minVal int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return defaultVal, nil
	}

	val, err := strconv.Atoi(raw)
	if err != nil || val < minVal {
		return 0, fmt.Errorf("%s 값이 올바르지 않습니다 (%d 이상 정수만 허용, 입력값: %q)", key, minVal, raw)
	}

	return val, nil
}
