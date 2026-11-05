package handler

import (
	"encoding/json"
	"errors"
	"goserver/internal/service"
	"goserver/internal/store"
	"goserver/pkg/response"
	"log/slog"
	"net/http"
)

type AssetHandler struct {
	svc *service.AssetService
}

func NewAssetHandler(svc *service.AssetService) *AssetHandler {
	return &AssetHandler{svc: svc}
}

// 注册路由
func (h *AssetHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/assets/categories", h.createCategory)
	mux.HandleFunc("GET /api/assets/categories", h.listCategories)
}

// 请求体结构体
type CreateCategoryRequest struct {
	Name        string  `json:"name"`
	Color       string  `json:"color"`
	Desctiprion *string `json:"description"`
	ModelKey    string  `json:"modelKey"`
}

// 创建分类
func (h *AssetHandler) createCategory(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req CreateCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if req.Name == "" {
		response.Error(w, http.StatusUnprocessableEntity, "name is required")
		return
	}

	desc := ""
	if req.Desctiprion != nil {
		desc = *req.Desctiprion
	}

	category, err := h.svc.CreateCategory(r.Context(), req.Name, req.Color, desc, req.ModelKey)
	if err != nil {
		if errors.Is(err, store.ErrDuplicate) {
			response.Error(w, http.StatusConflict, "category name already exists in this mode")
			return
		}
		slog.Error("failed to create category", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}
	response.JSON(w, http.StatusCreated, category)
}

// 列出分类
func (h *AssetHandler) listCategories(w http.ResponseWriter, r *http.Request) {
	modeKey := r.URL.Query().Get("modeKey")

	categories, err := h.svc.ListCategories(r.Context(), modeKey)
	if err != nil {
		slog.Error("failed to list categories", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	response.JSON(w, http.StatusOK, categories)
}
