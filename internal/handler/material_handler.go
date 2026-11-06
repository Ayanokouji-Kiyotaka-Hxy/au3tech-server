package handler

import (
	"goserver/internal/service"
	"goserver/pkg/response"
	"log/slog"
	"net/http"
)

type MaterialHandler struct {
	featureSvc  *service.FeatureService
	categorySvc *service.CategoryService
}

func NewMaterialHandler(fSvc *service.FeatureService, cSvc *service.CategoryService) *MaterialHandler {
	return &MaterialHandler{
		featureSvc:  fSvc,
		categorySvc: cSvc,
	}
}

func (h *MaterialHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/materials/features", h.listFeatures)
	mux.HandleFunc("GET /api/materials/categories/tree", h.getCategoryTree)
}

// * 获取特性列表
func (h *MaterialHandler) listFeatures(w http.ResponseWriter, r *http.Request) {
	locale := r.URL.Query().Get("locale")
	features, err := h.featureSvc.ListFeatures(r.Context(), locale)
	if err != nil {
		slog.Error("failed to list features", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}
	response.JSON(w, http.StatusOK, features)
}

// * 获取分类树
func (h *MaterialHandler) getCategoryTree(w http.ResponseWriter, r *http.Request) {
	locale := r.URL.Query().Get("locale")

	tree, err := h.categorySvc.GetCategoryTree(r.Context(), locale)
	if err != nil {
		slog.Error("failed to get category tree", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	response.JSON(w, http.StatusOK, tree)
}
