package handler

import (
	"encoding/json"
	"errors"
	"goserver/internal/model"
	"goserver/internal/service"
	"goserver/internal/store"
	"goserver/pkg/response"
	"log/slog"
	"net/http"
	"strconv"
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
	mux.HandleFunc("PUT /api/assets/categories/{id}", h.updateCategory)
	mux.HandleFunc("DELETE /api/assets/categories/{id}", h.deleteCategory)

	mux.HandleFunc("POST /api/assets", h.createAsset)
	mux.HandleFunc("GET /api/assets", h.listAssets)
}

// 请求体结构体
type CreateCategoryRequest struct {
	Name        string  `json:"name"`
	Color       string  `json:"color"`
	Description *string `json:"description"`
	ModeKey     string  `json:"modeKey"`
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
	if req.Description != nil {
		desc = *req.Description
	}

	category, err := h.svc.CreateCategory(r.Context(), req.Name, req.Color, desc, req.ModeKey)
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

// 更新分类
func (h *AssetHandler) updateCategory(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}

	var req CreateCategoryRequest // 复用之前的请求体结构
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	desc := ""
	if req.Description != nil {
		desc = *req.Description
	}

	c, err := h.svc.UpdateCategory(r.Context(), id, req.Name, req.Color, desc, req.ModeKey)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "category not found")
			return
		}
		if errors.Is(err, store.ErrDuplicate) {
			response.Error(w, http.StatusConflict, "name already exists")
			return
		}
		slog.Error("failed to update category", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	response.JSON(w, http.StatusOK, c)
}

// 删除分类
func (h *AssetHandler) deleteCategory(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	err := h.svc.DeleteCategory(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "category not found")
			return
		}
		slog.Error("failed to delete category", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// 创建资源
func (h *AssetHandler) createAsset(w http.ResponseWriter, r *http.Request) {
	var req model.DesignAsset
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	// 简单校验
	if req.CategoryID <= 0 || req.Name == "" || req.FilePath == "" || req.FileName == "" {
		response.Error(w, http.StatusUnprocessableEntity, "missing required fields")
		return
	}

	a, err := h.svc.CreateAsset(r.Context(), &req)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusBadRequest, "category does not exist")
			return
		}
		if errors.Is(err, store.ErrDuplicate) {
			response.Error(w, http.StatusConflict, "file path already recorded")
			return
		}
		slog.Error("failed to create asset", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	response.JSON(w, http.StatusCreated, a)
}

type ListAssetsResponse struct {
	Data  []model.DesignAsset `json:"data"`
	Total int                 `json:"total"`
	Page  int                 `json:"page"`
	Size  int                 `json:"size"`
}

// 列出资源
func (h *AssetHandler) listAssets(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	categoryID, _ := strconv.Atoi(q.Get("categoryId"))
	assetType := q.Get("type")
	keyword := q.Get("keyword")
	page, _ := strconv.Atoi(q.Get("page"))
	size, _ := strconv.Atoi(q.Get("size"))

	assets, total, err := h.svc.ListAssets(r.Context(), categoryID, assetType, keyword, page, size)
	if err != nil {
		slog.Error("failed to list assets", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}

	// 处理一下 page 和 size 的默认值回显
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}

	response.JSON(w, http.StatusOK, ListAssetsResponse{
		Data: assets, Total: total, Page: page, Size: size,
	})
}
