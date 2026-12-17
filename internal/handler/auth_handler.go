package handler

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cjsarkii/personal-office-license/internal/model"
	"github.com/cjsarkii/personal-office-license/internal/store"
	"golang.org/x/crypto/bcrypt"
)

const (
	sessionCookieName = "session_id"
	sessionDuration   = 24 * time.Hour // 로그인 유지 시간 (24시간)
)

// AuthHandler는 인증 관련 HTTP 요청을 처리한다.
type AuthHandler struct {
	store *store.AuthStore
}

func NewAuthHandler(authStore *store.AuthStore) *AuthHandler {
	return &AuthHandler{store: authStore}
}

// HandleCheckUsername은 GET /api/auth/check-username?username=... 요청을 처리한다.
func (h *AuthHandler) HandleCheckUsername(w http.ResponseWriter, r *http.Request) {
	username := strings.TrimSpace(r.URL.Query().Get("username"))
	if msg := validateUsername(username); msg != "" {
		writeJSON(w, http.StatusOK, model.CheckUsernameResponse{
			Available: false,
			Message:   msg,
		})
		return
	}

	exists, err := h.store.ExistsUsername(username)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "아이디 확인 중 오류가 발생했습니다.")
		return
	}

	if exists {
		writeJSON(w, http.StatusOK, model.CheckUsernameResponse{
			Available: false,
			Message:   "이미 사용 중인 아이디입니다.",
		})
		return
	}

	writeJSON(w, http.StatusOK, model.CheckUsernameResponse{
		Available: true,
	})
}

// HandleSignup은 POST /api/auth/signup 요청을 처리한다.
func (h *AuthHandler) HandleSignup(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	var req model.SignupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "잘못된 요청 형식입니다.")
		return
	}

	username := strings.TrimSpace(req.Username)
	name := strings.TrimSpace(req.Name)
	birthDate := strings.TrimSpace(req.BirthDate)

	if msg := validateUsername(username); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	if len(req.Password) < 4 || len(req.Password) > 72 {
		writeError(w, http.StatusBadRequest, "비밀번호는 4자 이상 72자 이하로 입력해 주세요.")
		return
	}
	nameLen := utf8.RuneCountInString(name)
	if nameLen < 1 || nameLen > 50 || strings.ContainsAny(name, "\x00\r\n\t<>") {
		writeError(w, http.StatusBadRequest, "이름을 올바르게 입력해 주세요.")
		return
	}
	if _, err := time.Parse("2006-01-02", birthDate); err != nil {
		writeError(w, http.StatusBadRequest, "생년월일 형식이 올바르지 않습니다. (YYYY-MM-DD)")
		return
	}

	phoneDigits, ok := normalizePhone(req.Phone)
	if !ok {
		writeError(w, http.StatusBadRequest, "연락처는 숫자와 하이픈(-)만 사용해 10~11자리로 입력해 주세요.")
		return
	}

	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "비밀번호 처리 중 오류가 발생했습니다.")
		return
	}

	userID, err := h.store.CreateUser(username, string(hashedBytes), name, birthDate, phoneDigits)
	if err != nil {
		if errors.Is(err, model.ErrDuplicateUsername) || errors.Is(err, model.ErrDuplicatePhone) {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "회원가입 처리 중 오류가 발생했습니다.")
		return
	}

	writeJSON(w, http.StatusCreated, model.SignupResponse{
		ID:       userID,
		Username: username,
		Name:     name,
	})
}

// HandleLogin은 POST /api/auth/login 요청을 처리한다.
func (h *AuthHandler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST 요청만 허용됩니다.")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	var req model.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "잘못된 요청 형식입니다.")
		return
	}

	username := strings.TrimSpace(req.Username)
	if username == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "아이디와 비밀번호를 모두 입력해 주세요.")
		return
	}

	user, err := h.store.FindUserByUsername(username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusUnauthorized, "아이디 또는 비밀번호가 올바르지 않습니다.")
			return
		}
		writeError(w, http.StatusInternalServerError, "로그인 처리 중 오류가 발생했습니다.")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			writeError(w, http.StatusUnauthorized, "아이디 또는 비밀번호가 올바르지 않습니다.")
			return
		}
		writeError(w, http.StatusInternalServerError, "비밀번호 확인 중 오류가 발생했습니다.")
		return
	}

	sessionID, err := generateSessionID()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "세션 생성 중 오류가 발생했습니다.")
		return
	}

	expiresAt := time.Now().Add(sessionDuration)
	if err := h.store.CreateSession(sessionID, user.ID, expiresAt); err != nil {
		writeError(w, http.StatusInternalServerError, "세션 저장 중 오류가 발생했습니다.")
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    sessionID,
		Path:     "/",
		Expires:  expiresAt,
		MaxAge:   int(sessionDuration.Seconds()),
		HttpOnly: true,
		Secure:   false, // 로컬 HTTP 개발용 (추후 HTTPS 배포 시 환경변수로 전환)
		SameSite: http.SameSiteLaxMode,
	})

	writeJSON(w, http.StatusOK, model.LoginResponse{
		User: model.UserResponse{
			Username: user.Username,
			Name:     user.Name,
			Phone:    user.Phone,
		},
	})
}

// HandleMe는 GET /api/auth/me 요청을 처리한다.
func (h *AuthHandler) HandleMe(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticateRequest(w, r, h.store)
	if !ok {
		return
	}

	writeJSON(w, http.StatusOK, model.MeResponse{
		User: model.UserResponse{
			Username: user.Username,
			Name:     user.Name,
			Phone:    user.Phone,
		},
	})
}

// HandleLogout은 POST /api/auth/logout 요청을 처리한다.
func (h *AuthHandler) HandleLogout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(sessionCookieName)
	if err == nil && cookie.Value != "" {
		if err := h.store.DeleteSession(cookie.Value); err != nil {
			writeError(w, http.StatusInternalServerError, "로그아웃 처리 중 오류가 발생했습니다.")
			return
		}
	}

	clearSessionCookie(w)
	writeJSON(w, http.StatusOK, model.LogoutResponse{
		Message: "로그아웃되었습니다.",
	})
}

// authenticateRequest는 요청 쿠키의 session_id로 로그인한 회원을 확인한다.
func authenticateRequest(w http.ResponseWriter, r *http.Request, authStore *store.AuthStore) (*model.User, bool) {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil || cookie.Value == "" {
		writeError(w, http.StatusUnauthorized, "로그인이 필요합니다.")
		return nil, false
	}

	user, err := authStore.FindUserBySessionID(cookie.Value)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			clearSessionCookie(w)
			writeError(w, http.StatusUnauthorized, "로그인이 만료되었거나 유효하지 않습니다.")
			return nil, false
		}
		writeError(w, http.StatusInternalServerError, "로그인 상태 확인 중 오류가 발생했습니다.")
		return nil, false
	}

	return user, true
}

func clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	})
}

func generateSessionID() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func validateUsername(username string) string {
	length := utf8.RuneCountInString(username)
	if length < 3 || length > 50 {
		return "아이디는 3자 이상 50자 이하로 입력해 주세요."
	}
	for _, r := range username {
		isLower := r >= 'a' && r <= 'z'
		isUpper := r >= 'A' && r <= 'Z'
		isDigit := r >= '0' && r <= '9'
		if !isLower && !isUpper && !isDigit && r != '_' {
			return "아이디는 영문, 숫자, 밑줄(_)만 사용할 수 있습니다."
		}
	}
	return ""
}

func normalizePhone(s string) (string, bool) {
	trimmed := strings.TrimSpace(s)
	var b strings.Builder
	for _, r := range trimmed {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		} else if r == '-' {
			continue
		} else {
			return "", false
		}
	}
	digits := b.String()
	if len(digits) < 10 || len(digits) > 11 {
		return "", false
	}
	return digits, true
}
