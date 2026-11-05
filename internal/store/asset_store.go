package store

import (
	"context"
	"database/sql"
	"errors"
	"goserver/internal/model"

	"github.com/go-sql-driver/mysql"
)

// AssetStore 定义素材库的数据访问接口
type AssetStore interface {
	CreateCategory(ctx context.Context, category *model.AssetCategory) error
	GetCategoryByID(ctx context.Context, id int) (*model.AssetCategory, error)
	ListCategories(ctx context.Context, modeKey string) ([]model.AssetCategory, error)
}

// 确保 MySQLStore 实现了 AssetStore
var _ AssetStore = (*MySQLStore)(nil)

// 创建分类
func (s *MySQLStore) CreateCategory(ctx context.Context, category *model.AssetCategory) error {
	res, err := s.db.ExecContext(
		ctx,
		"INSERT INTO asset_categories (name, color, description,model_key) VALUES (?, ?, ?, ?)",
		category.Name,
		category.Color,
		category.Description,
		category.ModeKey,
	)
	if err != nil {
		// 处理唯一键冲突
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return ErrDuplicate
		}
		return err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	category.ID = int(id)
	return nil
}

// 根据 ID 查分类
func (s *MySQLStore) GetCategoryByID(ctx context.Context, id int) (*model.AssetCategory, error) {
	var c model.AssetCategory
	err := s.db.QueryRowContext(
		ctx,
		"SELECT id, name, color, description, mode_key, created_at, updated_at, FROM asset_categories WHERE id = ?",
		id,
	).Scan(&c.ID, &c.Name, &c.Color, &c.Description, &c.ModeKey, &c.CreatedAt, &c.UpdatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return &c, nil
}

// 获取分类列表
func (s *MySQLStore) ListCategories(ctx context.Context, modeKey string) ([]model.AssetCategory, error) {
	query := "SELECT id, name, color, description, mode_key, created_at, updated_at FROM asset_categories"
	var args []interface{}

	if modeKey != "" {
		query += " WHERE mode_key = ?"
		args = append(args, modeKey)
	}
	query += " ORDER BY id DESC"

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := make([]model.AssetCategory, 0)
	for rows.Next() {
		var c model.AssetCategory
		err := rows.Scan(&c.ID, &c.Name, &c.Color, &c.Description, &c.ModeKey, &c.CreatedAt, &c.UpdatedAt)
		if err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}

	return categories, rows.Err()
}
