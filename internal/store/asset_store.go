package store

import (
	"context"
	"errors"
	"goserver/internal/model"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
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
	fillAssetInfo(asset)

	// 使用 GORM 开启闭包事务
	return s.gormDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(asset).Error; err != nil {
			return err
		}

		if len(asset.TagIDs) > 0 {
			var relations []map[string]interface{}
			for _, tagID := range asset.TagIDs {
				relations = append(relations, map[string]interface{}{
					"asset_id": asset.ID,
					"tag_id":   tagID,
				})
			}

			if err := tx.Table("design_asset_tags").Create(&relations).Error; err != nil {
				return err
			}
		}

		return nil
	})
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
	if err := db.Order("LOWER(CONVERT(name USING gbk)) ASC, id DESC").Limit(size).Offset(offset).Find(&assets).Error; err != nil {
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
	// 先查出来，为了拿到 file_url 和 thumbnail
	var asset model.DesignAsset
	err := s.gormDB.WithContext(ctx).First(&asset, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil // 记录不存在，直接返回 false 即可
	}
	if err != nil {
		return false, err
	}

	// 删除数据库记录
	// (因为数据库里建了 ON DELETE CASCADE，所以 design_asset_tags 里的关联记录会自动删掉)
	res := s.gormDB.WithContext(ctx).Delete(&model.DesignAsset{}, id)
	if res.Error != nil {
		return false, res.Error
	}
	if res.RowsAffected == 0 {
		return false, nil
	}

	// 删除物理文件
	// 删除原图
	deletePhysicalFile(asset.FileURL)
	// 删除缩略图（如果有）
	if asset.Thumbnail != nil {
		deletePhysicalFile(*asset.Thumbnail)
	}

	return true, nil
}

// * 更新素材
func (s *MySQLStore) UpdateAsset(ctx context.Context, asset *model.DesignAsset) error {
	fillAssetInfo(asset)

	return s.gormDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 更新主表
		// 为了避免误覆盖 created_at 时间，我们使用 map 来指定更新的字段
		updates := map[string]interface{}{
			"name":      asset.Name,
			"file_url":  asset.FileURL,
			"size":      asset.Size,
			"type":      asset.Type,
			"thumbnail": asset.Thumbnail,
			"metadata":  asset.Metadata,
		}

		res := tx.Model(&model.DesignAsset{}).Where("id = ?", asset.ID).Updates(updates)
		if res.Error != nil {
			return res.Error
		}

		// 如果影响行数为 0，可能是因为 ID 不存在，也可能是因为数据完全没变。
		// 为了严谨，查一下这条记录是否存在
		if res.RowsAffected == 0 {
			var count int64
			if err := tx.Model(&model.DesignAsset{}).Where("id = ?", asset.ID).Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				return ErrNotFound
			}
		}

		// 清理旧的关联表记录
		if err := tx.Table("design_asset_tags").Where("asset_id = ?", asset.ID).Delete(nil).Error; err != nil {
			return err
		}

		// 插入新的关联记录
		if len(asset.TagIDs) > 0 {
			var relations []map[string]interface{}
			for _, tagID := range asset.TagIDs {
				relations = append(relations, map[string]interface{}{
					"asset_id": asset.ID,
					"tag_id":   tagID,
				})
			}
			if err := tx.Table("design_asset_tags").Create(&relations).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// fillAssetInfo 从文件路径中提取后缀补全 Type，并从磁盘补全 Size
func fillAssetInfo(asset *model.DesignAsset) {
	if asset.FileURL == "" {
		return
	}

	filename := strings.TrimPrefix(asset.FileURL, "/uploads/")
	filePath := filepath.Join("./uploads", filename)

	// 1. 提取并映射文件类型
	ext := strings.ToLower(filepath.Ext(filename)) // 比如 ".png"
	switch ext {
	case ".svg":
		asset.Type = "svg"
	case ".png":
		asset.Type = "png"
	case ".jpeg":
		asset.Type = "jpeg"
	case ".webp":
		asset.Type = "webp"
	case ".gif":
		asset.Type = "gif"
	default:
		// 如果无法识别且前端没传，默认设为 other
		if asset.Type == "" {
			asset.Type = "other"
		}
	}

	// 2. 读取物理文件补全 Size
	if asset.Size == nil {
		if info, err := os.Stat(filePath); err == nil {
			fileSize := info.Size()
			asset.Size = &fileSize
		}
	}
}

// deletePhysicalFile 删除物理磁盘上的文件（忽略文件不存在错误）
func deletePhysicalFile(fileURL string) {
	if fileURL == "" {
		return
	}
	// 提取最底层的文件名，防止路径穿越攻击
	filename := filepath.Base(fileURL)
	filePath := filepath.Join("./uploads", filename)

	// 尝试删除，如果文件本来就不在，忽略错误（os.IsNotExist）
	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
		// 注意：这里通常记录一条 log 即可，不阻断删除流程
		// slog.Warn("failed to delete physical file", "path", filePath, "error", err)
	}
}
