package store

import (
	"context"
	"errors"
	"goserver/internal/model"

	"gorm.io/gorm"
)

type FeatureStore interface {
	ListFeatures(ctx context.Context, keyword, locale string, page, size int, sortBy, sortOrder string, withCount bool) ([]model.MaterialFeature, int, error)
	GetFeatureByID(ctx context.Context, featureID int, locale string) (*model.MaterialFeature, error)
	CreateFeature(ctx context.Context, feature *model.MaterialFeature) error
	UpdateFeature(ctx context.Context, feature *model.MaterialFeature) error
	DeleteFeature(ctx context.Context, featureID int) (bool, error)
	CountUploadFileReferences(ctx context.Context, fileURL string, excludeFeatureID int) (int64, error)

	// * 引用预检
	CountMaterialsByFeature(ctx context.Context, featureID int) (int64, error)
	ListMaterialsByFeature(ctx context.Context, featureID int, limit int) ([]model.ReferenceSample, error)
}

var _ FeatureStore = (*MySQLStore)(nil)

// featureSortableColumns 特性列表可排序字段白名单（前端字段名 -> SQL 排序表达式）
var featureSortableColumns = map[string]string{
	"content":   "LOWER(CONVERT(content USING gbk))",
	"sortOrder": "sort_order",
	"createdAt": "created_at",
	"updatedAt": "updated_at",
}

// * 获取特性列表
func (s *MySQLStore) ListFeatures(ctx context.Context, keyword, locale string, page, size int, sortBy, sortOrder string, withCount bool) ([]model.MaterialFeature, int, error) {
	db := s.gormDB.WithContext(ctx).Model(&model.MaterialFeature{})
	if keyword != "" {
		db = db.Where("content LIKE ?", "%"+keyword+"%")
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var features []model.MaterialFeature
	offset := (page - 1) * size
	// 默认按 sort_order 升序
	orderBy := resolveOrderBy(sortBy, sortOrder, featureSortableColumns, "id", "sort_order ASC, id ASC")
	if err := db.Order(orderBy).Limit(size).Offset(offset).Find(&features).Error; err != nil {
		return nil, 0, err
	}

	if len(features) == 0 {
		return []model.MaterialFeature{}, int(total), nil
	}

	// 关联计数：引用该特性的材料数（与删除预检口径一致）
	if withCount {
		counts, err := s.countMaterialsByFeature(ctx)
		if err != nil {
			return nil, 0, err
		}
		for i := range features {
			count := counts[features[i].ID]
			features[i].MaterialCount = &count
		}
	}

	// 批量查 I18n
	var featIDs []int
	for _, f := range features {
		featIDs = append(featIDs, f.ID)
	}

	type I18nRecord struct {
		FeatureID   int     `gorm:"column:feature_id"`
		Locale      string  `gorm:"column:locale"`
		Content     string  `gorm:"column:content"`
		Description *string `gorm:"column:description"`
	}
	var i18nRecords []I18nRecord
	if err := s.gormDB.WithContext(ctx).Table("material_feature_i18n").Where("feature_id IN ?", featIDs).Scan(&i18nRecords).Error; err != nil {
		return nil, 0, err
	}

	// 组装 Map
	i18nMap := make(map[int][]I18nRecord)
	for _, rec := range i18nRecords {
		i18nMap[rec.FeatureID] = append(i18nMap[rec.FeatureID], rec)
	}

	for i := range features {
		records := i18nMap[features[i].ID]
		locales := make([]string, 0)

		// 默认使用主表数据
		finalContent := features[i].Content
		var finalDesc *string = nil

		// 遍历当前特性拥有的语言版本
		for _, rec := range records {
			locales = append(locales, rec.Locale)
			// 如果命中传入的 locale，替换展示内容
			if rec.Locale == locale {
				finalContent = rec.Content
				finalDesc = rec.Description
			}
		}

		features[i].Locale = locales
		features[i].Content = finalContent
		features[i].Description = finalDesc
		// 注意：列表接口不填充 I18n 字段，保持轻量
	}

	return features, int(total), nil
}

// * 获取特性详情
func (s *MySQLStore) GetFeatureByID(ctx context.Context, featureID int, locale string) (*model.MaterialFeature, error) {
	var feature model.MaterialFeature
	err := s.gormDB.WithContext(ctx).First(&feature, featureID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	type I18nRecord struct {
		Locale      string  `gorm:"column:locale"`
		Content     string  `gorm:"column:content"`
		Description *string `gorm:"column:description"`
	}
	var i18nRecords []I18nRecord
	if err := s.gormDB.WithContext(ctx).Table("material_feature_i18n").Where("feature_id = ?", featureID).Scan(&i18nRecords).Error; err != nil {
		return nil, err
	}

	feature.I18n = make(map[string]model.FeatureI18n)
	locales := make([]string, 0)

	finalContent := feature.Content
	var finalDesc *string = nil

	for _, rec := range i18nRecords {
		feature.I18n[rec.Locale] = model.FeatureI18n{
			Content:     rec.Content,
			Description: rec.Description,
		}
		locales = append(locales, rec.Locale)
		if rec.Locale == locale {
			finalContent = rec.Content
			finalDesc = rec.Description
		}
	}

	feature.Locale = locales
	feature.Content = finalContent
	feature.Description = finalDesc

	return &feature, nil
}

// * 创建特性
func (s *MySQLStore) CreateFeature(ctx context.Context, feature *model.MaterialFeature) error {
	return s.gormDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(feature).Error; err != nil {
			return err
		}

		for locale, i18n := range feature.I18n {
			err := tx.
				Exec("INSERT INTO material_feature_i18n (feature_id, locale, content, description) VALUES (?, ?, ?, ?)",
					feature.ID, locale, i18n.Content, i18n.Description).Error
			if err != nil {
				return err
			}
		}
		return nil
	})
}

// * 更新特性
func (s *MySQLStore) UpdateFeature(ctx context.Context, feature *model.MaterialFeature) error {
	return s.gormDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 先取旧 content（顺便确认记录存在），判断是否变化
		var old model.MaterialFeature
		if err := tx.Select("id", "content").Where("id = ?", feature.ID).First(&old).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return err
		}
		contentChanged := old.Content != feature.Content

		updates := map[string]interface{}{
			"content":    feature.Content,
			"icon_url":   feature.IconURL,
			"detail_url": feature.DetailURL,
			"sort_order": feature.SortOrder,
		}
		res := tx.Model(&model.MaterialFeature{}).Where("id = ?", feature.ID).Updates(updates)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			var count int64
			tx.Model(&model.MaterialFeature{}).Where("id = ?", feature.ID).Count(&count)
			if count == 0 {
				return ErrNotFound
			}
		}

		if contentChanged || feature.I18n != nil {
			if err := tx.Exec("DELETE FROM material_feature_i18n WHERE feature_id = ?", feature.ID).Error; err != nil {
				return err
			}
		}

		// 清理并重插多语言
		if feature.I18n != nil {
			for locale, i18n := range feature.I18n {
				err := tx.Exec("INSERT INTO material_feature_i18n (feature_id, locale, content, description) VALUES (?, ?, ?, ?)",
					feature.ID, locale, i18n.Content, i18n.Description).Error
				if err != nil {
					return err
				}
			}

		}
		return nil
	})
}

// * 删除特性
func (s *MySQLStore) DeleteFeature(ctx context.Context, featureID int) (bool, error) {
	res := s.gormDB.WithContext(ctx).Delete(&model.MaterialFeature{}, featureID)
	return res.RowsAffected > 0, res.Error
}

// * 统计仍引用该上传文件的记录数（排除指定特性）
func (s *MySQLStore) CountUploadFileReferences(ctx context.Context, fileURL string, excludeFeatureID int) (int64, error) {
	var count int64
	err := s.gormDB.WithContext(ctx).Raw(`
		SELECT
			(SELECT COUNT(*) FROM material_features WHERE id <> ? AND (icon_url = ? OR detail_url = ?)) +
			(SELECT COUNT(*) FROM design_assets WHERE file_url = ? OR thumbnail = ?) +
			(SELECT COUNT(*) FROM material_schemes WHERE effect_image_ref = ?)`,
		excludeFeatureID, fileURL, fileURL, fileURL, fileURL, fileURL,
	).Scan(&count).Error
	return count, err
}

// * 统计引用该特性的材料数量
func (s *MySQLStore) CountMaterialsByFeature(ctx context.Context, featureID int) (int64, error) {
	var count int64
	err := s.gormDB.WithContext(ctx).
		Table("material_material_features").
		Where("feature_id = ?", featureID).
		Count(&count).Error
	return count, err
}

// * 统计各特性被引用的材料数
func (s *MySQLStore) countMaterialsByFeature(ctx context.Context) (map[int]int, error) {
	type countRow struct {
		FeatureID     int `gorm:"column:feature_id"`
		MaterialCount int `gorm:"column:material_count"`
	}

	var rows []countRow
	if err := s.gormDB.WithContext(ctx).
		Table("material_material_features").
		Select("feature_id, COUNT(DISTINCT material_id) AS material_count").
		Group("feature_id").
		Scan(&rows).Error; err != nil {
		return nil, err
	}

	counts := make(map[int]int, len(rows))
	for _, row := range rows {
		counts[row.FeatureID] = row.MaterialCount
	}
	return counts, nil
}

// * 列出引用该特性的材料（最多 limit 条）
func (s *MySQLStore) ListMaterialsByFeature(ctx context.Context, featureID int, limit int) ([]model.ReferenceSample, error) {
	samples := make([]model.ReferenceSample, 0)
	err := s.gormDB.WithContext(ctx).
		Table("material_material_features AS mmf").
		Select("m.id AS id, m.name AS name").
		Joins("JOIN materials AS m ON m.id = mmf.material_id").
		Where("mmf.feature_id = ?", featureID).
		Order("m.id DESC").
		Limit(limit).
		Scan(&samples).Error
	return samples, err
}
