package handler

import (
	"goserver/internal/service"
	"goserver/pkg/response"
	"log/slog"
	"net/http"
)

type DashboardHandler struct {
	svc *service.DashboardService
}

func NewDashboardHandler(svc *service.DashboardService) *DashboardHandler {
	return &DashboardHandler{svc: svc}
}

func (h *DashboardHandler) RegisterPublic(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/dashboard", h.getStats)
}

func (h *DashboardHandler) RegisterAdmin(mux *http.ServeMux) {
}

func (h *DashboardHandler) getStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.svc.GetStats(r.Context())
	if err != nil {
		slog.Error("failed to get dashboard stats", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	response.JSON(w, http.StatusOK, stats)
}
