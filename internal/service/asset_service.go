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
