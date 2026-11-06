package service

import (
	"context"
	"fmt"
	"goserver/internal/model"
	"goserver/internal/store"
)

type FeatureService struct {
	store store.FeatureStore
}

func NewFeatureService(s store.FeatureStore) *FeatureService {
	return &FeatureService{store: s}
}

// * 获取特性列表
func (s *FeatureService) ListFeatures(ctx context.Context, locale string) ([]model.MaterialFeature, error) {
	if locale == "" {
		locale = "zh"
	}
	features, err := s.store.ListFeatures(ctx, locale)
	if err != nil {
		return nil, err
	}

	// TODO 回退策略：如果选了 en 但查出来名字是空的，我们可以发起一次默认语言查询去补齐

	return features, nil
}

type MaterialService struct {
	store         store.MaterialStore
	categoryStore store.CategoryStore // 校验分类是否存在
}

func NewMaterialService(s store.MaterialStore, c store.CategoryStore) *MaterialService {
	return &MaterialService{store: s, categoryStore: c}
}

// * 创建材料
func (s *MaterialService) CreateMaterial(ctx context.Context, m *model.Material) error {
	if m.Name == "" || m.CategoryID <= 0 {
		return fmt.Errorf("name and category_id are required")
	}

	return s.store.CreateMaterial(ctx, m)
}

// * 获取材料列表
func (s *MaterialService) ListMaterials(ctx context.Context, categoryID int, keyword, locale string, page, size int) ([]model.Material, int, error) {
	if locale == "" {
		locale = "zh"
	}
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 10
	}
	return s.store.ListMaterials(ctx, categoryID, keyword, locale, page, size)
}

// * 获取材料详情
func (s *MaterialService) GetMaterialDetail(ctx context.Context, id int, locale string) (*model.Material, error) {
	if locale == "" {
		locale = "zh"
	}
	return s.store.GetMaterialDetail(ctx, id, locale)
}
