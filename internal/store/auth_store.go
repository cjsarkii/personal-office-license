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

// CreateSession은 만료 세션과 상한 초과 오래된 세션을 정리한 뒤 새 세션을 저장한다.
func (s *AuthStore) CreateSession(ctx context.Context, sessionID string, userID uint64, createdAt, expiresAt time.Time, maxSessions int) error {
	if maxSessions < 1 {
		maxSessions = 1
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 같은 계정의 동시 로그인 경합으로 상한을 넘지 않도록 회원 행을 먼저 잠근다.
	var lockedUserID uint64
	if err := tx.QueryRowContext(ctx, "SELECT id FROM users WHERE id = ? FOR UPDATE", userID).Scan(&lockedUserID); err != nil {
		return err
	}

	// 이미 만료된 기존 세션을 먼저 정리한다.
	if _, err := tx.ExecContext(ctx, "DELETE FROM sessions WHERE user_id = ? AND expires_at <= ?", userID, createdAt); err != nil {
		return err
	}

	// 남은 유효 세션을 오래된 순으로 조회해 상한(maxSessions)을 넘는 만큼 삭제한다.
	rows, err := tx.QueryContext(ctx, `
		SELECT session_id
		FROM sessions
		WHERE user_id = ?
		ORDER BY created_at ASC, session_id ASC
	`, userID)
	if err != nil {
		return err
	}

	var activeSessionIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		activeSessionIDs = append(activeSessionIDs, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	if len(activeSessionIDs) >= maxSessions {
		deleteCount := len(activeSessionIDs) - maxSessions + 1
		for _, oldSessionID := range activeSessionIDs[:deleteCount] {
			if _, err := tx.ExecContext(ctx, "DELETE FROM sessions WHERE session_id = ?", oldSessionID); err != nil {
				return err
			}
		}
	}

	insertQuery := `
		INSERT INTO sessions (session_id, user_id, expires_at, created_at)
		VALUES (?, ?, ?, ?)
	`
	if _, err := tx.ExecContext(ctx, insertQuery, sessionID, userID, expiresAt, createdAt); err != nil {
		return err
	}

	return tx.Commit()
}

// FindSessionByID는 유효한 세션 키로 회원 정보와 세션 생성·만료 시각을 조회한다.
func (s *AuthStore) FindSessionByID(ctx context.Context, sessionID string, now time.Time) (*model.SessionAuth, error) {
	var auth model.SessionAuth
	query := `
		SELECT u.id, u.username, u.name, u.phone, s.session_id, s.created_at, s.expires_at
		FROM sessions s
		INNER JOIN users u ON s.user_id = u.id
		WHERE s.session_id = ? AND s.expires_at > ?
	`
	err := s.db.QueryRowContext(ctx, query, sessionID, now).Scan(
		&auth.User.ID,
		&auth.User.Username,
		&auth.User.Name,
		&auth.User.Phone,
		&auth.SessionID,
		&auth.CreatedAt,
		&auth.ExpiresAt,
	)
	if err != nil {
		return nil, err
	}
	return &auth, nil
}

// ExtendSession은 기존 만료 시각이 그대로인 경우에만 새 만료 시각으로 연장한다(낙관적 잠금).
func (s *AuthStore) ExtendSession(ctx context.Context, sessionID string, oldExpiresAt, newExpiresAt time.Time) (bool, error) {
	query := `
		UPDATE sessions
		SET expires_at = ?
		WHERE session_id = ? AND expires_at = ?
	`
	res, err := s.db.ExecContext(ctx, query, newExpiresAt, sessionID, oldExpiresAt)
	if err != nil {
		return false, err
	}

	// 방금 UPDATE로 실제로 바뀐 행 개수
	affected, err := res.RowsAffected()
	if err != nil {
		return false, err
	}

	// 1줄이라도 바뀌었으면 true, 0줄이면 false
	return affected > 0, nil
}

// DeleteSession은 지정한 세션 1건을 삭제한다.
func (s *AuthStore) DeleteSession(ctx context.Context, sessionID string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM sessions WHERE session_id = ?", sessionID)
	return err
}

// DeleteExpiredSessions는 만료 시각이 지난 모든 세션을 일괄 삭제하고 삭제 건수를 반환한다.
func (s *AuthStore) DeleteExpiredSessions(ctx context.Context, now time.Time) (int64, error) {
	res, err := s.db.ExecContext(ctx, "DELETE FROM sessions WHERE expires_at <= ?", now)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
