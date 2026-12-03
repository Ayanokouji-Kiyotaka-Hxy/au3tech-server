package store

import (
	"context"
	"errors"
	"goserver/internal/model"

	"gorm.io/gorm"
)

type CategoryStore interface {
	CreateCategory(ctx context.Context, c *model.MaterialCategory) error
	UpdateCategory(ctx context.Context, c *model.MaterialCategory) error
	DeleteCategory(ctx context.Context, id int) (bool, error)
	CountMaterialsByCategory(ctx context.Context, categoryID int) (int, error)
	HasSubCategories(ctx context.Context, categoryID int) (bool, error)
	ListAllCategories(ctx context.Context, locale string, withCount bool) ([]model.MaterialCategory, error)
	GetCategoryByID(ctx context.Context, id int, locale string) (*model.MaterialCategory, error) // 新增
}

var _ CategoryStore = (*MySQLStore)(nil)

// * 创建分类
func (s *MySQLStore) CreateCategory(ctx context.Context, c *model.MaterialCategory) error {
	return s.gormDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(c).Error; err != nil {
			return err
		}

		for loc, i18n := range c.I18n {
			err := tx.Exec("INSERT INTO category_i18n (category_id, locale, name) VALUES (?, ?, ?)",
				c.ID, loc, i18n.Name).Error

			if err != nil {
				return err
			}
		}
		return nil
	})
}

// * 更新分类
func (s *MySQLStore) UpdateCategory(ctx context.Context, c *model.MaterialCategory) error {
	return s.gormDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 先取旧记录，判断 name 是否变化
		var old model.MaterialCategory
		if err := tx.Select("id", "name").Where("id = ?", c.ID).First(&old).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return err
		}
		nameChanged := old.Name != c.Name

		updates := map[string]interface{}{
			"parent_id":  c.ParentID,
			"name":       c.Name,
			"sort_order": c.SortOrder,
		}

		res := tx.Model(&model.MaterialCategory{}).Where("id = ?", c.ID).Updates(updates)
		if res.RowsAffected == 0 {
			return ErrNotFound
		}

		// 需要清空翻译的情形：name 变化，或调用方显式传了新的 I18n
		if nameChanged || c.I18n != nil {
			if err := tx.Exec("DELETE FROM category_i18n WHERE category_id = ?", c.ID).Error; err != nil {
				return err
			}
		}

		if c.I18n != nil {
			// 插入新 i18n
			for loc, i18n := range c.I18n {
				err := tx.Exec("INSERT INTO category_i18n (category_id, locale, name) VALUES (?, ?, ?)", c.ID, loc, i18n.Name).Error
				if err != nil {
					return err
				}
			}
		}

		return nil
	})
}

// * 删除分类
func (s *MySQLStore) DeleteCategory(ctx context.Context, id int) (bool, error) {
	res, err := s.db.ExecContext(ctx, "DELETE FROM material_categories WHERE id = ?", id)
	if err != nil {
		return false, err
	}
	affect, _ := res.RowsAffected()
	return affect > 0, nil
}

// * 检查分类下是否有材料
func (s *MySQLStore) CountMaterialsByCategory(ctx context.Context, categoryID int) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM materials WHERE category_id = ?", categoryID).Scan(&count)
	return count, err
}

// * 检测是否有子分类
func (s *MySQLStore) HasSubCategories(ctx context.Context, categoryID int) (bool, error) {
	var count int
	err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM material_categories WHERE parent_id = ?", categoryID).Scan(&count)
	return count > 0, err
}

// * 获取树形分类
func (s *MySQLStore) ListAllCategories(ctx context.Context, locale string, withCount bool) ([]model.MaterialCategory, error) {
	var categories []model.MaterialCategory
	// 直接查出所有分类
	err := s.gormDB.WithContext(ctx).Order("sort_order ASC, id ASC").Find(&categories).Error
	if err != nil {
		return nil, err
	}
	if len(categories) == 0 {
		return categories, nil
	}

	// 批量查询 I18n
	var catIDs []int
	for _, c := range categories {
		catIDs = append(catIDs, c.ID)
	}

	type Record struct {
		CategoryID int    `gorm:"column:category_id"`
		Locale     string `gorm:"column:locale"`
		Name       string `gorm:"column:name"`
	}

	var records []Record
	s.gormDB.WithContext(ctx).Table("category_i18n").Where("category_id IN ?", catIDs).Scan(&records)

	recordMap := make(map[int][]Record)
	for _, r := range records {
		recordMap[r.CategoryID] = append(recordMap[r.CategoryID], r)
	}

	// 组装数据
	for i := range categories {
		categories[i].I18n = make(map[string]model.CategoryI18n)
		finalName := categories[i].Name

		for _, r := range recordMap[categories[i].ID] {
			categories[i].I18n[r.Locale] = model.CategoryI18n{Name: r.Name}
			categories[i].Locale = append(categories[i].Locale, r.Locale)
			if r.Locale == locale {
				finalName = r.Name
			}
		}

		categories[i].Name = finalName
	}

	// 关联计数：该分类直接关联的材料数（与删除预检口径一致）
	// 子树累计数由 service 在建树后统一计算
	if withCount {
		counts, err := s.countMaterialsByCategory(ctx)
		if err != nil {
			return nil, err
		}
		for i := range categories {
			count := counts[categories[i].ID]
			categories[i].DirectMaterialCount = &count
		}
	}

	return categories, nil
}

// * 统计各分类直接关联的材料数
func (s *MySQLStore) countMaterialsByCategory(ctx context.Context) (map[int]int, error) {
	type countRow struct {
		CategoryID    int `gorm:"column:category_id"`
		MaterialCount int `gorm:"column:material_count"`
	}

	var rows []countRow
	if err := s.gormDB.WithContext(ctx).
		Table("materials").
		Select("category_id, COUNT(*) AS material_count").
		Where("category_id IS NOT NULL").
		Group("category_id").
		Scan(&rows).Error; err != nil {
		return nil, err
	}

	counts := make(map[int]int, len(rows))
	for _, row := range rows {
		counts[row.CategoryID] = row.MaterialCount
	}
	return counts, nil
}

// * 获取分类详情
func (s *MySQLStore) GetCategoryByID(ctx context.Context, id int, locale string) (*model.MaterialCategory, error) {
	var c model.MaterialCategory
	err := s.gormDB.WithContext(ctx).First(&c, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	// 查 I18n
	type Record struct {
		Locale string `gorm:"column:locale"`
		Name   string `gorm:"column:name"`
	}
	var records []Record
	if err := s.gormDB.WithContext(ctx).Table("category_i18n").Where("category_id = ?", id).Scan(&records).Error; err != nil {
		return nil, err
	}

	c.I18n = make(map[string]model.CategoryI18n)
	finalName := c.Name // 默认回退名称

	for _, r := range records {
		c.I18n[r.Locale] = model.CategoryI18n{Name: r.Name}
		c.Locale = append(c.Locale, r.Locale)
		if r.Locale == locale {
			finalName = r.Name
		}
	}
	c.Name = finalName

	return &c, nil
}
