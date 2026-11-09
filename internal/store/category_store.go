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
	for rows.Next() {
		var c model.MaterialCategory
		err := rows.Scan(
			&c.ID, &c.ParentID, &c.Slug, &c.Source, &c.SortOrder, &c.VendorKey, &c.Name, &c.CreatedAt, &c.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, rows.Err()
}
