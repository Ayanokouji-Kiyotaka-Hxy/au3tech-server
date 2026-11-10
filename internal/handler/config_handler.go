package handler

import (
	"encoding/json"
	"errors"
	"goserver/internal/middleware"
	"goserver/internal/model"
	"goserver/internal/service"
	"goserver/internal/store"
	"goserver/pkg/response"
	"log/slog"
	"net/http"
	"strings"
)

type ConfigHandler struct {
	svc *service.ConfigService
}

func NewConfigHandler(svc *service.ConfigService) *ConfigHandler {
	return &ConfigHandler{svc: svc}
}

func (h *ConfigHandler) RegisterPublic(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/configs/{machineId}", h.getConfig)
	mux.HandleFunc("GET /api/configs", h.listConfigs)
}

func (h *ConfigHandler) RegisterAdmin(mux *http.ServeMux) {
	mux.HandleFunc("PUT /api/configs/{machineId}", middleware.RequireAdmin(h.upsertConfig))
	mux.HandleFunc("DELETE /api/configs/{machineId}", middleware.RequireAdmin(h.deleteConfig))
}

// * 获取配置
func (h *ConfigHandler) getConfig(w http.ResponseWriter, r *http.Request) {
	machineID := r.PathValue("machineId")
	cfg, err := h.svc.GetConfig(r.Context(), machineID)
	if err != nil {
		slog.Error("failed to get config", "error", err)
		response.Error(w, http.StatusInternalServerError, "internale error")
		return
	}
	response.JSON(w, http.StatusOK, cfg)
}

// * 更新或插入配置
func (h *ConfigHandler) upsertConfig(w http.ResponseWriter, r *http.Request) {
	machineID := r.PathValue("machineId")

	var cfg model.MachineConfig
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	// 强制 URL 上的 machineId
	cfg.MachineID = machineID

	err := h.svc.UpsertConfig(r.Context(), &cfg)
	if err != nil {
		if strings.Contains(err.Error(), "invalid") {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		slog.Error("failed to save config", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	response.JSON(w, http.StatusOK, cfg)
}

// * 删除配置
func (h *ConfigHandler) deleteConfig(w http.ResponseWriter, r *http.Request) {
	machineID := r.PathValue("machineId")
	err := h.svc.DeleteConfig(r.Context(), machineID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "material not found")
			return
		}
		slog.Error("failed to delete config", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// * 获取配置列表
func (h *ConfigHandler) listConfigs(w http.ResponseWriter, r *http.Request) {
	configs, err := h.svc.ListConfigs(r.Context())
	if err != nil {
		slog.Error("failed to list configs", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	response.JSON(w, http.StatusOK, configs)
}
