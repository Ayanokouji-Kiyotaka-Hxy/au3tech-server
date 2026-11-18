package store

import (
	"context"
	"errors"
	"goserver/internal/model"

	"github.com/go-sql-driver/mysql"
)

type CategoryStore interface {
	CreateCategory(ctx context.Context, c *model.MaterialCategory) error
	UpdateCategory(ctx context.Context, c *model.MaterialCategory) error
	DeleteCategory(ctx context.Context, id int) (bool, error)
	CountMaterialsByCategory(ctx context.Context, categoryID int) (int, error)
	HasSubCategories(ctx context.Context, categoryID int) (bool, error)
	ListAllCategories(ctx context.Context, locale string) ([]model.MaterialCategory, error)
}

var _ CategoryStore = (*MySQLStore)(nil)

// * 创建分类
func (s *MySQLStore) CreateCategory(ctx context.Context, c *model.MaterialCategory) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(
		ctx,
		"INSERT INTO material_categories (parent_id, slug, source, name, sort_order) VALUES (?, ?, ?, ?, ?)",
		c.ParentID, c.Slug, c.Source, c.Name, c.SortOrder,
	)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return ErrDuplicate
		}
		return err
	}
	id, _ := res.LastInsertId()
	c.ID = int(id)

	for locale, name := range c.I18n {
		_, err := tx.ExecContext(
			ctx,
			"INSERT INTO category_i18n (category_id, locale, name) VALUES (?, ?, ?)",
			c.ID, locale, name,
		)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

// * 更新分类
func (s *MySQLStore) UpdateCategory(ctx context.Context, c *model.MaterialCategory) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 更新主表
	_, err = tx.ExecContext(
		ctx,
		"UPDATE material_categories SET parent_id = ?, slug = ?, name = ?, sort_order = ? WHERE id = ?",
		c.ParentID, c.Slug, c.Name, c.SortOrder, c.ID,
	)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return ErrDuplicate
		}
		return err
	}

	// 更新多语言表, 先删除再插入
	_, err = tx.ExecContext(ctx, "DELETE FROM category_i18n WHERE category_id = ?", c.ID)
	if err != nil {
		return err
	}

	for locale, name := range c.I18n {
		_, err := tx.ExecContext(
			ctx,
			"INSERT INTO category_i18n (category_id, locale, name) VALUES (?, ?, ?)",
			c.ID, locale, name,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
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
func (s *MySQLStore) ListAllCategories(ctx context.Context, locale string) ([]model.MaterialCategory, error) {
	query := `
		SELECT 
			c.id, c.parent_id, c.slug, c.source, c.sort_order, c.vendor_category_key,
			COALESCE(i.name, c.name) AS display_name,
			c.created_at, c.updated_at
		FROM material_categories c
		LEFT JOIN category_i18n i on c.id = i.category_id AND i.locale = ?
		ORDER BY c.sort_order ASC, c.id ASC
	`
	rows, err := s.db.QueryContext(ctx, query, locale)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := make([]model.MaterialCategory, 0)
	var catIDs []int

	for rows.Next() {
		var c model.MaterialCategory
		err := rows.Scan(
			&c.ID, &c.ParentID, &c.Slug, &c.Source, &c.SortOrder, &c.VendorKey, &c.Name, &c.CreatedAt, &c.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		categories = append(categories, c)
		catIDs = append(catIDs, c.ID)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	// 没有任何分类返回空
	if len(categories) == 0 {
		return categories, nil
	}

	// 批量查询所有 i18n 翻译数据
	type I18nRecord struct {
		CategoryId int    `gorm:"column:category_id"`
		Locale     string `gorm:"column:locale"`
		Name       string `gorm:"column:name"`
	}
	var i18nRecords []I18nRecord

	err = s.gormDB.WithContext(ctx).
		Table("category_i18n").
		Select("category_id", "locale", "name").
		Where("category_id IN ?", catIDs).
		Scan(&i18nRecords).Error
	if err != nil {
		return nil, err
	}

	// 组装 I18n map
	i18nMap := make(map[int]map[string]string)
	for _, rec := range i18nRecords {
		if i18nMap[rec.CategoryId] == nil {
			i18nMap[rec.CategoryId] = make(map[string]string)
		}
		i18nMap[rec.CategoryId][rec.Locale] = rec.Name
	}

	// 填充到分类结构体中
	for i := range categories {
		if m, ok := i18nMap[categories[i].ID]; ok {
			categories[i].I18n = m
		} else {
			// 如果没有翻译记录，给个空 map，防止前端拿到 null
			categories[i].I18n = map[string]string{}
		}
	}
	return categories, rows.Err()
}
