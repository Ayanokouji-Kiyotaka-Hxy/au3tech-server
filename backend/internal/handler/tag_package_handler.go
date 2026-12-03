package handler

import (
	"io"
	"net/http"

	"goserver/internal/middleware"
	"goserver/internal/service"
)

// ! ----- 素材标签导入导出（ZIP 包）-----
//#region

// * 导出标签包（ZIP）
func (h *AssetHandler) exportTagPackage(w http.ResponseWriter, r *http.Request) {
	q := parsePackageExportQuery(r)

	query := service.TagExportQuery{
		Scope:   q.Scope,
		IDs:     q.IDs,
		Page:    q.Page,
		Size:    q.Size,
		Keyword: q.Extra["keyword"],
		Fields:  q.Fields,
	}

	// 先预检（收集标签、校验上限），失败时返回 JSON 错误而不是损坏的 ZIP
	plan, err := h.svc.PrepareTagExport(r.Context(), query)
	if err != nil {
		writePackageError(w, err)
		return
	}

	writePackageExport(w, packageExportFilename("tags"), func(w io.Writer) error {
		return h.svc.WriteTagPackage(r.Context(), plan, w)
	})
}

// * 导入预览（不写库）
func (h *AssetHandler) previewTagPackage(w http.ResponseWriter, r *http.Request) {
	data, ok := readPackageUpload(w, r)
	if !ok {
		writeJSONPreview(w, nil, errPackageUploadRequired)
		return
	}

	preview, err := h.svc.PreviewTagImport(r.Context(), data)
	writeJSONPreview(w, preview, err)
}

// * 导入提交（整批事务）
func (h *AssetHandler) importTagPackage(w http.ResponseWriter, r *http.Request) {
	data, ok := readPackageUpload(w, r)
	if !ok {
		writeJSONResult(w, nil, errPackageUploadRequired)
		return
	}

	result, err := h.svc.ImportTags(r.Context(), data)
	writeJSONResult(w, result, err)
}

// * 下载导入模板（示例 ZIP 包）
func (h *AssetHandler) downloadTagImportTemplate(w http.ResponseWriter, r *http.Request) {
	writePackageTemplate(w, packageTemplateFilename("tags"), service.BuildTagImportTemplate)
}

//#endregion

// ! ----- 路由注册补充 -----

// registerTagPackageRoutes 注册标签导入导出路由
func (h *AssetHandler) registerTagPackageRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/assets/tags/export", middleware.RequireAdmin(h.exportTagPackage))
	mux.HandleFunc("POST /api/assets/tags/import/preview", middleware.RequireAdmin(h.previewTagPackage))
	mux.HandleFunc("POST /api/assets/tags/import", middleware.RequireAdmin(h.importTagPackage))
	mux.HandleFunc("GET /api/assets/tags/import/template", middleware.RequireAdmin(h.downloadTagImportTemplate))
}
