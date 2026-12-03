package store

import (
	"context"
	"errors"
	"goserver/internal/model"
	"strings"

	"gorm.io/gorm"
)

// AssetStore 定义素材库的数据访问接口
type AssetStore interface {
	// * 标签
	CreateTag(ctx context.Context, tag *model.AssetTag) error
	ListTags(ctx context.Context, locale, keyword string, withCount bool) ([]model.AssetTag, error)
	GetTagByID(ctx context.Context, id int, locale string) (*model.AssetTag, error)
	DeleteTag(ctx context.Context, id int) (bool, error)
	UpdateTag(ctx context.Context, tag *model.AssetTag) error

	// * 引用预检
	CountAssetsByTag(ctx context.Context, tagID int) (int64, error)
	ListAssetsByTag(ctx context.Context, tagID int, limit int) ([]model.ReferenceSample, error)

	// * 素材
	CreateAsset(ctx context.Context, asset *model.DesignAsset) error
	ListAssets(ctx context.Context, tagIDs []int, assetType, keyword, locale, tagMatch, searchFields string, page, size int, sortBy, sortOrder string) ([]model.DesignAsset, int, error)
	GetAssetByID(ctx context.Context, id int, locale string) (*model.DesignAsset, error)
	DeleteAsset(ctx context.Context, id int) (bool, error)
	UpdateAsset(ctx context.Context, asset *model.DesignAsset) error

	// * 导入导出
	// GetAssetI18nByIDs 批量取素材的多语言内容（导出用）
	GetAssetI18nByIDs(ctx context.Context, ids []int) (map[int]map[string]model.AssetI18n, error)
	// GetTagI18nByIDs 批量取标签的多语言内容（导出用）
	GetTagI18nByIDs(ctx context.Context, ids []int) (map[int]map[string]model.TagI18n, error)
	// ListTagsByNames 按名称批量取标签（导入校验用）
	ListTagsByNames(ctx context.Context, names []string) ([]model.AssetTag, error)
	// ListAssetsByIDs 按 ID 集合取素材（选中行导出用）
	ListAssetsByIDs(ctx context.Context, ids []int) ([]model.DesignAsset, error)
	// CreateAssetsImport 事务内批量导入素材，返回新建的标签名列表
	CreateAssetsImport(ctx context.Context, rows []model.AssetImportRow, autoCreateTags bool) ([]string, error)
	// CreateTagsBatch 事务内批量创建标签（含多语言）
	CreateTagsBatch(ctx context.Context, tags []*model.AssetTag) error
}

// 确保 MySQLStore 实现了 AssetStore
var _ AssetStore = (*MySQLStore)(nil)

// assetSortableColumns 素材列表可排序字段白名单（前端字段名 -> SQL 排序表达式）
var assetSortableColumns = map[string]string{
	"name":      "LOWER(CONVERT(name USING gbk))",
	"type":      "type",
	"size":      "size",
	"createdAt": "created_at",
	"updatedAt": "updated_at",
}

// ! ----- 标签相关 -----

// * 创建标签
func (s *MySQLStore) CreateTag(ctx context.Context, tag *model.AssetTag) error {
	return s.gormDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(tag).Error; err != nil {
			return err
		}

		for locale, i18n := range tag.I18n {
			err := tx.Exec("INSERT INTO asset_tag_i18n (tag_id, locale, name) VALUES (?, ?, ?)",
				tag.ID, locale, i18n.Name).Error
			if err != nil {
				return err
			}
		}
		return nil
	})
}

// queryTagIDsByKeyword 按标签名或任意 i18n 名模糊匹配标签 ID
func (s *MySQLStore) queryTagIDsByKeyword(ctx context.Context, keyword string) ([]int, error) {
	pattern := "%" + keyword + "%"
	i18nSub := s.gormDB.WithContext(ctx).
		Table("asset_tag_i18n").
		Select("tag_id").
		Where("name LIKE ?", pattern)

	var ids []int
	err := s.gormDB.WithContext(ctx).
		Model(&model.AssetTag{}).
		Where("name LIKE ? OR id IN (?)", pattern, i18nSub).
		Pluck("id", &ids).Error
	return ids, err
}

// * 获取标签列表
func (s *MySQLStore) ListTags(ctx context.Context, locale, keyword string, withCount bool) ([]model.AssetTag, error) {
	keyword = strings.TrimSpace(keyword)
	matchedByName := make(map[int]bool)
	matchedByAsset := make(map[int]bool)

	if keyword != "" {
		nameHits, err := s.queryTagIDsByKeyword(ctx, keyword)
		if err != nil {
			return nil, err
		}
		for _, id := range nameHits {
			matchedByName[id] = true
		}

		// 素材名命中时，返回其关联标签并标记 assetName
		var assetHits []int
		if err := s.gormDB.WithContext(ctx).
			Model(&model.DesignAsset{}).
			Where("name LIKE ?", "%"+keyword+"%").
			Pluck("id", &assetHits).Error; err != nil {
			return nil, err
		}
		if len(assetHits) > 0 {
			var tagHits []int
			if err := s.gormDB.WithContext(ctx).
				Table("design_asset_tags").
				Where("asset_id IN ?", assetHits).
				Pluck("tag_id", &tagHits).Error; err != nil {
				return nil, err
			}
			for _, id := range tagHits {
				matchedByAsset[id] = true
			}
		}
	}

	db := s.gormDB.WithContext(ctx).Model(&model.AssetTag{})
	if keyword != "" {
		ids := make([]int, 0, len(matchedByName)+len(matchedByAsset))
		for id := range matchedByName {
			ids = append(ids, id)
		}
		for id := range matchedByAsset {
			if !matchedByName[id] {
				ids = append(ids, id)
			}
		}
		if len(ids) == 0 {
			return []model.AssetTag{}, nil
		}
		db = db.Where("id IN ?", ids)
	}

	var tags []model.AssetTag
	err := db.Order("LOWER(CONVERT(name USING gbk)) ASC, id DESC").Find(&tags).Error
	if err != nil {
		return nil, err
	}

	if len(tags) == 0 {
		return []model.AssetTag{}, nil
	}

	tagIDs := make([]int, 0, len(tags))
	for _, t := range tags {
		tagIDs = append(tagIDs, t.ID)
	}

	type Record struct {
		TagID  int    `gorm:"column:tag_id"`
		Locale string `gorm:"column:locale"`
		Name   string `gorm:"column:name"`
	}
	var records []Record
	s.gormDB.WithContext(ctx).Table("asset_tag_i18n").Where("tag_id IN ?", tagIDs).Scan(&records)

	// 组装map
	recordMap := make(map[int][]Record)
	for _, r := range records {
		recordMap[r.TagID] = append(recordMap[r.TagID], r)
	}

	for i := range tags {
		var locales []string
		finalName := tags[i].Name
		for _, r := range recordMap[tags[i].ID] {
			locales = append(locales, r.Locale)
			if r.Locale == locale {
				finalName = r.Name
			}
		}
		tags[i].Locale = locales
		tags[i].Name = finalName

		if keyword != "" {
			if matchedByName[tags[i].ID] {
				matched := "tagName"
				tags[i].MatchedBy = &matched
			} else if matchedByAsset[tags[i].ID] {
				matched := "assetName"
				tags[i].MatchedBy = &matched
			}
		}
	}

	if withCount {
		type countRow struct {
			TagID int `gorm:"column:tag_id"`
			Count int `gorm:"column:asset_count"`
		}
		var rows []countRow
		if err := s.gormDB.WithContext(ctx).
			Table("design_asset_tags").
			Select("tag_id, COUNT(*) AS asset_count").
			Where("tag_id IN ?", tagIDs).
			Group("tag_id").
			Scan(&rows).Error; err != nil {
			return nil, err
		}
		counts := make(map[int]int, len(rows))
		for _, row := range rows {
			counts[row.TagID] = row.Count
		}
		for i := range tags {
			count := counts[tags[i].ID]
			tags[i].AssetCount = &count
		}
	}

	return tags, nil
}

// * 获取标签详情
func (s *MySQLStore) GetTagByID(ctx context.Context, id int, locale string) (*model.AssetTag, error) {
	var tag model.AssetTag
	err := s.gormDB.WithContext(ctx).First(&tag, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	type Record struct {
		Locale string `gorm:"column:locale"`
		Name   string `gorm:"column:name"`
	}
	var records []Record
	s.gormDB.WithContext(ctx).Table("asset_tag_i18n").Where("tag_id = ?", id).Scan(&records)

	tag.I18n = make(map[string]model.TagI18n)
	finalName := tag.Name
	for _, r := range records {
		tag.I18n[r.Locale] = model.TagI18n{Name: r.Name}
		tag.Locale = append(tag.Locale, r.Locale)
		if r.Locale == locale {
			finalName = r.Name
		}
	}
	tag.Name = finalName
	return &tag, nil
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

// * 统计引用该标签的素材数量
func (s *MySQLStore) CountAssetsByTag(ctx context.Context, tagID int) (int64, error) {
	var count int64
	err := s.gormDB.WithContext(ctx).
		Table("design_asset_tags").
		Where("tag_id = ?", tagID).
		Count(&count).Error
	return count, err
}

// * 列出引用该标签的素材（最多 limit 条）
func (s *MySQLStore) ListAssetsByTag(ctx context.Context, tagID int, limit int) ([]model.ReferenceSample, error) {
	samples := make([]model.ReferenceSample, 0)
	err := s.gormDB.WithContext(ctx).
		Table("design_asset_tags AS dat").
		Select("a.id AS id, a.name AS name").
		Joins("JOIN design_assets AS a ON a.id = dat.asset_id").
		Where("dat.tag_id = ?", tagID).
		Order("a.id DESC").
		Limit(limit).
		Scan(&samples).Error
	return samples, err
}

// * 更新标签
func (s *MySQLStore) UpdateTag(ctx context.Context, tag *model.AssetTag) error {
	return s.gormDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 先取旧 name（顺便确认记录存在），判断 name 是否变化
		var old model.AssetTag
		if err := tx.Select("id", "name").Where("id = ?", tag.ID).First(&old).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return err
		}
		nameChanged := old.Name != tag.Name

		updates := map[string]interface{}{
			"name": tag.Name,
		}
		res := tx.Model(&model.AssetTag{}).Where("id = ?", tag.ID).Updates(updates)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			var count int64
			tx.Model(&model.AssetTag{}).Where("id = ?", tag.ID).Count(&count)
			if count == 0 {
				return ErrNotFound
			}
		}

		if nameChanged || tag.I18n != nil {
			if err := tx.Exec("DELETE FROM asset_tag_i18n WHERE tag_id = ?", tag.ID).Error; err != nil {
				return err
			}
		}

		// 未传 i18n 时保留原有多语言数据，传了则整体覆盖
		if tag.I18n != nil {
			for locale, i18n := range tag.I18n {
				err := tx.Exec("INSERT INTO asset_tag_i18n (tag_id, locale, name) VALUES (?, ?, ?)",
					tag.ID, locale, i18n.Name).Error
				if err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// ! ----- 素材相关 -----

// * 创建素材
func (s *MySQLStore) CreateAsset(ctx context.Context, asset *model.DesignAsset) error {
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

		if len(asset.I18n) > 0 {
			for loc, i18n := range asset.I18n {
				tx.Exec("INSERT INTO design_asset_i18n (asset_id, locale, name) VALUES (?, ?, ?)", asset.ID, loc, i18n.Name)
			}
		}

		return nil
	})
}

// * 获取素材列表
func (s *MySQLStore) ListAssets(ctx context.Context, tagIDs []int, assetType, keyword, locale, tagMatch, searchFields string, page, size int, sortBy, sortOrder string) ([]model.DesignAsset, int, error) {
	db := s.gormDB.WithContext(ctx).Model(&model.DesignAsset{})

	// 构建基础过滤条件
	if assetType != "" {
		db = db.Where("type = ?", assetType)
	}

	keyword = strings.TrimSpace(keyword)
	if searchFields == "" {
		searchFields = "name"
	}
	searchName := strings.Contains(searchFields, "name")
	searchTag := strings.Contains(searchFields, "tag")

	// 命中标签：标签名或 i18n 名匹配关键词的标签 ID
	matchedTagIDs := []int{}
	matchedTagSet := make(map[int]bool)
	if keyword != "" && searchTag {
		ids, err := s.queryTagIDsByKeyword(ctx, keyword)
		if err != nil {
			return nil, 0, err
		}
		matchedTagIDs = ids
		for _, id := range ids {
			matchedTagSet[id] = true
		}
	}

	pattern := "%" + keyword + "%"
	if keyword != "" {
		switch {
		case searchName && searchTag:
			tagAssetSub := s.gormDB.WithContext(ctx).
				Table("design_asset_tags").
				Select("asset_id")
			if len(matchedTagIDs) > 0 {
				tagAssetSub = tagAssetSub.Where("tag_id IN ?", matchedTagIDs)
			} else {
				tagAssetSub = tagAssetSub.Where("1 = 0")
			}
			db = db.Where("name LIKE ? OR id IN (?)", pattern, tagAssetSub)
		case searchName:
			db = db.Where("name LIKE ?", pattern)
		case searchTag:
			if len(matchedTagIDs) == 0 {
				db = db.Where("1 = 0")
			} else {
				db = db.Where("id IN (?)", s.gormDB.WithContext(ctx).
					Table("design_asset_tags").
					Select("asset_id").
					Where("tag_id IN ?", matchedTagIDs))
			}
		}
	}

	// 处理标签过滤：tagMatch=any 取并集，默认 all 取交集
	if len(tagIDs) > 0 {
		if tagMatch == "any" {
			db = db.Where("id IN (?)", s.gormDB.WithContext(ctx).
				Table("design_asset_tags").
				Select("asset_id").
				Where("tag_id IN ?", tagIDs))
		} else {
			subQuery := s.gormDB.WithContext(ctx).
				Table("design_asset_tags").
				Select("asset_id").
				Where("tag_id IN ?", tagIDs).
				Group("asset_id").
				Having("COUNT(DISTINCT tag_id) = ?", len(tagIDs))
			db = db.Where("id IN (?)", subQuery)
		}
	}

	// 查询总数
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 查询当前页数据
	var assets []model.DesignAsset
	offset := (page - 1) * size
	orderBy := resolveOrderBy(sortBy, sortOrder, assetSortableColumns, "id", "LOWER(CONVERT(name USING gbk)) ASC, id DESC")
	if err := db.Order(orderBy).Limit(size).Offset(offset).Find(&assets).Error; err != nil {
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

	// 批量查I18n
	type Record struct {
		AssetID int    `gorm:"column:asset_id"`
		Locale  string `gorm:"column:locale"`
		Name    string `gorm:"column:name"`
	}
	var records []Record
	s.gormDB.WithContext(ctx).Table("design_asset_i18n").Where("asset_id IN ?", assetIDs).Scan(&records)

	recordMap := make(map[int][]Record)
	for _, r := range records {
		recordMap[r.AssetID] = append(recordMap[r.AssetID], r)
	}

	for i := range assets {
		if ids, ok := tagMap[assets[i].ID]; ok {
			assets[i].TagIDs = ids
		} else {
			assets[i].TagIDs = []int{}
		}

		var locales []string
		finalName := assets[i].Name
		for _, r := range recordMap[assets[i].ID] {
			locales = append(locales, r.Locale)
			if r.Locale == locale {
				finalName = r.Name
			}
		}
		assets[i].Locale = locales
		assets[i].Name = finalName

		if keyword != "" && searchTag && len(matchedTagSet) > 0 {
			var matchedIDs []int
			for _, tagID := range assets[i].TagIDs {
				if matchedTagSet[tagID] {
					matchedIDs = append(matchedIDs, tagID)
				}
			}
			assets[i].MatchedTagIDs = matchedIDs
		}
	}

	return assets, int(total), nil
}

// * 获取素材详情
func (s *MySQLStore) GetAssetByID(ctx context.Context, id int, locale string) (*model.DesignAsset, error) {
	var asset model.DesignAsset
	err := s.gormDB.WithContext(ctx).First(&asset, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	// 查TagIDs
	s.gormDB.WithContext(ctx).Table("design_asset_tags").Where("asset_id = ?", id).Pluck("tag_id", &asset.TagIDs)

	type Record struct {
		Locale string `gorm:"column:locale"`
		Name   string `gorm:"column:name"`
	}
	var records []Record
	s.gormDB.WithContext(ctx).Table("design_asset_i18n").Where("asset_id = ?", id).Scan(&records)

	asset.I18n = make(map[string]model.AssetI18n)
	finalName := asset.Name
	for _, r := range records {
		asset.I18n[r.Locale] = model.AssetI18n{Name: r.Name}
		asset.Locale = append(asset.Locale, r.Locale)
		if r.Locale == locale {
			finalName = r.Name
		}
	}
	asset.Name = finalName
	return &asset, nil
}

// * 删除素材
func (s *MySQLStore) DeleteAsset(ctx context.Context, id int) (bool, error) {
	res := s.gormDB.WithContext(ctx).Delete(&model.DesignAsset{}, id)
	return res.RowsAffected > 0, res.Error
}

// * 更新素材
func (s *MySQLStore) UpdateAsset(ctx context.Context, asset *model.DesignAsset) error {
	return s.gormDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 先取旧 name（顺便确认记录存在），判断 name 是否变化
		var old model.DesignAsset
		if err := tx.Select("id", "name").Where("id = ?", asset.ID).First(&old).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return err
		}
		nameChanged := old.Name != asset.Name

		// 更新主表
		// 为了避免误覆盖 created_at 时间，我们使用 map 来指定更新的字段
		updates := map[string]interface{}{
			"name":      asset.Name,
			"file_url":  asset.FileURL,
			"size":      asset.Size,
			"type":      asset.Type,
			"thumbnail": asset.Thumbnail,
		}

		if asset.Metadata != nil {
			updates["metadata"] = asset.Metadata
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

		if nameChanged || asset.I18n != nil {
			if err := tx.Table("design_asset_i18n").Where("asset_id = ?", asset.ID).Delete(nil).Error; err != nil {
				return err
			}
		}

		if asset.I18n != nil {
			for loc, i18n := range asset.I18n {
				if err := tx.Exec("INSERT INTO design_asset_i18n (asset_id, locale, name) VALUES (?, ?, ?)",
					asset.ID, loc, i18n.Name).Error; err != nil {
					return err
				}
			}
		}

		return nil
	})
}

// ! ----- 导入导出相关 -----
//#region

// * 批量取素材的多语言内容
func (s *MySQLStore) GetAssetI18nByIDs(ctx context.Context, ids []int) (map[int]map[string]model.AssetI18n, error) {
	result := make(map[int]map[string]model.AssetI18n, len(ids))
	if len(ids) == 0 {
		return result, nil
	}

	type Record struct {
		AssetID int    `gorm:"column:asset_id"`
		Locale  string `gorm:"column:locale"`
		Name    string `gorm:"column:name"`
	}
	var records []Record
	err := s.gormDB.WithContext(ctx).Table("design_asset_i18n").
		Where("asset_id IN ?", ids).Scan(&records).Error
	if err != nil {
		return nil, err
	}

	for _, r := range records {
		if result[r.AssetID] == nil {
			result[r.AssetID] = make(map[string]model.AssetI18n)
		}
		result[r.AssetID][r.Locale] = model.AssetI18n{Name: r.Name}
	}
	return result, nil
}

// * 按名称批量取标签
func (s *MySQLStore) ListTagsByNames(ctx context.Context, names []string) ([]model.AssetTag, error) {
	unique := make([]string, 0, len(names))
	seen := make(map[string]struct{}, len(names))
	for _, n := range names {
		n = strings.TrimSpace(n)
		if n == "" {
			continue
		}
		if _, ok := seen[n]; ok {
			continue
		}
		seen[n] = struct{}{}
		unique = append(unique, n)
	}
	if len(unique) == 0 {
		return []model.AssetTag{}, nil
	}

	var tags []model.AssetTag
	err := s.gormDB.WithContext(ctx).Where("name IN ?", unique).Find(&tags).Error
	if err != nil {
		return nil, err
	}
	return tags, nil
}

// * 批量取标签的多语言内容
func (s *MySQLStore) GetTagI18nByIDs(ctx context.Context, ids []int) (map[int]map[string]model.TagI18n, error) {
	result := make(map[int]map[string]model.TagI18n, len(ids))
	if len(ids) == 0 {
		return result, nil
	}

	type Record struct {
		TagID  int    `gorm:"column:tag_id"`
		Locale string `gorm:"column:locale"`
		Name   string `gorm:"column:name"`
	}
	var records []Record
	err := s.gormDB.WithContext(ctx).Table("asset_tag_i18n").
		Where("tag_id IN ?", ids).Scan(&records).Error
	if err != nil {
		return nil, err
	}

	for _, r := range records {
		if result[r.TagID] == nil {
			result[r.TagID] = make(map[string]model.TagI18n)
		}
		result[r.TagID][r.Locale] = model.TagI18n{Name: r.Name}
	}
	return result, nil
}

// * 事务内批量创建标签（含多语言）
func (s *MySQLStore) CreateTagsBatch(ctx context.Context, tags []*model.AssetTag) error {
	if len(tags) == 0 {
		return nil
	}
	return s.gormDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, tag := range tags {
			if err := tx.Create(tag).Error; err != nil {
				return err
			}
			for locale, i18n := range tag.I18n {
				if err := tx.Exec("INSERT INTO asset_tag_i18n (tag_id, locale, name) VALUES (?, ?, ?)",
					tag.ID, locale, i18n.Name).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// * 按 ID 集合取素材（含标签与多语言装配）
func (s *MySQLStore) ListAssetsByIDs(ctx context.Context, ids []int) ([]model.DesignAsset, error) {
	if len(ids) == 0 {
		return []model.DesignAsset{}, nil
	}

	var assets []model.DesignAsset
	if err := s.gormDB.WithContext(ctx).
		Where("id IN ?", ids).
		Order("id ASC").
		Find(&assets).Error; err != nil {
		return nil, err
	}
	if len(assets) == 0 {
		return []model.DesignAsset{}, nil
	}

	assetIDs := make([]int, 0, len(assets))
	for _, a := range assets {
		assetIDs = append(assetIDs, a.ID)
	}

	type AssetTagRelation struct {
		AssetID int `gorm:"column:asset_id"`
		TagID   int `gorm:"column:tag_id"`
	}
	var relations []AssetTagRelation
	if err := s.gormDB.WithContext(ctx).
		Table("design_asset_tags").
		Select("asset_id", "tag_id").
		Where("asset_id IN ?", assetIDs).
		Scan(&relations).Error; err != nil {
		return nil, err
	}

	tagMap := make(map[int][]int)
	for _, rel := range relations {
		tagMap[rel.AssetID] = append(tagMap[rel.AssetID], rel.TagID)
	}

	type Record struct {
		AssetID int    `gorm:"column:asset_id"`
		Locale  string `gorm:"column:locale"`
		Name    string `gorm:"column:name"`
	}
	var records []Record
	if err := s.gormDB.WithContext(ctx).
		Table("design_asset_i18n").
		Where("asset_id IN ?", assetIDs).
		Scan(&records).Error; err != nil {
		return nil, err
	}

	recordMap := make(map[int][]Record)
	for _, r := range records {
		recordMap[r.AssetID] = append(recordMap[r.AssetID], r)
	}

	for i := range assets {
		if ids, ok := tagMap[assets[i].ID]; ok {
			assets[i].TagIDs = ids
		} else {
			assets[i].TagIDs = []int{}
		}

		locales := make([]string, 0)
		for _, r := range recordMap[assets[i].ID] {
			locales = append(locales, r.Locale)
		}
		assets[i].Locale = locales
	}

	return assets, nil
}

// * 事务内批量导入素材（标签名解析、素材落库、关联与多语言一次提交）
func (s *MySQLStore) CreateAssetsImport(ctx context.Context, rows []model.AssetImportRow, autoCreateTags bool) ([]string, error) {
	if len(rows) == 0 {
		return nil, nil
	}

	var createdTags []string
	err := s.gormDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		createdTags = nil

		// * 1. 收集并解析标签
		tagNames := make([]string, 0)
		for _, row := range rows {
			for _, n := range row.TagNames {
				n = strings.TrimSpace(n)
				if n == "" {
					continue
				}
				tagNames = append(tagNames, n)
			}
		}

		tagIDByName := make(map[string]int, len(tagNames))
		if len(tagNames) > 0 {
			var existing []model.AssetTag
			if err := tx.Where("name IN ?", tagNames).Find(&existing).Error; err != nil {
				return err
			}
			for _, t := range existing {
				tagIDByName[t.Name] = t.ID
			}

			// 缺失标签：按开关决定自动创建还是报错
			missing := make([]model.AssetTag, 0)
			seen := make(map[string]struct{}, len(tagNames))
			for _, n := range tagNames {
				if _, ok := seen[n]; ok {
					continue
				}
				seen[n] = struct{}{}
				if _, ok := tagIDByName[n]; ok {
					continue
				}
				if !autoCreateTags {
					return ErrTagNotFound
				}
				missing = append(missing, model.AssetTag{Name: n})
			}
			for i := range missing {
				if err := tx.Create(&missing[i]).Error; err != nil {
					return err
				}
				tagIDByName[missing[i].Name] = missing[i].ID
				createdTags = append(createdTags, missing[i].Name)
			}
		}

		// * 2. 逐条创建素材
		for _, row := range rows {
			asset := row.Asset
			if asset == nil {
				continue
			}

			asset.TagIDs = nil
			for _, n := range row.TagNames {
				n = strings.TrimSpace(n)
				if id, ok := tagIDByName[n]; ok {
					asset.TagIDs = append(asset.TagIDs, id)
				}
			}

			if err := tx.Create(asset).Error; err != nil {
				return err
			}

			if len(asset.TagIDs) > 0 {
				relations := make([]map[string]interface{}, 0, len(asset.TagIDs))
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

			for loc, i18n := range asset.I18n {
				if err := tx.Exec("INSERT INTO design_asset_i18n (asset_id, locale, name) VALUES (?, ?, ?)",
					asset.ID, loc, i18n.Name).Error; err != nil {
					return err
				}
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}
	return createdTags, nil
}
//#endregion
