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
	"strconv"
	"strings"
)

type MaterialHandler struct {
	featureSvc  *service.FeatureService
	categorySvc *service.CategoryService
	materialSvc *service.MaterialService
}

func NewMaterialHandler(fSvc *service.FeatureService, cSvc *service.CategoryService, mSvc *service.MaterialService) *MaterialHandler {
	return &MaterialHandler{
		featureSvc:  fSvc,
		categorySvc: cSvc,
		materialSvc: mSvc,
	}
}

func (h *MaterialHandler) Register(mux *http.ServeMux) {
	// 分类
	mux.HandleFunc("POST /api/materials/categories", middleware.RequireAdmin(h.createCategory))
	mux.HandleFunc("PUT /api/materials/categories/{id}", middleware.RequireAdmin(h.updateCategory))
	mux.HandleFunc("DELETE /api/materials/categories/{id}", middleware.RequireAdmin(h.deleteCategory))
	mux.HandleFunc("GET /api/materials/categories/tree", h.getCategoryTree)
	mux.HandleFunc("GET /api/materials/categories/{id}", h.getCategoryDetail)

	// 特性
	mux.HandleFunc("GET /api/materials/features", h.listFeatures)
	mux.HandleFunc("GET /api/materials/features/{id}", h.getFeatureDetail)
	mux.HandleFunc("POST /api/materials/features", middleware.RequireAdmin(h.createFeature))
	mux.HandleFunc("PUT /api/materials/features/{id}", middleware.RequireAdmin(h.updateFeature))
	mux.HandleFunc("DELETE /api/materials/features/{id}", middleware.RequireAdmin(h.deleteFeature))
	mux.HandleFunc("GET /api/materials/features/{id}/references", middleware.RequireAdmin(h.getFeatureReferences))

	// 材料
	mux.HandleFunc("POST /api/materials", middleware.RequireAdmin(h.createMaterial))
	mux.HandleFunc("PUT /api/materials/{id}", middleware.RequireAdmin(h.updateMaterial))
	mux.HandleFunc("DELETE /api/materials/{id}", middleware.RequireAdmin(h.deleteMaterial))
	mux.HandleFunc("GET /api/materials", h.listMaterials)
	mux.HandleFunc("GET /api/materials/{id}", h.getMaterialDetail)

	// 工艺
	mux.HandleFunc("POST /api/materials/{id}/schemes", middleware.RequireAdmin(h.createScheme))
	mux.HandleFunc("PUT /api/materials/schemes/{schemeId}", middleware.RequireAdmin(h.updateScheme))
	mux.HandleFunc("DELETE /api/materials/schemes/{schemeId}", middleware.RequireAdmin(h.deleteScheme))
	mux.HandleFunc("GET /api/materials/schemes/{schemeId}/references", middleware.RequireAdmin(h.getSchemeReferences))
	mux.HandleFunc("PUT /api/materials/schemes/{schemeId}/default", middleware.RequireAdmin(h.setDefaultScheme))

	// * 材料导入导出（ZIP 包）
	h.registerMaterialPackageRoutes(mux)
}

// ! ----- 分类 -----

// ? 保存分类请求结构体
type CreateCategoryRequest struct {
	ParentID  *int                          `json:"parentId"`
	Name      string                        `json:"name"`
	Source    string                        `json:"source"`
	SortOrder int                           `json:"sortOrder"`
	I18n      map[string]model.CategoryI18n `json:"i18n"`
}

// * 创建分类
func (h *MaterialHandler) createCategory(w http.ResponseWriter, r *http.Request) {
	var req CreateCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	c := &model.MaterialCategory{
		ParentID:  req.ParentID,
		Name:      req.Name,
		Source:    req.Source,
		SortOrder: req.SortOrder,
		I18n:      req.I18n,
	}

	err := h.categorySvc.CreateCategory(r.Context(), c)
	if err != nil {
		if errors.Is(err, store.ErrDuplicate) {
			response.Error(w, http.StatusConflict, "slug already exists under this parent")
			return
		}
		slog.Error("failed to create category", "error", err)
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, c)
}

// * 更新分类
func (h *MaterialHandler) updateCategory(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	var req CreateCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	c := &model.MaterialCategory{
		ID:        id,
		ParentID:  req.ParentID,
		Name:      req.Name,
		Source:    req.Source,
		SortOrder: req.SortOrder,
		I18n:      req.I18n,
	}

	err := h.categorySvc.UpdateCategory(r.Context(), c)
	if err != nil {
		if errors.Is(err, store.ErrDuplicate) {
			response.Error(w, http.StatusConflict, "slug already exists under this parent")
			return
		}
		slog.Error("failed to update category", "error", err)
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, c)
}

// * 删除分类
func (h *MaterialHandler) deleteCategory(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	err := h.categorySvc.DeleteCategory(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "category not found")
			return
		}
		// 拦截业务报错
		if strings.Contains(err.Error(), "cannot delete") {
			response.Error(w, http.StatusConflict, err.Error())
			return
		}
		slog.Error("failed to delete category", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// * 获取分类树
func (h *MaterialHandler) getCategoryTree(w http.ResponseWriter, r *http.Request) {
	locale := r.URL.Query().Get("locale")
	withCount, _ := strconv.ParseBool(r.URL.Query().Get("withCount"))

	tree, err := h.categorySvc.GetCategoryTree(r.Context(), locale, withCount)
	if err != nil {
		slog.Error("failed to get category tree", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	response.JSON(w, http.StatusOK, tree)
}

// * 获取分类详情
func (h *MaterialHandler) getCategoryDetail(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	locale := r.URL.Query().Get("locale")

	category, err := h.categorySvc.GetCategoryByID(r.Context(), id, locale)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "category not found")
			return
		}
		slog.Error("failed to get category detail", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}

	response.JSON(w, http.StatusOK, category)
}

// ! ----- 特性 -----

// * 获取特性列表
func (h *MaterialHandler) listFeatures(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	keyword := q.Get("keyword")
	locale := q.Get("locale") // 解析 locale 参数
	page, _ := strconv.Atoi(q.Get("page"))
	size, _ := strconv.Atoi(q.Get("size"))
	sortBy := q.Get("sortBy")
	sortOrder := q.Get("sortOrder")
	withCount, _ := strconv.ParseBool(q.Get("withCount"))

	features, total, err := h.featureSvc.ListFeatures(r.Context(), keyword, locale, page, size, sortBy, sortOrder, withCount)
	if err != nil {
		slog.Error("failed to list features", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}

	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 100
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"data":  features,
		"total": total,
		"page":  page,
		"size":  size,
	})
}

// * 获取特性详情
func (h *MaterialHandler) getFeatureDetail(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	locale := r.URL.Query().Get("locale")

	feature, err := h.featureSvc.GetFeatureByID(r.Context(), id, locale)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "feature not found")
			return
		}
		slog.Error("failed to get feature", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	response.JSON(w, http.StatusOK, feature)
}

// * 创建特性
func (h *MaterialHandler) createFeature(w http.ResponseWriter, r *http.Request) {
	var f model.MaterialFeature
	if err := json.NewDecoder(r.Body).Decode(&f); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if err := h.featureSvc.CreateFeature(r.Context(), &f); err != nil {
		slog.Error("failed to create feature", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	response.JSON(w, http.StatusCreated, f)
}

// * 更新特性
func (h *MaterialHandler) updateFeature(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))

	var f model.MaterialFeature
	if err := json.NewDecoder(r.Body).Decode(&f); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	f.ID = id

	if err := h.featureSvc.UpdateFeature(r.Context(), &f); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "feature not found")
			return
		}
		slog.Error("failed to update feature", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	response.JSON(w, http.StatusOK, f)
}

// * 获取特性引用预检信息
func (h *MaterialHandler) getFeatureReferences(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))

	info, err := h.featureSvc.GetFeatureReferences(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "feature not found")
			return
		}
		slog.Error("failed to get feature references", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	response.JSON(w, http.StatusOK, info)
}

// * 删除特性
func (h *MaterialHandler) deleteFeature(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	if err := h.featureSvc.DeleteFeature(r.Context(), id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "feature not found")
			return
		}
		slog.Error("failed to delete feature", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ! ----- 材料 -----

// ? 创建材料请求结构体
type CreateMaterialRequest struct {
	CategoryID      int                           `json:"categoryId"`
	Name            string                        `json:"name"`
	Brand           *string                       `json:"brand"`
	Source          string                        `json:"source"`
	ThicknessMm     *float64                      `json:"thicknessMm"`
	Characteristics *string                       `json:"characteristics"`
	I18n            map[string]model.MaterialI18n `json:"i18n"`
	FeatureIDs      []int                         `json:"featureIds"`
	Schemes         []CreateSchemeRequest         `json:"schemes"`
}

// * 创建材料
func (h *MaterialHandler) createMaterial(w http.ResponseWriter, r *http.Request) {
	var req CreateMaterialRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	// DTO 转换成 Model
	m := &model.Material{
		CategoryID:      req.CategoryID,
		Name:            req.Name,
		Brand:           req.Brand,
		Source:          req.Source,
		ThicknessMm:     req.ThicknessMm,
		Characteristics: req.Characteristics,
		I18n:            req.I18n,
		FeatureIDs:      req.FeatureIDs,
	}

	for _, sReq := range req.Schemes {
		m.Schemes = append(m.Schemes, model.MaterialScheme{
			SchemeName:  sReq.SchemeName,
			MachineID:   sReq.MachineID,
			ModeID:      sReq.ModeID,
			ProcessType: sReq.ProcessType,
			LaserType:   sReq.LaserType,
			IsDefault:   sReq.IsDefault,
			ParamsList:  sReq.ParamsList,
		})
	}

	err := h.materialSvc.CreateMaterial(r.Context(), m)
	if err != nil {
		slog.Error("failed to create material", "error", err)
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.JSON(w, http.StatusCreated, m)
}

// * 更新材料
func (h *MaterialHandler) updateMaterial(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))

	var req CreateMaterialRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	m := &model.Material{
		ID:              id,
		CategoryID:      req.CategoryID,
		Name:            req.Name,
		Source:          req.Source,
		Brand:           req.Brand,
		ThicknessMm:     req.ThicknessMm,
		Characteristics: req.Characteristics,
		I18n:            req.I18n,
		FeatureIDs:      req.FeatureIDs,
	}

	err := h.materialSvc.UpdateMaterial(r.Context(), m)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "material not found")
			return
		}
		if strings.Contains(err.Error(), "invalid featureId") {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		slog.Error("failed to update material", "error", err)
		response.Error(w, http.StatusInternalServerError, "internale error")
		return
	}

	response.JSON(w, http.StatusOK, m)
}

// * 删除材料
func (h *MaterialHandler) deleteMaterial(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	err := h.materialSvc.DeleteMaterial(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "material not found")
			return
		}
		slog.Error("failed to delete material", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ? 材料列表响应结构体
type ListMaterialsResponse struct {
	Data  []model.Material `json:"data"`
	Total int              `json:"total"`
	Page  int              `json:"page"`
	Size  int              `json:"size"`
}

// * 获取材料列表
func (h *MaterialHandler) listMaterials(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	categoryID, _ := strconv.Atoi(q.Get("categoryId"))
	keyword := q.Get("keyword")
	locale := q.Get("locale")
	page, _ := strconv.Atoi(q.Get("page"))
	size, _ := strconv.Atoi(q.Get("size"))
	sortBy := q.Get("sortBy")
	sortOrder := q.Get("sortOrder")

	materials, total, err := h.materialSvc.ListMaterials(r.Context(), categoryID, keyword, locale, page, size, sortBy, sortOrder)
	if err != nil {
		slog.Error("failed to list materials", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 10
	}

	response.JSON(w, http.StatusOK, ListMaterialsResponse{
		Data:  materials,
		Total: total,
		Page:  page,
		Size:  size,
	})
}

// * 获取材料详情
func (h *MaterialHandler) getMaterialDetail(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	locale := r.URL.Query().Get("locale")

	m, err := h.materialSvc.GetMaterialDetail(r.Context(), id, locale)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "material not found")
			return
		}
		slog.Error("failed to get material", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	response.JSON(w, http.StatusOK, m)
}

// ! ----- 工艺 -----

// ? 创建工艺请求结构体
type CreateSchemeRequest struct {
	SchemeName  *string           `json:"schemeName"`
	MachineID   string            `json:"machineId"`
	ModeID      string            `json:"modeId"`
	ProcessType *string           `json:"processType"`
	LaserType   *string           `json:"laserType"`
	IsDefault   bool              `json:"isDefault"`
	ParamsList  []json.RawMessage `json:"paramsList"`
}

// * 创建工艺
func (h *MaterialHandler) createScheme(w http.ResponseWriter, r *http.Request) {
	mID, _ := strconv.Atoi(r.PathValue("id"))
	var req CreateSchemeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	scheme := &model.MaterialScheme{
		MaterialID:  mID,
		SchemeName:  req.SchemeName,
		MachineID:   req.MachineID,
		ModeID:      req.ModeID,
		ProcessType: req.ProcessType,
		LaserType:   req.LaserType,
		IsDefault:   req.IsDefault,
		ParamsList:  req.ParamsList,
	}
	err := h.materialSvc.CreateScheme(r.Context(), scheme)
	if err != nil {
		slog.Error("failed to create scheme", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	response.JSON(w, http.StatusCreated, scheme)
}

// * 更新工艺
func (h *MaterialHandler) updateScheme(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("schemeId"))
	var req CreateSchemeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	scheme := &model.MaterialScheme{
		ID:          id,
		SchemeName:  req.SchemeName,
		MachineID:   req.MachineID,
		ModeID:      req.ModeID,
		ProcessType: req.ProcessType,
		LaserType:   req.LaserType,
		IsDefault:   req.IsDefault,
		ParamsList:  req.ParamsList,
	}

	err := h.materialSvc.UpdateScheme(r.Context(), scheme)
	if err != nil {
		slog.Error("failed to update scheme", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	response.JSON(w, http.StatusOK, scheme)
}

// * 删除工艺
func (h *MaterialHandler) deleteScheme(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("schemeId"))
	err := h.materialSvc.DeleteScheme(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "scheme not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// * 获取工艺方案引用预检信息
func (h *MaterialHandler) getSchemeReferences(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("schemeId"))

	info, err := h.materialSvc.GetSchemeReferences(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "scheme not found")
			return
		}
		slog.Error("failed to get scheme references", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	response.JSON(w, http.StatusOK, info)
}

// * 设置默认工艺
func (h *MaterialHandler) setDefaultScheme(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("schemeId"))
	err := h.materialSvc.SetDefaultScheme(r.Context(), id)
	if err != nil {
		slog.Error("failed to set default scheme", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusOK)
}
