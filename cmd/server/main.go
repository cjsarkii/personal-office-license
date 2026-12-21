package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/cjsarkii/personal-office-license/internal/handler"
	"github.com/cjsarkii/personal-office-license/internal/store"
)

func main() {
	// 1. DB 연결
	db, err := store.OpenDB()
	if err != nil {
		log.Fatalf("서버 시작 실패: %v", err)
	}
	defer db.Close()
	log.Println("MariaDB 연결 성공")

	// 1-1. 세션 쿠키 Secure 환경변수 확인 (미지정 시 로컬 개발용 false)
	cookieSecure, err := parseCookieSecure()
	if err != nil {
		log.Fatalf("서버 설정 오류: %v", err)
	}
	log.Printf("세션 쿠키 Secure 설정: %t", cookieSecure)

	// 2. 부품 조립 (저장소 -> 요청처리기)
	// 하나의 DB 연결 통로(db)를 authStore와 walletStore가 함께 사용
	authStore := store.NewAuthStore(db)
	authHandler := handler.NewAuthHandler(authStore, cookieSecure)

	// 지갑 요청처리기는 로그인 쿠키 확인을 위해 authStore도 함께 전달받음
	walletStore := store.NewWalletStore(db)
	walletHandler := handler.NewWalletHandler(walletStore, authHandler)

	// 상품 요청처리기는 비로그인 상태에서도 조회 가능하므로 productStore만 전달
	productStore := store.NewProductStore(db)
	productHandler := handler.NewProductHandler(productStore)

	// 주문 요청처리기는 로그인 쿠키 확인을 위해 authStore도 함께 전달받음
	orderStore := store.NewOrderStore(db)
	orderHandler := handler.NewOrderHandler(orderStore, authHandler)

	// 라이선스 조회 요청처리기는 비로그인 상태에서도 조회 가능
	// 라이선스 정품 인증을 위해서는 로그인 정보가 필요하므로 authStore함께 전달
	licenseStore := store.NewLicenseStore(db)
	licenseHandler := handler.NewLicenseHandler(licenseStore, authHandler)

	// 3. 주소 연결 (ServeMux 안내판 생성 및 API 매칭)
	mux := http.NewServeMux()

	// 인증 API (중복확인 · 회원가입 · 로그인 · 로그인 유지 확인 · 로그아웃)
	mux.HandleFunc("GET /api/auth/check-username", authHandler.HandleCheckUsername)
	mux.HandleFunc("POST /api/auth/signup", authHandler.HandleSignup)
	mux.HandleFunc("POST /api/auth/login", authHandler.HandleLogin)
	mux.HandleFunc("GET /api/auth/me", authHandler.HandleMe)
	mux.HandleFunc("POST /api/auth/logout", authHandler.HandleLogout)

	// 회원별 포인트 지갑 API (로그인 세션 확인 후 본인 지갑만 조회 · 충전)
	mux.HandleFunc("GET /api/wallet", walletHandler.HandleGetWallet)
	mux.HandleFunc("POST /api/wallet/charge", walletHandler.HandleChargeWallet)

	// 상품 목록 API (비로그인 포함 누구나 조회 가능)
	mux.HandleFunc("GET /api/products", productHandler.HandleListProducts)

	// 상품 구매 · 내 주문 목록 조회 · 주문 환불 API 연결
	mux.HandleFunc("POST /api/orders", orderHandler.HandleCreateOrder)
	mux.HandleFunc("GET /api/orders", orderHandler.HandleListOrders)
	mux.HandleFunc("POST /api/orders/refund", orderHandler.HandleRefundOrder)

	// 라이선스 상태 조회(비로그인 허용) · 정품 인증 · 설치 파일 다운로드 API
	mux.HandleFunc("GET /api/keys/status", licenseHandler.HandleGetLicenseStatus)
	mux.HandleFunc("POST /api/keys/activate", licenseHandler.HandleActivateLicense)
	mux.HandleFunc("GET /api/keys/download", licenseHandler.HandleDownloadLicense)

	// 정적 웹 파일 제공 (web/index.html 등)
	mux.Handle("GET /", http.FileServer(http.Dir("web")))

	// 4. 서버 설정 (환경변수 우선 수신 주소 + 단계별 타임아웃 적용)
	serverAddr := strings.TrimSpace(os.Getenv("SERVER_ADDR"))
	if serverAddr == "" {
		serverAddr = ":8080"
	}

	srv := &http.Server{
		Addr:              serverAddr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// 5. 종료 신호(SIGINT, SIGTERM) 감지 및 서버 비동기 실행
	sigCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// 백그라운드 만료 세션 청소 고루틴 시작 (1시간 주기, 종료 신호 시 함께 정리)
	cleanupCtx, cancelCleanup := context.WithCancel(sigCtx)
	var bgWg sync.WaitGroup
	bgWg.Add(1)
	go func() {
		defer bgWg.Done()
		runSessionCleanup(cleanupCtx, authStore, 1*time.Hour)
	}()
	defer bgWg.Wait()
	defer cancelCleanup()

	errCh := make(chan error, 1)
	go func() {
		log.Printf("서버 실행 중: %s", serverAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	// 종료 신호 또는 서버 시작·실행 오류 대기
	select {
	case err := <-errCh:
		log.Printf("서버 실행 오류: %v", err)
		return
	case <-sigCtx.Done():
		stop()
		log.Println("종료 신호 수신: 처리 중인 요청을 마무리합니다...")
	}

	// 6. 우아한 종료 (최대 10초 대기)
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("우아한 종료 시간 초과(강제 종료 전환): %v", err)
		if closeErr := srv.Close(); closeErr != nil {
			log.Printf("서버 강제 종료 오류: %v", closeErr)
		}
		return
	}

	log.Println("서버가 안전하게 종료되었습니다.")
}

// runSessionCleanup은 서버 실행 중 주기적으로 만료된 세션을 DB에서 일괄 삭제한다.
func runSessionCleanup(ctx context.Context, authStore *store.AuthStore, interval time.Duration) {
	cleanupOnce := func() {
		queryCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()

		deleted, err := authStore.DeleteExpiredSessions(queryCtx, time.Now())
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return
			}
			log.Printf("[경고] 만료 세션 정리 실패: %v", err)
			return
		}
		if deleted > 0 {
			log.Printf("[세션 정리] 만료된 세션 %d건 삭제", deleted)
		}
	}

	// 서버 시작 직후 기존에 쌓여 있던 만료 세션 1회 정리
	cleanupOnce()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			cleanupOnce()
		}
	}
}

// parseCookieSecure는 COOKIE_SECURE 환경변수를 bool 값으로 변환한다.
func parseCookieSecure() (bool, error) {
	raw := strings.ToLower(strings.TrimSpace(os.Getenv("COOKIE_SECURE")))
	switch raw {
	case "", "false":
		return false, nil
	case "true":
		return true, nil
	default:
		return false, fmt.Errorf("COOKIE_SECURE 값이 올바르지 않습니다 (true 또는 false만 허용, 입력값: %q)", raw)
	}
}
