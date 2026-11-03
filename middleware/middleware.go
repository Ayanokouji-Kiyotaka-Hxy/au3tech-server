package middleware

import (
	"log"
	"net/http"
	"time"
)

// responseRecorder 是 http.ResponseWriter 的包装器，用于记录状态码
type responseRecorder struct {
	http.ResponseWriter
	statusCode int
}

// WriteHeader 重写，先记录状态码，再转发给真正的 ResponseWriter
func (r *responseRecorder) WriteHeader(code int) {
	r.statusCode = code
	r.ResponseWriter.WriteHeader(code)
}

// 记录请求信息
func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		rec := &responseRecorder{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(rec, r)

		log.Printf("%s %s %d %v", r.Method, r.URL.Path, rec.statusCode, time.Since(start))
	})
}
