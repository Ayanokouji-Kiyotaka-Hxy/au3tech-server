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
	mux.HandleFunc("GET /api/materials/features", h.listFeatures)
	mux.HandleFunc("GET /api/materials/categories/tree", h.getCategoryTree)
	mux.HandleFunc("POST /api/materials", h.createMaterial)
	mux.HandleFunc("GET /api/materials", h.listMaterials)
	mux.HandleFunc("GET /api/materials/{id}", h.getMaterialDetail)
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

// ? 创建工艺请求结构体
type CreateSchemeRequest struct {
	SchemeName  *string `json:"schemeName"`
	MachineID   string  `json:"machineId"`
	ModeID      string  `json:"modeId"`
	ProcessType *string `json:"processType"`
	LaserType   *string `json:"laserType"`
	IsDefault   bool    `json:"isDefault"`
	ParamsJson  string  `json:"paramsJson"`
}

// ? 创建材料请求结构体
type CreateMaterialRequest struct {
	CategoryID      int                   `json:"categoryId"`
	Name            string                `json:"name"`
	Brand           *string               `json:"brand"`
	ThicknessMm     *float64              `json:"thicknessMm"`
	Characteristics *string               `json:"characteristics"`
	I18n            map[string]string     `json:"i18n"`
	FeatureIDs      []int                 `json:"featureIds"`
	Schemes         []CreateSchemeRequest `json:"schemes"`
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
			ParamsJSON:  sReq.ParamsJson,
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

	materials, total, err := h.materialSvc.ListMaterials(r.Context(), categoryID, keyword, locale, page, size)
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
