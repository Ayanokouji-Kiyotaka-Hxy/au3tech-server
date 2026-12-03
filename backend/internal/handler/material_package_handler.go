package handler

import (
	"io"
	"net/http"
	"strconv"

	"goserver/internal/middleware"
	"goserver/internal/service"
)

// ! ----- 材料导入导出（ZIP 包）-----
//#region

// * 导出材料包（ZIP）
func (h *MaterialHandler) exportMaterialPackage(w http.ResponseWriter, r *http.Request) {
	q := parsePackageExportQuery(r)

	categoryID, _ := strconv.Atoi(q.Extra["categoryId"])

	query := service.MaterialExportQuery{
		Scope:      q.Scope,
		IDs:        q.IDs,
		Page:       q.Page,
		Size:       q.Size,
		CategoryID: categoryID,
		Keyword:    q.Extra["keyword"],
		Locale:     q.Extra["locale"],
		SortBy:     q.Extra["sortBy"],
		SortOrder:  q.Extra["sortOrder"],
		Fields:     q.Fields,
	}

	// 先预检（收集材料、校验上限），失败时返回 JSON 错误而不是损坏的 ZIP
	plan, err := h.materialSvc.PrepareMaterialExport(r.Context(), query)
	if err != nil {
		writePackageError(w, err)
		return
	}

	writePackageExport(w, packageExportFilename("materials"), func(w io.Writer) error {
		return h.materialSvc.WriteMaterialPackage(r.Context(), plan, w)
	})
}

// * 导入预览（不写库）
func (h *MaterialHandler) previewMaterialPackage(w http.ResponseWriter, r *http.Request) {
	data, ok := readPackageUpload(w, r)
	if !ok {
		writeJSONPreview(w, nil, errPackageUploadRequired)
		return
	}

	preview, err := h.materialSvc.PreviewMaterialImport(r.Context(), data)
	writeJSONPreview(w, preview, err)
}

// * 导入提交（整批事务）
func (h *MaterialHandler) importMaterialPackage(w http.ResponseWriter, r *http.Request) {
	data, ok := readPackageUpload(w, r)
	if !ok {
		writeJSONResult(w, nil, errPackageUploadRequired)
		return
	}

	result, err := h.materialSvc.ImportMaterials(r.Context(), data)
	writeJSONResult(w, result, err)
}

// * 下载导入模板（示例 ZIP 包）
func (h *MaterialHandler) downloadMaterialImportTemplate(w http.ResponseWriter, r *http.Request) {
	writePackageTemplate(w, packageTemplateFilename("materials"), service.BuildMaterialImportTemplate)
}

//#endregion

// ! ----- 路由注册补充 -----

// registerMaterialPackageRoutes 注册材料导入导出路由
func (h *MaterialHandler) registerMaterialPackageRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/materials/export", middleware.RequireAdmin(h.exportMaterialPackage))
	mux.HandleFunc("POST /api/materials/import/preview", middleware.RequireAdmin(h.previewMaterialPackage))
	mux.HandleFunc("POST /api/materials/import", middleware.RequireAdmin(h.importMaterialPackage))
	mux.HandleFunc("GET /api/materials/import/template", middleware.RequireAdmin(h.downloadMaterialImportTemplate))
}
