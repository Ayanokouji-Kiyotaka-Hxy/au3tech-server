package service

import (
	"context"
	"errors"
	"fmt"
	"goserver/internal/model"
	"goserver/internal/store"
	"log/slog"
	"strings"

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
func (s *FeatureService) ListFeatures(ctx context.Context, keyword string, locale string, page, size int, sortBy, sortOrder string, withCount bool) ([]model.MaterialFeature, int, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 100
	}
	return s.store.ListFeatures(ctx, keyword, locale, page, size, sortBy, sortOrder, withCount)
}

// * 获取特性详情
func (s *FeatureService) GetFeatureByID(ctx context.Context, id int, locale string) (*model.MaterialFeature, error) {
	return s.store.GetFeatureByID(ctx, id, locale)
}

// * 创建特性
func (s *FeatureService) CreateFeature(ctx context.Context, f *model.MaterialFeature) error {
	if f.Content == "" {
		return errors.New("content is required")
	}
	return s.store.CreateFeature(ctx, f)
}

// * 更新特性
func (s *FeatureService) UpdateFeature(ctx context.Context, f *model.MaterialFeature) error {
	if f.Content == "" {
		return errors.New("content is required")
	}
	old, err := s.store.GetFeatureByID(ctx, f.ID, "")
	if err != nil {
		return err
	}
	if err := s.store.UpdateFeature(ctx, f); err != nil {
		return err
	}

	// 图标被清空或替换后，清理不再使用的旧文件
	oldIcon := old.IconURL
	if oldIcon != nil && f.IconURL != nil && *oldIcon == *f.IconURL {
		oldIcon = nil
	}
	s.cleanupFeatureIcon(ctx, oldIcon, f.ID)
	return nil
}

// * 删除特性
func (s *FeatureService) DeleteFeature(ctx context.Context, id int) error {
	feature, err := s.store.GetFeatureByID(ctx, id, "")
	if err != nil {
		return err
	}
	ok, err := s.store.DeleteFeature(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return store.ErrNotFound
	}
	s.cleanupFeatureIcon(ctx, feature.IconURL, -1)
	return nil
}

// * 获取特性引用预检信息（被哪些材料引用）
func (s *FeatureService) GetFeatureReferences(ctx context.Context, featureID int) (*model.DeleteReferenceInfo, error) {
	if _, err := s.store.GetFeatureByID(ctx, featureID, ""); err != nil {
		return nil, err
	}

	total, err := s.store.CountMaterialsByFeature(ctx, featureID)
	if err != nil {
		return nil, err
	}

	samples, err := s.store.ListMaterialsByFeature(ctx, featureID, referenceSampleLimit)
	if err != nil {
		return nil, err
	}

	info := &model.DeleteReferenceInfo{
		Total:   int(total),
		Samples: samples,
	}
	if total > 0 {
		info.Warnings = append(info.Warnings, "材料本身不会被删除，仅解除与该特性的关联")
	}
	return info, nil
}

// cleanupFeatureIcon 在无其他记录引用时删除特性上传的图标文件
func (s *FeatureService) cleanupFeatureIcon(ctx context.Context, iconURL *string, excludeFeatureID int) {
	if iconURL == nil || !strings.HasPrefix(*iconURL, "/uploads/") {
		return
	}
	count, err := s.store.CountUploadFileReferences(ctx, *iconURL, excludeFeatureID)
	if err != nil {
		slog.Warn("failed to check feature icon references", "url", *iconURL, "error", err)
		return
	}
	if count > 0 {
		return
	}
	deletePhysicalFile(*iconURL)
}

// ! ----- 材料 -----

type MaterialService struct {
	store         store.MaterialStore
	categoryStore store.CategoryStore // 校验分类是否存在
	featureStore  store.FeatureStore  // 导入导出按名称匹配特性
}

func NewMaterialService(s store.MaterialStore, c store.CategoryStore, f store.FeatureStore) *MaterialService {
	return &MaterialService{store: s, categoryStore: c, featureStore: f}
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
func (s *MaterialService) ListMaterials(ctx context.Context, categoryID int, keyword, locale string, page, size int, sortBy, sortOrder string) ([]model.Material, int, error) {
	if locale == "" {
		locale = "zh"
	}
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 10
	}
	return s.store.ListMaterials(ctx, categoryID, keyword, locale, page, size, sortBy, sortOrder)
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

// * 获取工艺方案引用预检信息（归属材料 + 删除影响）
func (s *MaterialService) GetSchemeReferences(ctx context.Context, schemeID int) (*model.DeleteReferenceInfo, error) {
	owner, isDefault, err := s.store.GetSchemeOwner(ctx, schemeID)
	if err != nil {
		return nil, err
	}

	info := &model.DeleteReferenceInfo{
		Total:   0,
		Samples: []model.ReferenceSample{},
		Owners:  []model.ReferenceSample{*owner},
	}

	if isDefault {
		info.Warnings = append(info.Warnings, "该方案是所属材料的默认方案，删除后该材料将没有默认方案")
	}

	siblings, err := s.store.CountMaterialSchemes(ctx, owner.ID)
	if err != nil {
		return nil, err
	}
	if siblings <= 1 {
		info.Warnings = append(info.Warnings, "该方案是所属材料的唯一方案，删除后该材料将没有任何工艺方案")
	}

	return info, nil
}

// * 设置默认工艺
func (s *MaterialService) SetDefaultScheme(ctx context.Context, id int) error {
	return s.store.SetDefaultScheme(ctx, id)
}
