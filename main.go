package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/joho/godotenv"

	"goserver/handler"
	"goserver/middleware"
	"goserver/store"
)

func main() {
	// 加载 .env 文件
	if err := godotenv.Load(); err != nil {
		log.Println("warning: no .env file found, relying on system environment variables")
	}

	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("missing required environment variable: DB_DSN")
	}

	// 初始化数据存储
	userStore, err := store.NewMySQLStore(dsn)
	if err != nil {
		log.Fatalf("failed to connect MySQL: %v", err)
	}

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
