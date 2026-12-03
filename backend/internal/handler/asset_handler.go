package handler

import (
	"encoding/json"
	"errors"
	"goserver/internal/middleware"
	"goserver/internal/model"
	"goserver/internal/service"
	"goserver/internal/store"
	"goserver/pkg/response"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type AssetHandler struct {
	svc *service.AssetService
}

func NewAssetHandler(svc *service.AssetService) *AssetHandler {
	return &AssetHandler{svc: svc}
}

// 注册路由
func (h *AssetHandler) Register(mux *http.ServeMux) {
	// * 标签
	mux.HandleFunc("GET /api/assets/tags", h.listTags)
	mux.HandleFunc("GET /api/assets/tags/{id}", h.getTagByID)
	mux.HandleFunc("POST /api/assets/tags", middleware.RequireAdmin(h.createTag))
	mux.HandleFunc("DELETE /api/assets/tags/{id}", middleware.RequireAdmin(h.deleteTag))
	mux.HandleFunc("PUT /api/assets/tags/{id}", middleware.RequireAdmin(h.updateTag))
	mux.HandleFunc("GET /api/assets/tags/{id}/references", middleware.RequireAdmin(h.getTagReferences))

	// * 素材
	mux.HandleFunc("GET /api/assets", h.listAssets)
	mux.HandleFunc("GET /api/assets/export", middleware.RequireAdmin(h.exportAssetPackage))
	mux.HandleFunc("POST /api/assets/import/preview", middleware.RequireAdmin(h.previewAssetPackage))
	mux.HandleFunc("POST /api/assets/import", middleware.RequireAdmin(h.importAssetPackage))
	mux.HandleFunc("GET /api/assets/import/template", middleware.RequireAdmin(h.downloadAssetImportTemplate))
	mux.HandleFunc("GET /api/assets/{id}", h.getAssetByID)
	mux.HandleFunc("POST /api/assets", middleware.RequireAdmin(h.createAsset))
	mux.HandleFunc("DELETE /api/assets/{id}", middleware.RequireAdmin(h.deleteAsset))
	mux.HandleFunc("PUT /api/assets/{id}", middleware.RequireAdmin(h.updateAsset))
}

// ! ----- 标签 handler -----

// * 创建标签
func (h *AssetHandler) createTag(w http.ResponseWriter, r *http.Request) {
	var req model.AssetTag
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	tag, err := h.svc.CreateTag(r.Context(), &req)
	if err != nil {
		if errors.Is(err, store.ErrDuplicate) {
			response.Error(w, http.StatusConflict, "tag name already exists in this mode")
			return
		}
		slog.Error("failed to create tag", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}
	response.JSON(w, http.StatusCreated, tag)
}

// * 获取标签列表
func (h *AssetHandler) listTags(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	locale := q.Get("locale")
	keyword := q.Get("keyword")
	withCount, _ := strconv.ParseBool(q.Get("withCount"))

	tags, err := h.svc.ListTags(r.Context(), locale, keyword, withCount)
	if err != nil {
		slog.Error("failed to list tags", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	response.JSON(w, http.StatusOK, tags)
}

// * 获取标签详情
func (h *AssetHandler) getTagByID(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	locale := r.URL.Query().Get("locale")

	tag, err := h.svc.GetTagByID(r.Context(), id, locale)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "tag not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	response.JSON(w, http.StatusOK, tag)
}

// * 获取标签引用预检信息
func (h *AssetHandler) getTagReferences(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}

	info, err := h.svc.GetTagReferences(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "tag not found")
			return
		}
		slog.Error("failed to get tag references", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}

	response.JSON(w, http.StatusOK, info)
}

// * 删除标签
func (h *AssetHandler) deleteTag(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}

	err = h.svc.DeleteTag(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "tag not found")
			return
		}
		slog.Error("failed to delete tag", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// * 更新标签
func (h *AssetHandler) updateTag(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	var req model.AssetTag
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	req.ID = id // 以路径上的 id 为准

	tag, err := h.svc.UpdateTag(r.Context(), &req)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "tag not found")
			return
		}
		if errors.Is(err, store.ErrDuplicate) {
			response.Error(w, http.StatusConflict, "tag name already exists")
			return
		}
		slog.Error("failed to update tag", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	response.JSON(w, http.StatusOK, tag)
}

// ! ----- 素材 handler -----

// * 创建素材
func (h *AssetHandler) createAsset(w http.ResponseWriter, r *http.Request) {
	var req model.DesignAsset
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if req.Name == "" || req.FileURL == "" {
		response.Error(w, http.StatusUnprocessableEntity, "name and fileUrl are required")
		return
	}

	a, err := h.svc.CreateAsset(r.Context(), &req)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusBadRequest, "tags does not exist")
			return
		}
		if errors.Is(err, store.ErrDuplicate) {
			response.Error(w, http.StatusConflict, "file url already recorded")
			return
		}
		slog.Error("failed to create asset", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	response.JSON(w, http.StatusCreated, a)
}

// ? 获取素材列表响应结构体
type ListAssetsResponse struct {
	Data  []model.DesignAsset `json:"data"`
	Total int                 `json:"total"`
	Page  int                 `json:"page"`
	Size  int                 `json:"size"`
}

// * 列出资源列表
func (h *AssetHandler) listAssets(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	// 解析 tagIds = 1,2,3
	var tagIDs []int
	tagIDsStr := q.Get("tagIds")
	if tagIDsStr != "" {
		parts := strings.Split(tagIDsStr, ",")
		for _, p := range parts {
			id, err := strconv.Atoi(strings.TrimSpace(p))
			if err == nil {
				tagIDs = append(tagIDs, id)
			}
		}
	}

	assetType := q.Get("type")
	keyword := q.Get("keyword")
	page, _ := strconv.Atoi(q.Get("page"))
	size, _ := strconv.Atoi(q.Get("size"))

	locale := q.Get("locale")
	tagMatch := q.Get("tagMatch")
	searchFields := q.Get("searchFields")
	sortBy := q.Get("sortBy")
	sortOrder := q.Get("sortOrder")

	assets, total, err := h.svc.ListAssets(r.Context(), tagIDs, assetType, keyword, locale, tagMatch, searchFields, page, size, sortBy, sortOrder)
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

	response.JSON(
		w,
		http.StatusOK,
		ListAssetsResponse{
			Data:  assets,
			Total: total,
			Page:  page,
			Size:  size,
		},
	)
}

// * 获取素材详情
func (h *AssetHandler) getAssetByID(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	locale := r.URL.Query().Get("locale")

	asset, err := h.svc.GetAssetByID(r.Context(), id, locale)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "asset not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	response.JSON(w, http.StatusOK, asset)
}

// * 删除素材
func (h *AssetHandler) deleteAsset(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	err := h.svc.DeleteAsset(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "asset not found")
			return
		}
		slog.Error("failed to delete asset", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// * 更新素材
func (h *AssetHandler) updateAsset(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))

	var req model.DesignAsset
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	req.ID = id // 以路径上的 id 为准

	err := h.svc.UpdateAsset(r.Context(), &req)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "asset not found")
			return
		}
		if strings.Contains(err.Error(), "tags do not exist") {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		slog.Error("failed to update asset", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}

	// 返回更新后的对象
	response.JSON(w, http.StatusOK, req)
}

// ! ----- 素材导入导出（ZIP 包）-----
//#region

// maxPackageUploadSize 导入包上传大小上限
const maxPackageUploadSize = 200 * 1024 * 1024

// * 导出素材包（ZIP）
func (h *AssetHandler) exportAssetPackage(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	scope := q.Get("scope")
	if scope == "" {
		scope = "all"
	}

	page, _ := strconv.Atoi(q.Get("page"))
	size, _ := strconv.Atoi(q.Get("size"))

	var ids []int
	if raw := q.Get("ids"); raw != "" {
		for _, part := range strings.Split(raw, ",") {
			if id, err := strconv.Atoi(strings.TrimSpace(part)); err == nil && id > 0 {
				ids = append(ids, id)
			}
		}
	}

	var tagIDs []int
	if raw := q.Get("tagIds"); raw != "" {
		for _, part := range strings.Split(raw, ",") {
			if id, err := strconv.Atoi(strings.TrimSpace(part)); err == nil && id > 0 {
				tagIDs = append(tagIDs, id)
			}
		}
	}

	var fields []string
	if raw := q.Get("fields"); raw != "" {
		for _, part := range strings.Split(raw, ",") {
			if f := strings.TrimSpace(part); f != "" {
				fields = append(fields, f)
			}
		}
	}

	query := service.AssetExportQuery{
		Scope:        scope,
		IDs:          ids,
		Page:         page,
		Size:         size,
		Keyword:      q.Get("keyword"),
		Type:         q.Get("type"),
		TagIDs:       tagIDs,
		TagMatch:     q.Get("tagMatch"),
		SearchFields: q.Get("searchFields"),
		Locale:       q.Get("locale"),
		SortBy:       q.Get("sortBy"),
		SortOrder:    q.Get("sortOrder"),
		Fields:       fields,
	}

	filename := "assets_export_" + time.Now().Format("20060102_150405") + ".zip"

	// 先预检（收集素材、校验上限），失败时返回 JSON 错误而不是损坏的 ZIP
	plan, err := h.svc.PrepareAssetExport(r.Context(), query)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	w.WriteHeader(http.StatusOK)

	if err := h.svc.WriteAssetPackage(r.Context(), plan, w); err != nil {
		slog.Error("failed to write asset package", "error", err)
	}
}

// * 读取上传的导入包
func readAssetPackageFile(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, maxPackageUploadSize)

	if err := r.ParseMultipartForm(maxPackageUploadSize); err != nil {
		return nil, false
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		return nil, false
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil || len(data) == 0 {
		return nil, false
	}
	return data, true
}

// * 导入预览（不写库）
func (h *AssetHandler) previewAssetPackage(w http.ResponseWriter, r *http.Request) {
	data, ok := readAssetPackageFile(w, r)
	if !ok {
		response.Error(w, http.StatusBadRequest, "请上传 ZIP 导入包")
		return
	}

	autoCreateTags := r.FormValue("autoCreateTags") == "true" || r.FormValue("autoCreateTags") == "1"

	preview, err := h.svc.PreviewAssetImport(r.Context(), data, autoCreateTags)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, preview)
}

// * 导入提交（整批事务）
func (h *AssetHandler) importAssetPackage(w http.ResponseWriter, r *http.Request) {
	data, ok := readAssetPackageFile(w, r)
	if !ok {
		response.Error(w, http.StatusBadRequest, "请上传 ZIP 导入包")
		return
	}

	autoCreateTags := r.FormValue("autoCreateTags") == "true" || r.FormValue("autoCreateTags") == "1"

	result, err := h.svc.ImportAssets(r.Context(), data, autoCreateTags)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, result)
}

// * 下载导入模板（示例 ZIP 包）
func (h *AssetHandler) downloadAssetImportTemplate(w http.ResponseWriter, r *http.Request) {
	data, err := service.BuildAssetImportTemplate()
	if err != nil {
		slog.Error("failed to build asset import template", "error", err)
		response.Error(w, http.StatusInternalServerError, "生成模板失败")
		return
	}

	filename := "assets_import_template.zip"
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(data); err != nil {
		slog.Error("failed to write asset import template", "error", err)
	}
}

//#endregion
