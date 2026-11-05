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
	UpdateCategory(ctx context.Context, category *model.AssetCategory) error
	DeleteCategory(ctx context.Context, id int) (bool, error)
	CreateAsset(ctx context.Context, asset *model.DesignAsset) error
	ListAssets(ctx context.Context, categoryID int, assetType, keyword string, page, size int) ([]model.DesignAsset, int, error)
}

// 确保 MySQLStore 实现了 AssetStore
var _ AssetStore = (*MySQLStore)(nil)

// 创建分类
func (s *MySQLStore) CreateCategory(ctx context.Context, category *model.AssetCategory) error {
	res, err := s.db.ExecContext(
		ctx,
		"INSERT INTO asset_categories (name, color, description, mode_key) VALUES (?, ?, ?, ?)",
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
		"SELECT id, name, color, description, mode_key, created_at, updated_at FROM asset_categories WHERE id = ?",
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

// 更新分类
func (s *MySQLStore) UpdateCategory(ctx context.Context, category *model.AssetCategory) error {
	res, err := s.db.ExecContext(
		ctx,
		"UPDATE asset_categories SET name=?, color=?, description=?, mode_key=? WHERE id=?",
		category.Name,
		category.Color,
		category.Description,
		category.ModeKey,
		category.ID,
	)

	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return ErrDuplicate
		}
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		_, err := s.GetCategoryByID(ctx, category.ID)
		return err
	}
	return nil
}

// 删除分类
func (s *MySQLStore) DeleteCategory(ctx context.Context, id int) (bool, error) {
	res, err := s.db.ExecContext(ctx, "DELETE FROM asset_categories WHERE id = ?", id)
	if err != nil {
		return false, err
	}
	affected, _ := res.RowsAffected()
	return affected > 0, nil
}

// 创建素材
func (s *MySQLStore) CreateAsset(ctx context.Context, asset *model.DesignAsset) error {
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO design_assets (category_id, name, file_path, file_name, file_size, type, thumbnail, metadata) 
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		asset.CategoryID, asset.Name, asset.FilePath, asset.FileName, asset.FileSize, asset.Type, asset.Thumbnail, asset.Metadata,
	)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		// 1062 唯一键冲突 (file_path 重复)，1452 外键约束 (category_id 不存在)
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return ErrDuplicate
		}
		return err
	}
	id, _ := res.LastInsertId()
	asset.ID = int(id)
	return nil
}

// 获取素材列表
func (s *MySQLStore) ListAssets(ctx context.Context, categoryID int, assetType, keyword string, page, size int) ([]model.DesignAsset, int, error) {
	// 基础条件
	whereClause := " WHERE 1=1"
	var args []interface{}

	if categoryID > 0 {
		whereClause += " AND category_id = ?"
		args = append(args, categoryID)
	}
	if assetType != "" {
		whereClause += " AND type = ?"
		args = append(args, assetType)
	}
	if keyword != "" {
		whereClause += " AND name LIKE ?"
		args = append(args, "%"+keyword+"%")
	}

	// 查总数
	var total int
	countQuery := "SELECT COUNT(*) FROM design_assets" + whereClause
	err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// 查列表
	offset := (page - 1) * size
	listQuery := "SELECT id, category_id, name, file_path, file_name, file_size, type, thumbnail, metadata, created_at, updated_at FROM design_assets" +
		whereClause + " ORDER BY id DESC LIMIT ? OFFSET ?"
	args = append(args, size, offset)

	rows, err := s.db.QueryContext(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	assets := make([]model.DesignAsset, 0)
	for rows.Next() {
		var a model.DesignAsset
		err := rows.Scan(&a.ID, &a.CategoryID, &a.Name, &a.FilePath, &a.FileName, &a.FileSize, &a.Type, &a.Thumbnail, &a.Metadata, &a.CreatedAt, &a.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		assets = append(assets, a)
	}
	return assets, total, rows.Err()
}
