package main

import (
	"log"
	"net/http"
)

func main() {
	walletStore := NewWalletStore()
	walletHandler := NewWalletHandler(walletStore)

	mux := http.NewServeMux()

	// HandleFunc(주소, 내가 만든 요청처리기) ==> 해당하는 API가 왔을때 요청처리기 작동
	mux.HandleFunc("GET /api/wallet", walletHandler.HandleGetWallet)
	mux.HandleFunc("POST /api/wallet/charge", walletHandler.HandleChargeWallet)

	// Handle(주소, 이미 완성된 요청처리기) ==> 해당하는 API가 왔을때 요청처리기 작동
	mux.Handle("GET /", http.FileServer(http.Dir("web")))

	log.Println("서버 실행 중: http://0.0.0.0:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
