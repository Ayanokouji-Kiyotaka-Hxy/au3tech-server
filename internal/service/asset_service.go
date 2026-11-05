package service

import (
	"context"
	"goserver/internal/model"
	"goserver/internal/store"
	"strings"
)

type AssetService struct {
	store store.AssetStore
}

func NewAssetService(s store.AssetStore) *AssetService {
	return &AssetService{store: s}
}

// CreateCategory 创建分类
func (s *AssetService) CreateCategory(ctx context.Context, name, color, description, modelKey string) (*model.AssetCategory, error) {
	// 未传颜色，初始化默认值
	if color == "" {
		color = "#2d8cf0"
	}
	// 未传 modeKey, 默认为 2d
	if modelKey == "" {
		modelKey = "2d"
	}

	desc := strings.TrimSpace(description)
	var descPtr *string
	if desc != "" {
		descPtr = &desc
	}

	category := &model.AssetCategory{
		Name:        name,
		Color:       color,
		Description: descPtr,
		ModeKey:     modelKey,
	}

	// 调用 Store 落库
	err := s.store.CreateCategory(ctx, category)
	if err != nil {
		return nil, err
	}

	return category, nil
}

// ListCategories 列出分类
func (s *AssetService) ListCategories(ctx context.Context, modelKey string) ([]model.AssetCategory, error) {
	return s.store.ListCategories(ctx, modelKey)
}

// UpdateCategory 更新分类
func (s *AssetService) UpdateCategory(ctx context.Context, id int, name, color, description, modeKey string) (*model.AssetCategory, error) {
	// 确保存在
	c, err := s.store.GetCategoryByID(ctx, id)
	if err != nil {
		return nil, err
	}
	c.Name = name
	if color != "" {
		c.Color = color
	}
	if modeKey != "" {
		c.ModeKey = modeKey
	}
	if description != "" {
		c.Description = &description
	}

	if err := s.store.UpdateCategory(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

// DeleteCategory 删除分类
func (s *AssetService) DeleteCategory(ctx context.Context, id int) error {
	ok, err := s.store.DeleteCategory(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return store.ErrNotFound
	}
	return nil
}

// CreateAsset 创建资产
func (s *AssetService) CreateAsset(ctx context.Context, req *model.DesignAsset) (*model.DesignAsset, error) {
	// 业务校验：分类必须存在 (虽然数据库有外键，但提前拦截可以给友好报错)
	_, err := s.store.GetCategoryByID(ctx, req.CategoryID)
	if err != nil {
		return nil, err
	}

	if req.Type == "" {
		req.Type = "other"
	}

	err = s.store.CreateAsset(ctx, req)
	if err != nil {
		return nil, err
	}
	return req, nil
}

// ListAssets 列出资产
func (s *AssetService) ListAssets(ctx context.Context, categoryID int, assetType, keyword string, page, size int) ([]model.DesignAsset, int, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	return s.store.ListAssets(ctx, categoryID, assetType, keyword, page, size)
}
