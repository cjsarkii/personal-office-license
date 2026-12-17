package main

import (
	"log"
	"net/http"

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

	// 2. 부품 조립 (저장소 -> 요청처리기)
	// 하나의 DB 연결 통로(db)를 authStore와 walletStore가 함께 사용
	authStore := store.NewAuthStore(db)
	authHandler := handler.NewAuthHandler(authStore)

	// 지갑 요청처리기는 로그인 쿠키 확인을 위해 authStore도 함께 전달받음
	walletStore := store.NewWalletStore(db)
	walletHandler := handler.NewWalletHandler(walletStore, authStore)

	// 상품 요청처리기는 비로그인 상태에서도 조회 가능하므로 productStore만 전달
	productStore := store.NewProductStore(db)
	productHandler := handler.NewProductHandler(productStore)

	// 주문 요청처리기는 로그인 쿠키 확인을 위해 authStore도 함께 전달받음
	orderStore := store.NewOrderStore(db)
	orderHandler := handler.NewOrderHandler(orderStore, authStore)

	// 라이선스 조회 요청처리기는 비로그인 상태에서도 조회 가능
	// 라이선스 정품 인증을 위해서는 로그인 정보가 필요하므로 authStore함께 전달
	licenseStore := store.NewLicenseStore(db)
	licenseHandler := handler.NewLicenseHandler(licenseStore, authStore)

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

	// 4. 서버 실행
	log.Println("서버 실행 중: http://0.0.0.0:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
