package response

import (
	"encoding/json"
	"log"
	"net/http"
)

// ErrorResponse 是所有错误响应的统一形状
type ErrorResponse struct {
	Error string `json:"error"`
}

// JSON 以指定状态码返回 JSON 序列化后的 data
func JSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("response.JSON encode error: %v", err)
	}
}

// Error 以指定状态码返回统一格式的错误 JSON
func Error(w http.ResponseWriter, status int, msg string) {
	JSON(w, status, ErrorResponse{Error: msg})
}
