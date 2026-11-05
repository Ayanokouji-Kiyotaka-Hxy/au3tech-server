package store

import (
	"context"
	"errors"
	"fmt"
	"goserver/internal/model"
	"strings"

	"github.com/go-sql-driver/mysql"
)

// AssetStore 定义素材库的数据访问接口
type AssetStore interface {
	// * 标签
	CreateTag(ctx context.Context, tag *model.AssetTag) error
	ListTags(ctx context.Context) ([]model.AssetTag, error)
	DeleteTag(ctx context.Context, id int) (bool, error)

	// * 素材
	CreateAsset(ctx context.Context, asset *model.DesignAsset) error
	ListAssets(ctx context.Context, tagIDs []int, assetType, keyword string, page, size int) ([]model.DesignAsset, int, error)
}

// 确保 MySQLStore 实现了 AssetStore
var _ AssetStore = (*MySQLStore)(nil)

// ! ----- 标签相关 -----

// * 创建标签
func (s *MySQLStore) CreateTag(ctx context.Context, tag *model.AssetTag) error {
	res, err := s.db.ExecContext(
		ctx,
		"INSERT INTO asset_tags (name) VALUES (?)",
		tag.Name,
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
	tag.ID = int(id)
	return nil
}

// * 获取标签列表
func (s *MySQLStore) ListTags(ctx context.Context) ([]model.AssetTag, error) {
	rows, err := s.db.QueryContext(
		ctx,
		"SELECT id, name, created_at, updated_at FROM asset_tags ORDER BY id DESC",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tags := make([]model.AssetTag, 0)
	for rows.Next() {
		var t model.AssetTag
		err := rows.Scan(&t.ID, &t.Name, &t.CreatedAt, &t.UpdatedAt)
		if err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}

	return tags, rows.Err()
}

// * 删除标签
func (s *MySQLStore) DeleteTag(ctx context.Context, id int) (bool, error) {
	res, err := s.db.ExecContext(ctx, "DELETE FROM asset_tags WHERE id = ?", id)
	if err != nil {
		return false, err
	}
	affected, _ := res.RowsAffected()
	return affected > 0, nil
}

// ! ----- 素材相关 -----

// * 创建素材
func (s *MySQLStore) CreateAsset(ctx context.Context, asset *model.DesignAsset) error {
	// 开启事务
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(
		ctx,
		`INSERT INTO design_assets (name, file_url, size, type, thumbnail, metadata) VALUES (?, ?, ?, ?, ?, ?)`,
		asset.Name,
		asset.FileURL,
		asset.Size,
		asset.Type,
		asset.Thumbnail,
		asset.Metadata,
	)
	if err != nil {
		return err
	}
	assetID, _ := res.LastInsertId()
	asset.ID = int(assetID)

	if len(asset.TagIDs) > 0 {
		valueStrings := make([]string, 0, len(asset.TagIDs))
		valueArgs := make([]interface{}, 0, len(asset.TagIDs)*2)
		for _, tagID := range asset.TagIDs {
			valueStrings = append(valueStrings, "(?, ?)")
			valueArgs = append(valueArgs, asset.ID, tagID)
		}

		query := fmt.Sprintf("INSERT INTO design_asset_tags (asset_id, tag_id) VALUES %s", strings.Join(valueStrings, ","))
		_, err = tx.ExecContext(ctx, query, valueArgs...)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// * 获取素材列表
func (s *MySQLStore) ListAssets(ctx context.Context, tagIDs []int, assetType, keyword string, page, size int) ([]model.DesignAsset, int, error) {
	// 构建基础 WHERE 条件
	var whereClauses []string
	var args []interface{}

	if assetType != "" {
		whereClauses = append(whereClauses, "a.type = ?")
		args = append(args, assetType)
	}
	if keyword != "" {
		whereClauses = append(whereClauses, "a.name LIKE ?")
		args = append(args, "%"+keyword+"%")
	}

	baseQuery := " FROM design_assets a"
	if len(tagIDs) > 0 {
		baseQuery += " JSON design_asset_tags at ON a.id = at.asset_id"
	}
	if len(whereClauses) > 0 {
		baseQuery += " WHERE " + strings.Join(whereClauses, " AND ")
	}

	// 处理标签多选
	groupAndHaving := ""
	if len(tagIDs) > 0 {
		placeholders := make([]string, 0, len(tagIDs))
		for i, tagID := range tagIDs {
			placeholders[i] = "?"
			args = append(args, tagID)
		}
		whereOrTag := fmt.Sprintf(" AND at.tag_id IN (%s)", strings.Join(placeholders, ","))
		if len(whereClauses) == 0 {
			whereOrTag = " WHERE at.tag_id IN (" + strings.Join(placeholders, ",") + ")"
		}

		if len(whereClauses) > 0 {
			baseQuery += whereOrTag
		} else {
			baseQuery += whereOrTag
		}

		groupAndHaving = fmt.Sprintf(" GROUP BY a.id HAVING COUNT(DISTINCT at.tag_id) = %d", len(tagIDs))
	}

	// 查询总数
	countQuery := "SELECT COUNT(*) FROM (SELECT a.id " + baseQuery + groupAndHaving + "? AS temp_count"
	var total int
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// 查询数据
	offset := (page - 1) * size
	listQuery := "SELECT a.id, a.name, a.file_url, a.size, a.type, a.thumbnail, a.metadata, a.created_at, a.updated_at " + baseQuery + groupAndHaving + " ORDER BY a.id DESC LIMIT ? OFFSET ?"
	listArgs := append(args, size, offset)

	rows, err := s.db.QueryContext(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	assets := make([]model.DesignAsset, 0)
	for rows.Next() {
		var a model.DesignAsset
		if err := rows.Scan(
			&a.ID,
			&a.Name,
			&a.FileURL,
			&a.Size,
			&a.Type,
			&a.Thumbnail,
			&a.Metadata,
			&a.CreatedAt,
			&a.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}

		assets = append(assets, a)
	}

	return assets, total, rows.Err()
}
