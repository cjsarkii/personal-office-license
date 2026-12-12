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

	// Handle(주소, 이미 완성된 요청처리기) ==> 해당하는 API가 왔을때 요청처리기 작동
	mux.Handle("GET /", http.FileServer(http.Dir("web")))

	log.Println("서버 실행 중: http://0.0.0.0:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
