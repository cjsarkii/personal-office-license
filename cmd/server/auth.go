package main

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

	"github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
)

const (
	sessionCookieName = "session_id"
	sessionDuration   = 24 * time.Hour // 로그인 유지 시간 (24시간)
)

var (
	ErrDuplicateUsername = errors.New("이미 사용 중인 아이디입니다")
	ErrDuplicatePhone    = errors.New("이미 가입된 연락처입니다")
)

// AuthStore는 인증 관련 DB 작업을 담당하는 저장소 구조체다.
// db(*sql.DB)는 특정 테이블 주소가 아니라, office_license DB 전체와 연결된 통로(연결 풀) 하나를 가리킨다.
// 따라서 앞으로 sessions 같은 테이블이 늘어나도 멤버 변수를 추가하지 않고 이 db 하나로 SQL만 다르게 실행한다.
type AuthStore struct {
	db *sql.DB
}

// DB에서 로그인 검증용 회원 정보를 담아오는 구조체
type userRecord struct {
	ID           uint64
	Username     string
	PasswordHash string
	Name         string
	Phone        string
}

// 아이디로 회원 정보 조회
func (s *AuthStore) FindUserByUsername(username string) (*userRecord, error) {
	var u userRecord
	query := `
		SELECT id, username, password_hash, name, phone
		FROM users
		WHERE username = ?
	`
	err := s.db.QueryRow(query, username).Scan(
		&u.ID, &u.Username, &u.PasswordHash, &u.Name, &u.Phone,
	)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// 새 세션을 sessions 테이블에 저장
func (s *AuthStore) CreateSession(sessionID string, userID uint64, expiresAt time.Time) error {
	query := `
		INSERT INTO sessions (session_id, user_id, expires_at)
		VALUES (?, ?, ?)
	`
	_, err := s.db.Exec(query, sessionID, userID, expiresAt)
	return err
}

func NewAuthStore(db *sql.DB) *AuthStore {
	return &AuthStore{db: db}
}

// ExistsUsername은 중복확인 시 해당 아이디가 users 테이블에 이미 있는지 조회한다.
func (s *AuthStore) ExistsUsername(username string) (bool, error) {
	var count int

	// QueryRow는 결과 행이 1개인 SQL을 실행한다.
	// 문자열을 직접 이어 붙이지 않고 ?(자리표시자)를 쓰면, DB가 SQL 명령어 틀과 사용자 입력 데이터를
	// 완전히 분리해 처리하므로 특수문자를 이용한 SQL 인젝션 공격을 근본적으로 막을 수 있다.
	// 실행 결과(행 개수)는 Scan(&count)을 통해 count 변수에 저장된다.
	err := s.db.QueryRow("SELECT COUNT(*) FROM users WHERE username = ?", username).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// CreateUser는 새 회원 정보를 users 테이블에 저장하고, 같은 트랜잭션 안에서 0원 지갑도 함께 생성한다.
func (s *AuthStore) CreateUser(username, passwordHash, name, birthDate, phone string) (int64, error) {
	// 1. 연결 풀에서 전용 연결 1개를 확보해 트랜잭션 시작
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	// 중간에 에러로 빠져나가면 users 저장까지 자동 취소(Commit 완료 후에는 아무 동작 안 함)
	defer tx.Rollback()

	// 2. 회원 정보 저장 (반드시 s.db가 아닌 tx로 실행)
	userQuery := `
		INSERT INTO users (username, password_hash, name, birth_date, phone)
		VALUES (?, ?, ?, ?, ?)
	`
	res, err := tx.Exec(userQuery, username, passwordHash, name, birthDate, phone)
	if err != nil {
		// MariaDB의 UNIQUE 제약 조건 중복 에러(코드 1062)를 구분해 사용자 안내용 에러로 바꾼다.
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			if strings.Contains(mysqlErr.Message, "uk_users_phone") {
				return 0, ErrDuplicatePhone
			}
			return 0, ErrDuplicateUsername
		}
		return 0, err
	}

	userID, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	// 3. 방금 발급된 회원 번호(userID)로 0원 지갑 생성
	//    (DB 기본값이 0이지만, 코드만 보고도 초기 잔액이 0원임을 바로 알 수 있게 명시)
	walletQuery := `INSERT INTO wallets (user_id, balance) VALUES (?, 0)`
	if _, err := tx.Exec(walletQuery, userID); err != nil {
		return 0, err
	}

	// 4. 회원 저장과 지갑 생성을 한 번에 확정
	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return userID, nil
}

// 세션 키로 유효한 로그인 회원 정보를 조회한다.
// sessions와 users를 합쳐(JOIN) 한 번의 SQL로 만료 여부와 회원 정보를 함께 확인한다.
func (s *AuthStore) FindUserBySessionID(sessionID string) (*userRecord, error) {
	var u userRecord
	query := `
		SELECT u.id, u.username, u.name, u.phone
		FROM sessions s
		INNER JOIN users u ON s.user_id = u.id
		WHERE s.session_id = ? AND s.expires_at > ?
	`
	err := s.db.QueryRow(query, sessionID, time.Now()).Scan(
		&u.ID, &u.Username, &u.Name, &u.Phone,
	)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// 로그아웃 시 해당 세션을 DB에서 즉시 삭제한다.
func (s *AuthStore) DeleteSession(sessionID string) error {
	_, err := s.db.Exec("DELETE FROM sessions WHERE session_id = ?", sessionID)
	return err
}

// JSON 주고받기용 구조체
type checkUsernameResponse struct {
	Available bool   `json:"available"`
	Message   string `json:"message,omitempty"`
}

type signupRequest struct {
	Username  string `json:"username"`
	Password  string `json:"password"`
	Name      string `json:"name"`
	BirthDate string `json:"birth_date"`
	Phone     string `json:"phone"`
}

type signupResponse struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type userResponse struct {
	Username string `json:"username"`
	Name     string `json:"name"`
	Phone    string `json:"phone"`
}

type loginResponse struct {
	User userResponse `json:"user"`
}

type meResponse struct {
	User userResponse `json:"user"`
}

type logoutResponse struct {
	Message string `json:"message"`
}

// AuthHandler는 인증 관련 HTTP 요청을 처리하는 구조체다.
// 웹 요청 처리(JSON 읽기·형식 검사·HTTP 상태 코드 응답)와 DB 작업(SQL 실행)의 역할을 분리하기 위해,
// AuthHandler가 DB를 직접 들고 있지 않고 AuthStore의 포인터를 인자로 넘겨받아 연결한다.
type AuthHandler struct {
	store *AuthStore
}

func NewAuthHandler(store *AuthStore) *AuthHandler {
	return &AuthHandler{store: store}
}

// HandleCheckUsername은 GET /api/auth/check-username?username=... 요청을 처리한다.
// 아이디 형식을 먼저 검사한 뒤, ExistsUsername을 호출해 DB 중복 여부를 JSON으로 돌려준다.
func (h *AuthHandler) HandleCheckUsername(w http.ResponseWriter, r *http.Request) {
	username := strings.TrimSpace(r.URL.Query().Get("username"))
	if msg := validateUsername(username); msg != "" {
		writeJSON(w, http.StatusOK, checkUsernameResponse{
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
		writeJSON(w, http.StatusOK, checkUsernameResponse{
			Available: false,
			Message:   "이미 사용 중인 아이디입니다.",
		})
		return
	}

	writeJSON(w, http.StatusOK, checkUsernameResponse{
		Available: true,
	})
}

// HandleSignup은 POST /api/auth/signup 요청을 처리한다.
// 브라우저 화면의 입력 제한은 curl 등으로 언제든 우회할 수 있으므로, 백엔드에서도 모든 입력값을 다시 검사한다.
func (h *AuthHandler) HandleSignup(w http.ResponseWriter, r *http.Request) {
	// 비정상적으로 큰 JSON 본문 전송을 막기 위해 요청 크기를 최대 1MB로 제한한다.
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req signupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "잘못된 요청 형식입니다.")
		return
	}

	// 1. 입력값 공백 제거 및 방어 코드
	username := strings.TrimSpace(req.Username)
	name := strings.TrimSpace(req.Name)
	birthDate := strings.TrimSpace(req.BirthDate)

	if msg := validateUsername(username); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	// bcrypt 암호화는 최대 72바이트까지만 처리하므로 바이트 길이 기준으로 상한을 둔다.
	if len(req.Password) < 4 || len(req.Password) > 72 {
		writeError(w, http.StatusBadRequest, "비밀번호는 4자 이상 72자 이하로 입력해 주세요.")
		return
	}
	// Go의 len()은 바이트 수이므로, 한글 이름 길이는 실제 글자 수(Rune)로 검사한다.
	// 제어 문자(\x00, 줄바꿈, 탭)와 HTML 태그 기호(<, >)도 함께 차단한다.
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

	// 2. 비밀번호 암호화(해시) 생성
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "비밀번호 처리 중 오류가 발생했습니다.")
		return
	}

	// 3. DB 저장
	userID, err := h.store.CreateUser(username, string(hashedBytes), name, birthDate, phoneDigits)
	if err != nil {
		if errors.Is(err, ErrDuplicateUsername) || errors.Is(err, ErrDuplicatePhone) {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "회원가입 처리 중 오류가 발생했습니다.")
		return
	}

	writeJSON(w, http.StatusCreated, signupResponse{
		ID:       userID,
		Username: username,
		Name:     name,
	})
}

// 암호학적으로 안전한 무작위 32바이트를 64자 16진수 문자열로 변환
func generateSessionID() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (h *AuthHandler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	// 1. 요청 방식 및 본문 크기 제한 방어 코드
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST 요청만 허용됩니다.")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "잘못된 요청 형식입니다.")
		return
	}

	username := strings.TrimSpace(req.Username)
	if username == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "아이디와 비밀번호를 모두 입력해 주세요.")
		return
	}

	// 2. 아이디로 회원 조회
	user, err := h.store.FindUserByUsername(username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusUnauthorized, "아이디 또는 비밀번호가 올바르지 않습니다.")
			return
		}
		writeError(w, http.StatusInternalServerError, "로그인 처리 중 오류가 발생했습니다.")
		return
	}

	// 3. bcrypt 비밀번호 대조
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			writeError(w, http.StatusUnauthorized, "아이디 또는 비밀번호가 올바르지 않습니다.")
			return
		}
		writeError(w, http.StatusInternalServerError, "비밀번호 확인 중 오류가 발생했습니다.")
		return
	}

	// 4. 세션 키 생성 및 DB 저장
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

	// 5. 브라우저에 HttpOnly 쿠키 발급
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    sessionID,
		Path:     "/",
		Expires:  expiresAt,
		MaxAge:   int(sessionDuration.Seconds()),
		HttpOnly: true,
		Secure:   false, // 로컬 HTTP 개발용 (추후 Nginx HTTPS 적용 시 true로 전환)
		SameSite: http.SameSiteLaxMode,
	})

	// 6. 프론트엔드 규격에 맞춰 회원 정보 반환
	writeJSON(w, http.StatusOK, loginResponse{
		User: userResponse{
			Username: user.Username,
			Name:     user.Name,
			Phone:    user.Phone,
		},
	})
}

// 브라우저의 session_id 쿠키를 즉시 만료시켜 삭제하는 보조 함수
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

// authenticateRequest는 요청 쿠키의 session_id로 로그인한 회원을 확인한다.
// 인증이 필요한 핸들러(내 정보, 지갑, 주문, 환불 등)에서 공통으로 사용한다.
func authenticateRequest(w http.ResponseWriter, r *http.Request, authStore *AuthStore) (*userRecord, bool) {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil || cookie.Value == "" {
		writeError(w, http.StatusUnauthorized, "로그인이 필요합니다.")
		return nil, false
	}

	user, err := authStore.FindUserBySessionID(cookie.Value)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// DB에 없거나 만료된 쿠키는 브라우저에서도 지워 불필요한 재전송을 막는다.
			clearSessionCookie(w)
			writeError(w, http.StatusUnauthorized, "로그인이 만료되었거나 유효하지 않습니다.")
			return nil, false
		}
		writeError(w, http.StatusInternalServerError, "로그인 상태 확인 중 오류가 발생했습니다.")
		return nil, false
	}

	return user, true
}

// HandleMe는 GET /api/auth/me 요청을 처리한다.
func (h *AuthHandler) HandleMe(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticateRequest(w, r, h.store)
	if !ok {
		return
	}

	writeJSON(w, http.StatusOK, meResponse{
		User: userResponse{
			Username: user.Username,
			Name:     user.Name,
			Phone:    user.Phone,
		},
	})
}

// HandleLogout은 POST /api/auth/logout 요청을 처리한다.
// DB에서 세션을 삭제하고 브라우저 쿠키도 함께 만료시킨다.
func (h *AuthHandler) HandleLogout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(sessionCookieName)
	if err == nil && cookie.Value != "" {
		if err := h.store.DeleteSession(cookie.Value); err != nil {
			writeError(w, http.StatusInternalServerError, "로그아웃 처리 중 오류가 발생했습니다.")
			return
		}
	}

	clearSessionCookie(w)
	writeJSON(w, http.StatusOK, logoutResponse{
		Message: "로그아웃되었습니다.",
	})
}

// validateUsername은 금지 문자를 일일이 막는 대신 허용할 문자(영문·숫자·밑줄)만 통과시킨다.
// 이렇게 하면 한글뿐만 아니라 예상치 못한 특수문자나 공백 입력도 한 번에 차단할 수 있다.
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

// normalizePhone은 프론트엔드 입력 제한을 우회한 잘못된 요청(문자·특수기호 혼합)을 백엔드에서 거절하고,
// 정상 입력이면 DB에 일관된 형식으로 저장하기 위해 하이픈(-)을 뺀 숫자만 반환한다.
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
