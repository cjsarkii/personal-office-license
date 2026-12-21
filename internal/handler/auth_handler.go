package handler

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cjsarkii/personal-office-license/internal/model"
	"github.com/cjsarkii/personal-office-license/internal/store"
	"golang.org/x/crypto/bcrypt"
)

const (
	sessionCookieName      = "session_id"
	sessionIdleDuration    = 1 * time.Hour    // 최초 로그인 기본 생존 시간 (1시간)
	sessionExtendThreshold = 30 * time.Minute // 남은 시간이 30분 이하일 때만 연장 (쓰기 쿨타임)
	sessionExtendStep      = 30 * time.Minute // 조건 충족 시 기존 만료 시각 + 30분 추가 연장
	sessionMaxLifetime     = 24 * time.Hour   // 최초 로그인 기준 절대 최대 수명 (24시간)
	maxSessionsPerUser     = 3                // 계정당 최대 동시 세션 수 (3개)
)

// AuthHandler는 인증 관련 HTTP 요청을 처리한다.
type AuthHandler struct {
	store        *store.AuthStore
	cookieSecure bool
}

func NewAuthHandler(authStore *store.AuthStore, cookieSecure bool) *AuthHandler {
	return &AuthHandler{
		store:        authStore,
		cookieSecure: cookieSecure,
	}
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

	exists, err := h.store.ExistsUsername(r.Context(), username)
	if err != nil {
		writeInternalError(w, r, "아이디 확인 중 오류가 발생했습니다.", err)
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
		writeInternalError(w, r, "비밀번호 처리 중 오류가 발생했습니다.", err)
		return
	}

	userID, err := h.store.CreateUser(r.Context(), username, string(hashedBytes), name, birthDate, phoneDigits)
	if err != nil {
		if errors.Is(err, model.ErrDuplicateUsername) || errors.Is(err, model.ErrDuplicatePhone) {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
		writeInternalError(w, r, "회원가입 처리 중 오류가 발생했습니다.", err)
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

	user, err := h.store.FindUserByUsername(r.Context(), username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusUnauthorized, "아이디 또는 비밀번호가 올바르지 않습니다.")
			return
		}
		writeInternalError(w, r, "로그인 처리 중 오류가 발생했습니다.", err)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			writeError(w, http.StatusUnauthorized, "아이디 또는 비밀번호가 올바르지 않습니다.")
			return
		}
		writeInternalError(w, r, "비밀번호 확인 중 오류가 발생했습니다.", err)
		return
	}

	sessionID, err := generateSessionID()
	if err != nil {
		writeInternalError(w, r, "세션 생성 중 오류가 발생했습니다.", err)
		return
	}

	now := time.Now().Truncate(time.Second)
	expiresAt := now.Add(sessionIdleDuration)
	if err := h.store.CreateSession(r.Context(), sessionID, user.ID, now, expiresAt, maxSessionsPerUser); err != nil {
		writeInternalError(w, r, "세션 저장 중 오류가 발생했습니다.", err)
		return
	}
	h.setSessionCookie(w, sessionID, expiresAt, now)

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
	user, ok := h.authenticateRequest(w, r)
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
		if err := h.store.DeleteSession(r.Context(), cookie.Value); err != nil {
			writeInternalError(w, r, "로그아웃 처리 중 오류가 발생했습니다.", err)
			return
		}
	}

	h.clearSessionCookie(w)
	writeJSON(w, http.StatusOK, model.LogoutResponse{
		Message: "로그아웃되었습니다.",
	})
}

// authenticateRequest는 요청 쿠키의 session_id로 로그인한 회원을 확인하고,
// 절대 수명 초과 여부를 검사한 뒤 남은 시간이 30분 이하이면 30분 추가 연장한다.
func (h *AuthHandler) authenticateRequest(w http.ResponseWriter, r *http.Request) (*model.User, bool) {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil || cookie.Value == "" {
		writeError(w, http.StatusUnauthorized, "로그인이 필요합니다.")
		return nil, false
	}

	now := time.Now()
	auth, err := h.store.FindSessionByID(r.Context(), cookie.Value, now)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			h.clearSessionCookie(w)
			writeError(w, http.StatusUnauthorized, "로그인이 만료되었거나 유효하지 않습니다.")
			return nil, false
		}
		writeInternalError(w, r, "로그인 상태 확인 중 오류가 발생했습니다.", err)
		return nil, false
	}

	// 최초 로그인 기준 절대 최대 수명(24시간) 도달 시 즉시 만료 처리
	maxExpiresAt := auth.CreatedAt.Add(sessionMaxLifetime)
	if !now.Before(maxExpiresAt) {
		if delErr := h.store.DeleteSession(r.Context(), auth.SessionID); delErr != nil {
			log.Printf("[경고] 절대 수명 초과 세션 삭제 실패: %v", delErr)
		}
		h.clearSessionCookie(w)
		writeError(w, http.StatusUnauthorized, "로그인이 만료되었습니다. 다시 로그인해 주세요.")
		return nil, false
	}

	// 남은 시간이 30분 이하일 때만 기존 만료 시각 + 30분 연장 (최대 24시간 상한)
	remaining := auth.ExpiresAt.Sub(now)
	if remaining <= sessionExtendThreshold {
		newExpiresAt := auth.ExpiresAt.Add(sessionExtendStep)
		if newExpiresAt.After(maxExpiresAt) {
			newExpiresAt = maxExpiresAt
		}

		// 실제 늘어날 시간이 있을 때만 조건부 UPDATE 실행 (마지막 30분 반복 쓰기 방지)
		if newExpiresAt.After(auth.ExpiresAt) {
			extended, extErr := h.store.ExtendSession(r.Context(), auth.SessionID, auth.ExpiresAt, newExpiresAt)
			if extErr != nil {
				log.Printf("[경고] 세션 만료 시각 연장 실패: %v", extErr)
			} else if extended {
				h.setSessionCookie(w, auth.SessionID, newExpiresAt, now)
			}
		}
	}

	user := auth.User
	return &user, true
}

func (h *AuthHandler) setSessionCookie(w http.ResponseWriter, sessionID string, expiresAt, now time.Time) {
	maxAge := int(expiresAt.Sub(now).Seconds())
	if maxAge < 1 {
		maxAge = 1
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    sessionID,
		Path:     "/",
		Expires:  expiresAt,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *AuthHandler) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.cookieSecure,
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
