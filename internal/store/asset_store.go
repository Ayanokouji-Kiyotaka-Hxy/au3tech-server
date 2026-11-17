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
	UpdateTag(ctx context.Context, tag *model.AssetTag) error

	// * 素材
	CreateAsset(ctx context.Context, asset *model.DesignAsset) error
	ListAssets(ctx context.Context, tagIDs []int, assetType, keyword string, page, size int) ([]model.DesignAsset, int, error)
	DeleteAsset(ctx context.Context, id int) (bool, error)
	UpdateAsset(ctx context.Context, asset *model.DesignAsset) error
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

// * 更新标签
func (s *MySQLStore) UpdateTag(ctx context.Context, tag *model.AssetTag) error {
	res, err := s.db.ExecContext(
		ctx,
		"UPDATE asset_tags SET name = ? WHERE id = ?",
		tag.Name,
		tag.ID,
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
		// 可能是因为没变，或者不存在
		var exists int
		if err := s.db.QueryRowContext(ctx, "SELECT 1 FROM asset_tags WHERE id = ?", tag.ID).Scan(&exists); err != nil {
			return ErrNotFound
		}
	}
	return nil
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
	db := s.gormDB.WithContext(ctx).Model(&model.DesignAsset{})

	// 构建基础过滤条件
	if assetType != "" {
		db = db.Where("type = ?", assetType)
	}
	if keyword != "" {
		db = db.Where("name LIKE ?", "%"+keyword+"%")
	}

	// 处理多标签交集查询
	if len(tagIDs) > 0 {
		// 子查询：找出包含这些标签且数量匹配的 asset_id
		subQuery := s.gormDB.
			Table("design_asset_tags").
			Select("asset_id").
			Where("tag_id IN ?", tagIDs).
			Group("asset_id").
			Having("COUNT(DISTINCT tag_id) = ?", len(tagIDs))

		// 主查询使用子查询结果
		db = db.Where("id IN (?)", subQuery)
	}

	// 查询总数
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 查询当前页数据
	var assets []model.DesignAsset
	offset := (page - 1) * size
	if err := db.Order("id DESC").Limit(size).Offset(offset).Find(&assets).Error; err != nil {
		return nil, 0, err
	}

	// 没有数据返回空切片
	if len(assets) == 0 {
		return []model.DesignAsset{}, int(total), nil
	}

	// 批量查询当前页素材的 TagIDs
	var assetIDs []int
	for _, a := range assets {
		assetIDs = append(assetIDs, a.ID)
	}

	type AssetTagRelation struct {
		AssetID int `gorm:"column:asset_id"`
		TagID   int `gorm:"column:tag_id"`
	}
	var relations []AssetTagRelation
	err := s.gormDB.WithContext(ctx).
		Table("design_asset_tags").
		Select("asset_id", "tag_id").
		Where("asset_id IN ?", assetIDs).
		Scan(&relations).Error
	if err != nil {
		return nil, 0, err
	}

	// 在内存中把标签 ID 塞回对应的素材
	tagMap := make(map[int][]int)
	for _, rel := range relations {
		tagMap[rel.AssetID] = append(tagMap[rel.AssetID], rel.TagID)
	}

	for i := range assets {
		if ids, ok := tagMap[assets[i].ID]; ok {
			assets[i].TagIDs = ids
		} else {
			assets[i].TagIDs = []int{}
		}
	}

	return assets, int(total), nil
}

// * 删除素材
func (s *MySQLStore) DeleteAsset(ctx context.Context, id int) (bool, error) {
	res, err := s.db.ExecContext(ctx, "DELETE FROM design_assets WHERE id = ?", id)
	if err != nil {
		return false, err
	}
	affected, _ := res.RowsAffected()
	return affected > 0, nil
}

// * 更新素材
func (s *MySQLStore) UpdateAsset(ctx context.Context, asset *model.DesignAsset) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 更新主表
	res, err := tx.ExecContext(
		ctx,
		`UPDATE design_assets SET name=?, file_url=?, size=?, type=?, thumbnail=?, metadata=? WHERE id =?`,
		asset.Name,
		asset.FileURL,
		asset.Size,
		asset.Type,
		asset.Thumbnail,
		asset.Metadata,
		asset.ID,
	)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return ErrNotFound
	}

	// 清理旧的关联表记录
	_, err = tx.ExecContext(ctx, "DELETE FROM design_asset_tags WHERE asset_id = ?", asset.ID)
	if err != nil {
		return err
	}

	// 插入新的关联记录
	if len(asset.TagIDs) > 0 {
		valueStrings := make([]string, 0, len(asset.TagIDs))
		valueArgs := make([]interface{}, 0, len(asset.TagIDs)*2)
		for _, tagID := range asset.TagIDs {
			valueStrings = append(valueStrings, "(?, ?)")
			valueArgs = append(valueArgs, asset.ID, tagID)
		}
		query := fmt.Sprintf("INSERT INTO design_asset_tags (asset_id, tag_id) VALUES %s", strings.Join(valueStrings, ","))
		if _, err := tx.ExecContext(ctx, query, valueArgs...); err != nil {
			return err
		}
	}

	return tx.Commit()
}
