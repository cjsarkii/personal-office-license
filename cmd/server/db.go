package main

import (
	"database/sql"
	"fmt"
	"os"
	"time"

	// MariaDB(MySQL) 드라이버를 database/sql에 자동 등록하기 위해 빈 이름(_)으로 불러온다.
	_ "github.com/go-sql-driver/mysql"
)

func openDB() (*sql.DB, error) {
	// 환경 변수(DB_DSN)가 있으면 그 값을 쓰고, 없으면 로컬 개발용 기본 주소를 사용한다.
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "license_app:rocky@tcp(127.0.0.1:3306)/office_license?charset=utf8mb4&parseTime=true&loc=Local"
	}

	// 1. 접속 정보를 바탕으로 DB 연결 관리 객체 생성 (이 시점에는 아직 실제 접속 전)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("DB 설정 오류: %w", err)
	}

	// 2. 연결 풀 기본 설정 (동시에 열어둘 최대 연결 수와 유휴 연결 수 제한)
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	// 3. 실제로 MariaDB에 신호를 보내 접속이 되는지 확인
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("MariaDB 연결 실패: %w", err)
	}

	return db, nil
}
