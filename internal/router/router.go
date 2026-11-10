package router

import (
	"goserver/internal/handler"
	"goserver/internal/middleware"
	"goserver/internal/service"
	"goserver/internal/store"
	"net/http"
)

func NewRouter(dbStore *store.MySQLStore) http.Handler {
	mux := http.NewServeMux()

	// * 静态文件服务
	fs := http.FileServer(http.Dir("./uploads"))
	mux.Handle("GET /uploads/", http.StripPrefix("/uploads/", fs))

	// * 组装 User 模块
	userSvc := service.NewUserService(dbStore)
	userHandler := handler.NewUserHandler(userSvc)
	userHandler.RegisterPublic(mux)
	userHandler.RegisterAdmin(mux)

	// * 组黄 Asset 模块
	assetSvc := service.NewAssetService(dbStore)
	assetHandler := handler.NewAssetHandler(assetSvc)
	assetHandler.RegisterPublic(mux)
	assetHandler.RegisterAdmin(mux)

	// * 组装 Material 模块
	featureSvc := service.NewFeatureService(dbStore)
	categorySvc := service.NewCategoryService(dbStore)
	materialSvc := service.NewMaterialService(dbStore, dbStore)
	materialHandler := handler.NewMaterialHandler(featureSvc, categorySvc, materialSvc)
	materialHandler.RegisterPublic(mux)
	materialHandler.RegisterAdmin(mux)

	// * 组装 Config 模块
	configSvc := service.NewConfigService(dbStore)
	configHandler := handler.NewConfigHandler(configSvc)
	configHandler.RegisterPublic(mux)
	configHandler.RegisterAdmin(mux)

	// * 组装 Dashboard 模块
	dashboardSvc := service.NewDashboardService(dbStore)
	dashboardHandler := handler.NewDashboardHandler(dashboardSvc)
	dashboardHandler.RegisterPublic(mux)
	dashboardHandler.RegisterAdmin(mux)

	// * 组装 Upload 模块
	uploadHandler := handler.NewUploadHandler()
	uploadHandler.RegisterPublic(mux)
	uploadHandler.RegisterAdmin(mux)

	// * 组装全局中间件
	// 日志 -> 跨域 -> 路由
	var finalHandler http.Handler = mux
	finalHandler = middleware.CORS(finalHandler)
	finalHandler = middleware.Logging(finalHandler)

	return finalHandler
}
