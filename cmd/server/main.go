package main

import (
	"log"
	"net/http"
)

func main() {
	// DB서버에 붙는지 테스트
	db, err := openDB()
	if err != nil {
		log.Fatalf("서버 시작 실패: %v", err)
	}
	defer db.Close()
	log.Println("MariaDB 연결 성공")

	walletStore := NewWalletStore()
	walletHandler := NewWalletHandler(walletStore)

	mux := http.NewServeMux()

	// HandleFunc(주소, 내가 만든 요청처리기) ==> 해당하는 API가 왔을때 요청처리기 작동
	mux.HandleFunc("GET /api/wallet", walletHandler.HandleGetWallet)
	mux.HandleFunc("POST /api/wallet/charge", walletHandler.HandleChargeWallet)

	// 웹사이트 -> 회원가입 관련 함수(중복확인 및 가입하기 담당)
	authStore := NewAuthStore(db)
	authHandler := NewAuthHandler(authStore)
	mux.HandleFunc("GET /api/auth/check-username", authHandler.HandleCheckUsername)
	mux.HandleFunc("POST /api/auth/signup", authHandler.HandleSignup)

	// 웹사이트 -> 로그인(절차: POST검사 -> DB에서 ID조회 -> bcrypt를 통한 PW확인
	// -> 세션 키 만든 후 DB저장 -> 브라우저에 HttpOnly쿠키 발급)
	mux.HandleFunc("POST /api/auth/login", authHandler.HandleLogin)

	// api/auth/me -> 로그인 상태를 유지시키는 역할(logout api를 호출하거나
	// 최초 쿠키를 발급했을때 설정한 유지시간 만료 이전에는 삭제X)
	mux.HandleFunc("GET /api/auth/me", authHandler.HandleMe)

	// 로그인 정보를 정상적으로 삭제 -> 세션쿠키 즉시 삭제
	mux.HandleFunc("POST /api/auth/logout", authHandler.HandleLogout)

	// Handle(주소, 이미 완성된 요청처리기) ==> 해당하는 API가 왔을때 요청처리기 작동
	mux.Handle("GET /", http.FileServer(http.Dir("web")))

	log.Println("서버 실행 중: http://0.0.0.0:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
