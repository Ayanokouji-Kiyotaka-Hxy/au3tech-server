// Package imagestore 负责素材图片的落盘与读取。
//
// 落盘规则与后台单文件上传接口保持一致：
//   - SVG 原样保存为 .svg
//   - 位图（png/jpg/jpeg/webp）统一转码为 .webp（有损，质量 80）
//
// 读取规则用于导入导出打包：
//   - /uploads/xxx 走本地磁盘
//   - http(s):// 走远程下载
package imagestore

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/deepteams/webp"
	"github.com/google/uuid"
)

// UploadDir 上传文件存放目录（与后台服务的工作目录相对）
const UploadDir = "./uploads"

// maxPixel 单张图片最大像素数，防止超大图 OOM
const maxPixel = 5000 * 5000

// maxImageSize 单张图片最大字节数
const maxImageSize = 20 << 20 // 20MB

// remoteTimeout 远程图片下载超时
const remoteTimeout = 30 * time.Second

// ErrUnsupportedImage 不支持的图片格式
var ErrUnsupportedImage = errors.New("unsupported image type")

// ErrImageTooLarge 图片像素超出限制
var ErrImageTooLarge = errors.New("image dimensions too large")

// Save 读取图片内容并落盘，返回可访问的 URL。
// filename 仅用于判断原始格式（取扩展名），落盘文件名统一用 UUID。
func Save(r io.Reader, filename string) (string, error) {
	if err := os.MkdirAll(UploadDir, os.ModePerm); err != nil {
		return "", err
	}

	switch strings.ToLower(filepath.Ext(filename)) {
	case ".svg":
		return saveAsSVG(r)
	case ".png", ".jpg", ".jpeg", ".webp":
		return saveAsWebP(r)
	default:
		return "", ErrUnsupportedImage
	}
}

// saveAsSVG SVG 原样保存
func saveAsSVG(r io.Reader) (string, error) {
	name := uuid.NewString() + ".svg"
	dstPath := filepath.Join(UploadDir, name)

	dst, err := os.Create(dstPath)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, r); err != nil {
		_ = os.Remove(dstPath)
		return "", err
	}
	return "/uploads/" + name, nil
}

// saveAsWebP 位图统一转码为 webp
func saveAsWebP(r io.Reader) (string, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxImageSize))
	if err != nil {
		return "", err
	}

	// DecodeConfig 做尺寸预检，防止超大图 OOM
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("invalid image file: %w", err)
	}
	if cfg.Width*cfg.Height > maxPixel {
		return "", ErrImageTooLarge
	}

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("invalid image file: %w", err)
	}

	name := uuid.NewString() + ".webp"
	dstPath := filepath.Join(UploadDir, name)

	dst, err := os.Create(dstPath)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	opts := &webp.EncoderOptions{Lossless: false, Quality: 80, Method: 4}
	if err := webp.Encode(dst, img, opts); err != nil {
		_ = os.Remove(dstPath)
		return "", err
	}
	return "/uploads/" + name, nil
}

// Remove 删除上传目录中的文件（用于导入失败时的补偿清理）
func Remove(fileURL string) {
	if fileURL == "" {
		return
	}
	if !strings.HasPrefix(fileURL, "/uploads/") && !strings.HasPrefix(fileURL, "./uploads/") {
		return
	}
	name := path.Base(strings.TrimPrefix(fileURL, "./"))
	if name == "" || name == "." || name == "/" {
		return
	}
	if err := os.Remove(filepath.Join(UploadDir, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
		slog.Warn("failed to remove uploaded file", "path", name, "error", err)
	}
}

// Read 读取图片内容，返回图片字节与文件名（不含目录）。
//   - /uploads/xxx 读本地磁盘
//   - http(s):// 远程下载
//   - 其它路径按本地文件读取
func Read(fileURL string) ([]byte, string, error) {
	if fileURL == "" {
		return nil, "", errors.New("empty image url")
	}

	// 本站上传目录
	if strings.HasPrefix(fileURL, "/uploads/") || strings.HasPrefix(fileURL, "./uploads/") {
		name := path.Base(strings.TrimPrefix(fileURL, "./"))
		if name == "" || name == "." || name == "/" {
			return nil, "", errors.New("invalid image url")
		}
		data, err := os.ReadFile(filepath.Join(UploadDir, name))
		if err != nil {
			return nil, "", err
		}
		return data, name, nil
	}

	// 远程地址
	if strings.HasPrefix(fileURL, "http://") || strings.HasPrefix(fileURL, "https://") {
		return readRemote(fileURL)
	}

	// 其它本地路径
	data, err := os.ReadFile(fileURL)
	if err != nil {
		return nil, "", err
	}
	return data, filepath.Base(fileURL), nil
}

// readRemote 下载远程图片
func readRemote(fileURL string) ([]byte, string, error) {
	u, err := url.Parse(fileURL)
	if err != nil {
		return nil, "", err
	}

	client := &http.Client{Timeout: remoteTimeout}
	resp, err := client.Get(u.String())
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", fmt.Errorf("remote image responded %d", resp.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxImageSize))
	if err != nil {
		return nil, "", err
	}

	name := path.Base(u.Path)
	if name == "" || name == "/" || name == "." {
		name = "image"
	}
	return data, name, nil
}
