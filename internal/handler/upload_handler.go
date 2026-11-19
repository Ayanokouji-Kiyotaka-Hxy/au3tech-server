package handler

import (
	"goserver/internal/middleware"
	"goserver/pkg/response"
	"image"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/deepteams/webp"
	"github.com/google/uuid"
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

	// 安全校验
	ext := strings.ToLower(filepath.Ext(header.Filename))
	uploadDir := "./uploads"
	_ = os.Mkdir(uploadDir, os.ModePerm)

	// * 处理 SVG

	if ext == ".svg" {
		newFileName := uuid.NewString() + ".svg"
		dstPath := filepath.Join(uploadDir, newFileName)
		dst, _ := os.Create(dstPath)
		defer dst.Close()

		if _, err := dst.ReadFrom(file); err != nil {
			slog.Error("save svg error", "error", err)
			_ = os.Remove(dstPath) // 清理半截文件
			response.Error(w, http.StatusInternalServerError, "failed to save svg")
			return
		}

		response.JSON(w, http.StatusOK, map[string]string{"url": "/uploads/" + newFileName})
		return
	}

	// * 处理位图 (统一 WebP)

	allowedImage := map[string]bool{".png": true, ".jpg": true, ".jpeg": true, ".webp": true}
	if !allowedImage[ext] {
		response.Error(w, http.StatusBadRequest, "unsupported file type")
		return
	}

	// DecodeConfig 做尺寸预检，防止超大图 OOM
	cfg, _, err := image.DecodeConfig(file)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid image file")
		return
	}
	const maxPixels = 5000 * 5000
	if cfg.Width*cfg.Height > maxPixels {
		response.Error(w, http.StatusBadRequest, "image dimensions too large")
		return
	}
	if _, err := file.Seek(0, 0); err != nil { // 重置读取位置，供正式 Decode
		response.Error(w, http.StatusInternalServerError, "failed to read image")
		return
	}

	// 解码图片
	img, _, err := image.Decode(file)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid image file")
		return
	}

	// 统一命名 .webp
	newFileName := uuid.NewString() + ".webp"
	dstPath := filepath.Join(uploadDir, newFileName)

	// 创建目标文件
	dst, err := os.Create(dstPath)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to create file")
		return
	}
	defer dst.Close()

	// 有损压缩，质量 80，Method 4（速度与压缩率的平衡点）
	encodeOpts := &webp.EncoderOptions{
		Lossless: false,
		Quality:  80,
		Method:   4,
	}
	// 编码为 WebP
	if err := webp.Encode(dst, img, encodeOpts); err != nil {
		slog.Error("webp encode error", "error", err)
		_ = os.Remove(dstPath) // 清理半截文件
		response.Error(w, http.StatusInternalServerError, "failed to convert to webp")
		return
	}

	response.JSON(w, http.StatusOK, map[string]string{
		"url": "/uploads/" + newFileName,
	})
}
