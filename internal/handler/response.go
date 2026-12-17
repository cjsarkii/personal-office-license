package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

type errorResponse struct {
	Error string `json:"error"`
}

// writeJSON은 응답 헤더를 JSON으로 지정하고 상태 코드와 데이터를 내려보낸다.
func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// writeError는 모든 API에서 동일한 형식({"error": "사유"})으로 오류를 응답한다.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorResponse{Error: msg})
}

// writeInternalError는 예상치 못한 500 서버 내부 오류를 통일된 형식으로 로그에 남기고,
// 브라우저에는 내부 정보를 숨긴 안전한 안내 문구만 응답한다.
func writeInternalError(w http.ResponseWriter, r *http.Request, msg string, err error) {
	if errors.Is(err, context.Canceled) {
		log.Printf("[취소] %s %s: 클라이언트 연결 종료 (%v)", r.Method, r.URL.Path, err)
		return
	}
	log.Printf("[500] %s %s: %v", r.Method, r.URL.Path, err)
	writeError(w, http.StatusInternalServerError, msg)
}
