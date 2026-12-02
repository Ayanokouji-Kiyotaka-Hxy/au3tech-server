package service

import (
	"context"
	"errors"
	"goserver/internal/model"
	"goserver/internal/store"
	"image"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/deepteams/webp"
	"github.com/disintegration/imaging"
	"github.com/go-sql-driver/mysql"
)

type AssetService struct {
	store store.AssetStore
}

func NewAssetService(s store.AssetStore) *AssetService {
	return &AssetService{store: s}
}

// ! ----- 标签相关 -----

// * 创建标签
func (s *AssetService) CreateTag(ctx context.Context, tag *model.AssetTag) (*model.AssetTag, error) {
	if tag == nil || tag.Name == "" {
		return nil, errors.New("tag name is required")
	}

	// 调用 Store 落库
	if err := s.store.CreateTag(ctx, tag); err != nil {
		return nil, err
	}

	return tag, nil
}

// * 获取标签列表
func (s *AssetService) ListTags(ctx context.Context, locale, keyword string, withCount bool) ([]model.AssetTag, error) {
	return s.store.ListTags(ctx, locale, keyword, withCount)
}

// * 获取标签详情
func (s *AssetService) GetTagByID(ctx context.Context, id int, locale string) (*model.AssetTag, error) {
	return s.store.GetTagByID(ctx, id, locale)
}

// * 删除标签
func (s *AssetService) DeleteTag(ctx context.Context, id int) error {
	ok, err := s.store.DeleteTag(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return store.ErrNotFound
	}
	return nil
}

// * 更新标签
func (s *AssetService) UpdateTag(ctx context.Context, tag *model.AssetTag) (*model.AssetTag, error) {
	if tag == nil || tag.Name == "" {
		return nil, errors.New("tag name is required")
	}
	if err := s.store.UpdateTag(ctx, tag); err != nil {
		return nil, err
	}
	return tag, nil
}

// * 获取标签引用预检信息（被哪些素材引用）
func (s *AssetService) GetTagReferences(ctx context.Context, tagID int) (*model.DeleteReferenceInfo, error) {
	if _, err := s.store.GetTagByID(ctx, tagID, ""); err != nil {
		return nil, err
	}

	total, err := s.store.CountAssetsByTag(ctx, tagID)
	if err != nil {
		return nil, err
	}

	samples, err := s.store.ListAssetsByTag(ctx, tagID, referenceSampleLimit)
	if err != nil {
		return nil, err
	}

	info := &model.DeleteReferenceInfo{
		Total:   int(total),
		Samples: samples,
	}
	if total > 0 {
		info.Warnings = append(info.Warnings, "素材本身不会被删除，仅解除与该标签的关联")
	}
	return info, nil
}

// ! ----- 素材相关 -----

// * 创建素材
func (s *AssetService) CreateAsset(ctx context.Context, asset *model.DesignAsset) (*model.DesignAsset, error) {
	// 提取信息并补全尺寸
	fillAssetInfo(asset)

	// 如果前端没传缩略图，自动生成
	if asset.Thumbnail == nil && asset.FileURL != "" {
		asset.Thumbnail = generateThumbnail(asset.FileURL)
	}

	// 落库
	err := s.store.CreateAsset(ctx, asset)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1452 {
			return nil, errors.New("one or more tags do not exist")
		}
		return nil, err
	}
	return asset, nil
}

// * 获取素材列表
func (s *AssetService) ListAssets(ctx context.Context, tagIDs []int, assetType, keyword, locale, tagMatch, searchFields string, page, size int, sortBy, sortOrder string) ([]model.DesignAsset, int, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	if tagMatch != "any" {
		tagMatch = "all"
	}
	// 标签 ID 去重：多选控件或 URL 可能传入重复值，
	// 否则「同时满足」时 COUNT(DISTINCT tag_id) 与 len(tagIDs) 不一致会误判为空结果。
	if len(tagIDs) > 0 {
		seen := make(map[int]struct{}, len(tagIDs))
		unique := make([]int, 0, len(tagIDs))
		for _, id := range tagIDs {
			if id <= 0 {
				continue
			}
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			unique = append(unique, id)
		}
		tagIDs = unique
	}
	searchFields = normalizeSearchFields(searchFields)

	return s.store.ListAssets(ctx, tagIDs, assetType, keyword, locale, tagMatch, searchFields, page, size, sortBy, sortOrder)
}

// normalizeSearchFields 归一化 keyword 匹配范围：只接受 name / tag / name,tag，非法值回退为 name
func normalizeSearchFields(fields string) string {
	if fields == "" {
		return "name"
	}

	hasName, hasTag := false, false
	for _, field := range strings.Split(fields, ",") {
		switch strings.ToLower(strings.TrimSpace(field)) {
		case "name":
			hasName = true
		case "tag":
			hasTag = true
		}
	}

	switch {
	case hasName && hasTag:
		return "name,tag"
	case hasTag:
		return "tag"
	default:
		return "name"
	}
}

// * 获取素材详情
func (s *AssetService) GetAssetByID(ctx context.Context, id int, locale string) (*model.DesignAsset, error) {
	if locale == "" {
		locale = "zh"
	}
	return s.store.GetAssetByID(ctx, id, locale)
}

// * 删除素材
func (s *AssetService) DeleteAsset(ctx context.Context, id int) error {
	// 先查出来获取文件路径
	asset, err := s.GetAssetByID(ctx, id, "")
	if err != nil {
		return err
	}

	// 删除数据库记录
	ok, err := s.store.DeleteAsset(ctx, id)
	if err != nil || !ok {
		return errors.New("failed to delete database record")
	}

	// 删除物理文件 (异步处理或者直接顺序删除均可)
	deletePhysicalFile(asset.FileURL)
	if asset.Thumbnail != nil {
		deletePhysicalFile(*asset.Thumbnail)
	}

	return nil
}

// * 更新素材
func (s *AssetService) UpdateAsset(ctx context.Context, asset *model.DesignAsset) error {
	fillAssetInfo(asset)

	if asset.Thumbnail == nil && asset.FileURL != "" {
		asset.Thumbnail = generateThumbnail(asset.FileURL)
	}

	err := s.store.UpdateAsset(ctx, asset)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1452 {
			return errors.New("one or more tags do not exist")
		}
		return err
	}
	return nil
}

// ! ----- 私有方法 -----

// fillAssetInfo 提取类型和大小 (修改后仅处理 svg 和 webp)
func fillAssetInfo(asset *model.DesignAsset) {
	if asset.FileURL == "" {
		return
	}
	filename := strings.TrimPrefix(asset.FileURL, "/uploads/")
	filePath := filepath.Join("./uploads", filename)

	ext := strings.ToLower(filepath.Ext(filename))
	if ext == ".svg" {
		asset.Type = "svg"
	} else {
		asset.Type = "image" // 统一视为位图
	}

	if asset.Size == nil {
		if info, err := os.Stat(filePath); err == nil {
			fileSize := info.Size()
			asset.Size = &fileSize
		}
	}
}

// deletePhysicalFile 删除磁盘文件
func deletePhysicalFile(fileURL string) {
	filename := strings.TrimPrefix(fileURL, "/uploads/")
	if filename == "" || filename == fileURL || filename != filepath.Base(filename) {
		return
	}
	filePath := filepath.Join("./uploads", filename)
	if err := os.Remove(filePath); err != nil && !errors.Is(err, os.ErrNotExist) {
		slog.Warn("failed to delete uploaded file", "path", filePath, "error", err)
	}
}

// generateThumbnail 自动生成缩略图，返回缩略图的 URL
func generateThumbnail(fileURL string) *string {
	filename := strings.TrimPrefix(fileURL, "/uploads/")
	filePath := filepath.Join("./uploads", filename)
	ext := strings.ToLower(filepath.Ext(filename))

	// 如果是 SVG，直接把原图当作缩略图（因为矢量图可任意缩放）
	if ext == ".svg" {
		return &fileURL
	}

	// 打开原图
	file, err := os.Open(filePath)
	if err != nil {
		return nil
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return nil
	}

	// 生成 300x300 以内的缩略图 (保持比例，不裁剪)
	thumbImg := imaging.Fit(img, 150, 150, imaging.Lanczos)

	thumbFilename := strings.TrimSuffix(filename, ext) + "_thumb.webp"
	thumbPath := filepath.Join("./uploads", thumbFilename)

	out, err := os.Create(thumbPath)
	if err != nil {
		return nil
	}
	defer out.Close()

	if err := webp.Encode(out, thumbImg, &webp.Options{Quality: 80}); err != nil {
		return nil
	}

	thumbURL := "/uploads/" + thumbFilename
	return &thumbURL
}
