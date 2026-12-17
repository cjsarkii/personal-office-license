package store

import (
	"context"
	"database/sql"
	"fmt"
	"os"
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

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("DB 설정 오류: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	// 서버 시작 시 DB 응답이 무한 대기하지 않도록 5초 제한
	pingCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(pingCtx); err != nil {
		db.Close()
		return nil, fmt.Errorf("MariaDB 연결 실패: %w", err)
	}

	return db, nil
}
