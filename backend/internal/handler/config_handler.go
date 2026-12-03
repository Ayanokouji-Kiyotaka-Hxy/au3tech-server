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

func (h *ConfigHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/configs/{machineId}", h.getConfig)
	mux.HandleFunc("GET /api/configs", h.listConfigs)
	mux.HandleFunc("POST /api/configs", middleware.RequireAdmin(h.createConfig))
	mux.HandleFunc("PUT /api/configs/{machineId}", middleware.RequireAdmin(h.updateConfig))
	mux.HandleFunc("DELETE /api/configs/{machineId}", middleware.RequireAdmin(h.deleteConfig))
	mux.HandleFunc("GET /api/configs/machines", h.listMachineBasics)

	// * 机型配置导入导出（ZIP 包）
	h.registerConfigPackageRoutes(mux)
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

// * 创建配置
func (h *ConfigHandler) createConfig(w http.ResponseWriter, r *http.Request) {
	var cfg model.MachineConfig
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	err := h.svc.CreateConfig(r.Context(), &cfg)
	if err != nil {
		if errors.Is(err, store.ErrDuplicate) {
			response.Error(w, http.StatusConflict, "machineId already exists")
			return
		}
		if strings.Contains(err.Error(), "required") || strings.Contains(err.Error(), "valid JSON") {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		slog.Error("failed to create config", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	response.JSON(w, http.StatusCreated, cfg)
}

// * 更新配置
func (h *ConfigHandler) updateConfig(w http.ResponseWriter, r *http.Request) {
	machineID := r.PathValue("machineId")

	var cfg model.MachineConfig
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	// 强制以 URL 上的 ID 为准
	cfg.MachineID = machineID

	err := h.svc.UpdateConfig(r.Context(), &cfg)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "machine config not found")
			return
		}
		if strings.Contains(err.Error(), "required") || strings.Contains(err.Error(), "valid JSON") {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		slog.Error("failed to update config", "error", err)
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

// * 获取基础信息列表
func (h *ConfigHandler) listMachineBasics(w http.ResponseWriter, r *http.Request) {
	basics, err := h.svc.ListMachineBasics(r.Context())
	if err != nil {
		slog.Error("failed to list machine basics", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	response.JSON(w, http.StatusOK, basics)
}
