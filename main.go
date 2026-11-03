package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"goserver/handler"
	"goserver/middleware"
	"goserver/store"
)

func main() {
	// 初始化数据存储
	userStore := store.NewMemoryStore()

	mux := http.NewServeMux()
	handler.Register(mux, userStore)

	warpped := middleware.Logging(mux)

	// 端口从环境变量读
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	srv := &http.Server{
		Addr:    addr,
		Handler: warpped,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	go func() {
		log.Println("server listening on http://localhost" + addr)

		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("listen error: %v", err)
		}
	}()

	// 主流程阻塞在这里，直到收到信号
	<-ctx.Done()
	log.Println("shutting down server...")

	// 给 10s 请求缓冲时间
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
	log.Println("server stopped")
}
