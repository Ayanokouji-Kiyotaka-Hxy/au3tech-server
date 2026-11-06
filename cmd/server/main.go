package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/joho/godotenv"
	"github.com/lmittmann/tint"
	"github.com/mattn/go-colorable"

	"goserver/internal/handler"
	"goserver/internal/middleware"
	"goserver/internal/service"
	"goserver/internal/store"
)

func main() {
	output := colorable.NewColorable((os.Stdout))
	// 初始化结构化日志
	var slogHandler slog.Handler
	if os.Getenv("ENV") == "production" {
		slogHandler = slog.NewJSONHandler(os.Stdout, nil)
	} else {
		slogHandler = tint.NewTextHandler(output, &tint.Options{
			TimeFormat: "15:04:05.000",  // 时间格式
			Level:      slog.LevelDebug, // 最低打印级别，默认info
			ReplaceAttr: func(groups []string, attr slog.Attr) slog.Attr {
				if attr.Key == "error" {
					return tint.Attr(9, attr)
				}
				if attr.Key == "status" {
					return tint.Attr(4, attr)
				}
				return attr
			},
		})
	}
	logger := slog.New(slogHandler)
	slog.SetDefault(logger) // 设为全局默认，替换掉旧的 log

	// 加载 .env 文件
	if err := godotenv.Load(); err != nil {
		slog.Warn("warning: no .env file found, relying on system environment variables")
	}

	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		slog.Error("missing required environment variable: DB_DSN")
		os.Exit(1)
	}

	// 初始化数据存储
	dbStore, err := store.NewMySQLStore(dsn)
	if err != nil {
		slog.Error("failed to connect database", "error", err)
		os.Exit(1)
	}

	mux := http.NewServeMux()

	userHandler := handler.NewUserHandler(dbStore)
	userHandler.Register(mux)

	assetSvc := service.NewAssetService(dbStore)
	assetHandler := handler.NewAssetHandler(assetSvc)
	assetHandler.Register(mux)

	featureSvc := service.NewFeatureService(dbStore)
	categorySvc := service.NewCategoryService(dbStore)
	materialSvc := service.NewMaterialService(dbStore, dbStore)
	materialHandler := handler.NewMaterialHandler(featureSvc, categorySvc, materialSvc)
	materialHandler.Register(mux)

	warpped := middleware.Logging(mux)

	// 端口从环境变量读
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	srv := &http.Server{Addr: addr, Handler: warpped}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	go func() {
		slog.Info("server listening on http://localhost" + addr)

		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("listen error", "error", err)
			os.Exit(1)
		}
	}()

	// 主流程阻塞在这里，直到收到信号
	<-ctx.Done()
	slog.Info("shutting down server...")

	// 给 10s 请求缓冲时间
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("shutdown error", "error", err)
	}
	slog.Info("server stopped")
}
