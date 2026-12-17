package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/cjsarkii/personal-office-license/internal/model"
	"github.com/go-sql-driver/mysql"
)

// AuthStore는 회원과 세션 테이블(users, sessions)의 DB 작업을 담당한다.
type AuthStore struct {
	db *sql.DB
}

func NewAuthStore(db *sql.DB) *AuthStore {
	return &AuthStore{db: db}
}

func (s *AuthStore) ExistsUsername(ctx context.Context, username string) (bool, error) {
	var count int
	err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM users WHERE username = ?", username).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// CreateUser는 회원 저장과 0원 지갑 생성을 하나의 트랜잭션으로 처리한다.
func (s *AuthStore) CreateUser(ctx context.Context, username, passwordHash, name, birthDate, phone string) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	userQuery := `
		INSERT INTO users (username, password_hash, name, birth_date, phone)
		VALUES (?, ?, ?, ?, ?)
	`
	res, err := tx.ExecContext(ctx, userQuery, username, passwordHash, name, birthDate, phone)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			if strings.Contains(mysqlErr.Message, "uk_users_phone") {
				return 0, model.ErrDuplicatePhone
			}
			return 0, model.ErrDuplicateUsername
		}
		return 0, err
	}

	userID, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	if _, err := tx.ExecContext(ctx, "INSERT INTO wallets (user_id, balance) VALUES (?, 0)", userID); err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return userID, nil
}

func (s *AuthStore) FindUserByUsername(ctx context.Context, username string) (*model.User, error) {
	var u model.User
	query := `SELECT id, username, password_hash, name, phone FROM users WHERE username = ?`
	err := s.db.QueryRowContext(ctx, query, username).Scan(
		&u.ID,
		&u.Username,
		&u.PasswordHash,
		&u.Name,
		&u.Phone,
	)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *AuthStore) CreateSession(ctx context.Context, sessionID string, userID uint64, expiresAt time.Time) error {
	query := `INSERT INTO sessions (session_id, user_id, expires_at) VALUES (?, ?, ?)`
	_, err := s.db.ExecContext(ctx, query, sessionID, userID, expiresAt)
	return err
}

func (s *AuthStore) FindUserBySessionID(ctx context.Context, sessionID string) (*model.User, error) {
	var u model.User
	query := `
		SELECT u.id, u.username, u.name, u.phone
		FROM sessions s
		INNER JOIN users u ON s.user_id = u.id
		WHERE s.session_id = ? AND s.expires_at > ?
	`
	err := s.db.QueryRowContext(ctx, query, sessionID, time.Now()).Scan(
		&u.ID,
		&u.Username,
		&u.Name,
		&u.Phone,
	)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *AuthStore) DeleteSession(ctx context.Context, sessionID string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM sessions WHERE session_id = ?", sessionID)
	return err
}
