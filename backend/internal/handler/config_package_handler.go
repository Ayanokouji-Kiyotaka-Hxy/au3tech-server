package handler

import (
	"io"
	"net/http"
	"strings"

	"goserver/internal/middleware"
	"goserver/internal/service"
)

// ! ----- 机型配置导入导出（ZIP 包）-----
//#region

// * 导出机型配置包（ZIP）
func (h *ConfigHandler) exportConfigPackage(w http.ResponseWriter, r *http.Request) {
	q := parsePackageExportQuery(r)

	var machineIDs []string
	if raw := q.Extra["machineIds"]; raw != "" {
		for _, part := range strings.Split(raw, ",") {
			if id := strings.TrimSpace(part); id != "" {
				machineIDs = append(machineIDs, id)
			}
		}
	}

	query := service.ConfigExportQuery{
		Scope:      q.Scope,
		MachineIDs: machineIDs,
		Page:       q.Page,
		Size:       q.Size,
		Fields:     q.Fields,
	}

	// 先预检（收集配置、校验上限），失败时返回 JSON 错误而不是损坏的 ZIP
	plan, err := h.svc.PrepareConfigExport(r.Context(), query)
	if err != nil {
		writePackageError(w, err)
		return
	}

	writePackageExport(w, packageExportFilename("configs"), func(w io.Writer) error {
		return h.svc.WriteConfigPackage(r.Context(), plan, w)
	})
}

// * 导入预览（不写库）
func (h *ConfigHandler) previewConfigPackage(w http.ResponseWriter, r *http.Request) {
	data, ok := readPackageUpload(w, r)
	if !ok {
		writeJSONPreview(w, nil, errPackageUploadRequired)
		return
	}

	preview, err := h.svc.PreviewConfigImport(r.Context(), data)
	writeJSONPreview(w, preview, err)
}

// * 导入提交（整批事务）
func (h *ConfigHandler) importConfigPackage(w http.ResponseWriter, r *http.Request) {
	data, ok := readPackageUpload(w, r)
	if !ok {
		writeJSONResult(w, nil, errPackageUploadRequired)
		return
	}

	result, err := h.svc.ImportConfigs(r.Context(), data)
	writeJSONResult(w, result, err)
}

// * 下载导入模板（示例 ZIP 包）
func (h *ConfigHandler) downloadConfigImportTemplate(w http.ResponseWriter, r *http.Request) {
	writePackageTemplate(w, packageTemplateFilename("configs"), service.BuildConfigImportTemplate)
}

//#endregion

// ! ----- 路由注册补充 -----

// registerConfigPackageRoutes 注册机型配置导入导出路由
func (h *ConfigHandler) registerConfigPackageRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/configs/export", middleware.RequireAdmin(h.exportConfigPackage))
	mux.HandleFunc("POST /api/configs/import/preview", middleware.RequireAdmin(h.previewConfigPackage))
	mux.HandleFunc("POST /api/configs/import", middleware.RequireAdmin(h.importConfigPackage))
	mux.HandleFunc("GET /api/configs/import/template", middleware.RequireAdmin(h.downloadConfigImportTemplate))
}
