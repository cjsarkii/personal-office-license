package model

import (
	"errors"
	"time"
)

var (
	ErrDuplicateUsername = errors.New("이미 사용 중인 아이디입니다")
	ErrDuplicatePhone    = errors.New("이미 가입된 연락처입니다")
)

// User는 DB(users 테이블)에서 조회한 회원 정보를 계층 간에 전달하는 구조체다.
type User struct {
	ID           uint64
	Username     string
	PasswordHash string
	Name         string
	Phone        string
}

// SessionAuth는 세션 검증 시 회원 정보와 세션의 생성·만료 시각을 함께 전달한다.
type SessionAuth struct {
	User      User
	SessionID string
	CreatedAt time.Time
	ExpiresAt time.Time
}

type CheckUsernameResponse struct {
	Available bool   `json:"available"`
	Message   string `json:"message,omitempty"`
}

type SignupRequest struct {
	Username  string `json:"username"`
	Password  string `json:"password"`
	Name      string `json:"name"`
	BirthDate string `json:"birth_date"`
	Phone     string `json:"phone"`
}

type SignupResponse struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type UserResponse struct {
	Username string `json:"username"`
	Name     string `json:"name"`
	Phone    string `json:"phone"`
}

type LoginResponse struct {
	User UserResponse `json:"user"`
}

type MeResponse struct {
	User UserResponse `json:"user"`
}

type LogoutResponse struct {
	Message string `json:"message"`
}
