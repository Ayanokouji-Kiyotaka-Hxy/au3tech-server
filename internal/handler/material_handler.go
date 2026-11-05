package handler

import (
	"goserver/internal/service"
	"goserver/pkg/response"
	"log/slog"
	"net/http"
)

type MaterialHandler struct {
	featureSvc *service.FeatureService
}

func NewMaterialHandler(fsvc *service.FeatureService) *MaterialHandler {
	return &MaterialHandler{featureSvc: fsvc}
}

func (h *MaterialHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/api/materials/features", h.listFeatures)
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
