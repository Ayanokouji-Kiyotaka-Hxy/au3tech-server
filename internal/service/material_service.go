package service

import (
	"context"
	"errors"
	"fmt"
	"goserver/internal/model"
	"goserver/internal/store"

	"github.com/go-sql-driver/mysql"
)

type FeatureService struct {
	store store.FeatureStore
}

// ! ----- 特性 -----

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

// ! ----- 材料 -----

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

// * 更新材料
func (s *MaterialService) UpdateMaterial(ctx context.Context, m *model.Material) error {
	if m.Name == "" || m.CategoryID <= 0 {
		return fmt.Errorf("name and category_id are required")
	}
	err := s.store.UpdateMaterial(ctx, m)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1452 {
			return errors.New("invalid featureId provided")
		}
		return err
	}
	return nil
}

// * 删除材料
func (s *MaterialService) DeleteMaterial(ctx context.Context, id int) error {
	ok, err := s.store.DeleteMaterial(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return store.ErrNotFound
	}
	return nil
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

// ! ----- 工艺 -----

// * 创建工艺
func (s *MaterialService) CreateScheme(ctx context.Context, scheme *model.MaterialScheme) error {
	if scheme.MachineID == "" || scheme.ModeID == "" {
		return errors.New("machineId and modeId are required")
	}
	return s.store.CreateScheme(ctx, scheme)
}

// * 更新工艺
func (s *MaterialService) UpdateScheme(ctx context.Context, scheme *model.MaterialScheme) error {
	if scheme.MachineID == "" || scheme.ModeID == "" {
		return errors.New("machineId and modeId are required")
	}
	return s.store.UpdateScheme(ctx, scheme)
}

// * 删除工艺
func (s *MaterialService) DeleteScheme(ctx context.Context, id int) error {
	ok, err := s.store.DeleteScheme(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return store.ErrNotFound
	}
	return nil
}

// * 设置默认工艺
func (s *MaterialService) SetDefaultScheme(ctx context.Context, id int) error {
	return s.store.SetDefaultScheme(ctx, id)
}
