package handler

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"goserver/pkg/response"
)

// ! ----- 导入导出包通用辅助 -----
//#region

// maxPackageUploadSize 导入包上传大小上限
const maxPackageUploadSize = 200 * 1024 * 1024

// errPackageUploadRequired 未上传导入包
var errPackageUploadRequired = errors.New("请上传 ZIP 导入包")

// packageExportQuery 导出查询参数
type packageExportQuery struct {
	Scope  string
	IDs    []int
	Page   int
	Size   int
	Fields []string
	// Extra 其它筛选参数（keyword/type/categoryId 等）
	Extra map[string]string
}

// parsePackageExportQuery 解析导出查询参数
func parsePackageExportQuery(r *http.Request) packageExportQuery {
	q := r.URL.Query()

	scope := q.Get("scope")
	if scope == "" {
		scope = "all"
	}

	page, _ := strconv.Atoi(q.Get("page"))
	size, _ := strconv.Atoi(q.Get("size"))

	var ids []int
	for _, part := range strings.Split(q.Get("ids"), ",") {
		if id, err := strconv.Atoi(strings.TrimSpace(part)); err == nil && id > 0 {
			ids = append(ids, id)
		}
	}

	var fields []string
	for _, part := range strings.Split(q.Get("fields"), ",") {
		if f := strings.TrimSpace(part); f != "" {
			fields = append(fields, f)
		}
	}

	extra := map[string]string{}
	for key := range q {
		switch key {
		case "scope", "ids", "page", "size", "fields":
			continue
		}
		if v := strings.TrimSpace(q.Get(key)); v != "" {
			extra[key] = v
		}
	}

	return packageExportQuery{
		Scope:  scope,
		IDs:    ids,
		Page:   page,
		Size:   size,
		Fields: fields,
		Extra:  extra,
	}
}

// writePackageExport 输出 ZIP 包
func writePackageExport(w http.ResponseWriter, filename string, write func(io.Writer) error) {
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	w.WriteHeader(http.StatusOK)
	if err := write(w); err != nil {
		slog.Error("failed to write package", "error", err)
	}
}

// readPackageUpload 读取上传的导入包
func readPackageUpload(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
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

// packageFormBool 读取表单中的布尔参数
func packageFormBool(r *http.Request, key string) bool {
	switch strings.ToLower(strings.TrimSpace(r.FormValue(key))) {
	case "true", "1", "yes", "on":
		return true
	}
	return false
}

// writePackageTemplate 输出示例包
func writePackageTemplate(w http.ResponseWriter, filename string, build func() ([]byte, error)) {
	data, err := build()
	if err != nil {
		slog.Error("failed to build package template", "error", err)
		response.Error(w, http.StatusInternalServerError, "生成模板失败")
		return
	}

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(data); err != nil {
		slog.Error("failed to write package template", "error", err)
	}
}

// writePackageError 输出包处理错误
func writePackageError(w http.ResponseWriter, err error) {
	response.Error(w, http.StatusBadRequest, err.Error())
}

// writeJSONPreview 输出导入预览结果
func writeJSONPreview(w http.ResponseWriter, preview any, err error) {
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, preview)
}

// writeJSONResult 输出导入结果
func writeJSONResult(w http.ResponseWriter, result any, err error) {
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, result)
}

// packageExportFilename 生成带时间戳的导出包文件名
func packageExportFilename(prefix string) string {
	return prefix + "_export_" + time.Now().Format("20060102_150405") + ".zip"
}

// packageTemplateFilename 生成导入模板文件名
func packageTemplateFilename(prefix string) string {
	return prefix + "_import_template.zip"
}

//#endregion