package handler

import (
	"goserver/internal/middleware"
	"goserver/pkg/imagestore"
	"goserver/pkg/response"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"
)

type UploadHandler struct{}

func NewUploadHandler() *UploadHandler {
	return &UploadHandler{}
}

func (h *UploadHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/admin/upload", middleware.RequireAdmin(h.uploadFile))
}

func (h *UploadHandler) uploadFile(w http.ResponseWriter, r *http.Request) {
	// 限制请求体大小 10M
	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)

	// 解析 multiple 表单
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		response.Error(w, http.StatusBadRequest, "file too large or invalid form data")
		return
	}

	// 获取文件句柄
	file, header, err := r.FormFile("file")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "missing 'file' field in form-data")
		return
	}
	defer file.Close()

	// 扩展名决定处理方式（SVG 原样、位图统一转 webp），与导入包内的图片处理保持一致
	ext := strings.ToLower(filepath.Ext(header.Filename))
	switch ext {
	case ".svg", ".png", ".jpg", ".jpeg", ".webp":
	default:
		response.Error(w, http.StatusBadRequest, "unsupported file type")
		return
	}

	url, err := imagestore.Save(file, header.Filename)
	if err != nil {
		if err == imagestore.ErrUnsupportedImage {
			response.Error(w, http.StatusBadRequest, "unsupported file type")
			return
		}
		if err == imagestore.ErrImageTooLarge {
			response.Error(w, http.StatusBadRequest, "image dimensions too large")
			return
		}
		slog.Error("save uploaded file error", "error", err)
		response.Error(w, http.StatusInternalServerError, "failed to save file")
		return
	}

	response.JSON(w, http.StatusOK, map[string]string{"url": url})
}
