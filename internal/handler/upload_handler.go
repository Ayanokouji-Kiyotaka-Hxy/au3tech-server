package handler

import (
	"fmt"
	"goserver/internal/middleware"
	"goserver/pkg/response"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

type UploadHandler struct{}

func NewUploadHandler() *UploadHandler {
	return &UploadHandler{}
}

func (h *UploadHandler) RegisterPublic(mux *http.ServeMux) {
}

func (h *UploadHandler) RegisterAdmin(mux *http.ServeMux) {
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

	// 安全校验
	ext := strings.ToLower(filepath.Ext(header.Filename))
	allowedExt := map[string]bool{
		".svg":  true,
		".png":  true,
		".jpg":  true,
		".jpeg": true,
		".webp": true,
	}
	if !allowedExt[ext] {
		response.Error(w, http.StatusBadRequest, "unsupported file type")
		return
	}

	// 生成唯一新文件名
	newFileName := uuid.NewString() + ext

	// 确保 uploads 目录存在
	uploadDir := "./uploads"
	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		slog.Error("failed to create upload directory", "error", err)
		response.Error(w, http.StatusInternalServerError, "interval error")
		return
	}

	// 创建文件
	dstPath := filepath.Join(uploadDir, newFileName)
	dst, err := os.Create(dstPath)
	if err != nil {
		slog.Error("failed to create destination file", "error", err)
		response.Error(w, http.StatusInternalServerError, "interval error")
		return
	}
	defer dst.Close()

	// 将上传文件内容拷贝到目标文件
	if _, err := io.Copy(dst, file); err != nil {
		slog.Error("failed to save file", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}

	// 返回文件的访问 URL
	fileURL := fmt.Sprintf("/uploads/%s", newFileName)

	response.JSON(w, http.StatusOK, map[string]string{
		"message": "upload success",
		"url":     fileURL,
	})

}
