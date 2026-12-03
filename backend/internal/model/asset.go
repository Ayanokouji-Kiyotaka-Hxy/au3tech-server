package model

import (
	"encoding/json"
	"time"
)

// AssetTag 对应数据库 asset_tags 表 标签实体
type AssetTag struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`

	Locale []string           `json:"locale" gorm:"-"`
	I18n   map[string]TagI18n `json:"i18n" gorm:"-"`

	// 仅在 withCount=true 时返回
	AssetCount *int `json:"assetCount,omitempty" gorm:"-"`
	// 仅在 keyword 非空时返回：tagName / assetName
	MatchedBy *string `json:"matchedBy,omitempty" gorm:"-"`
}

type TagI18n struct {
	Name string `json:"name"`
}

// DesignAsset 对应数据库 design_assets 表 素材实体
type DesignAsset struct {
	ID        int             `json:"id"`
	Name      string          `json:"name"`
	FileURL   string          `json:"fileURL"`
	Size      *int64          `json:"size"`
	Type      string          `json:"type"`
	Thumbnail *string         `json:"thumbnail"`
	Metadata  json.RawMessage `json:"metadata"`
	CreatedAt time.Time       `json:"createdAt"`
	UpdatedAt time.Time       `json:"updatedAt"`

	TagIDs []int `json:"tagIds" gorm:"-"`

	Locale []string             `json:"locale" gorm:"-"`
	I18n   map[string]AssetI18n `json:"i18n" gorm:"-"`

	// 仅在 searchFields 包含 tag 且 keyword 非空时返回命中的标签 ID
	MatchedTagIDs []int `json:"matchedTagIds,omitempty" gorm:"-"`
}

type AssetI18n struct {
	Name string `json:"name"`
}

// AssetImportRow 导入包中的一行素材。
// 标签以名称给出，事务内解析为标签 ID（不存在时按开关自动创建）。
type AssetImportRow struct {
	Asset    *DesignAsset
	TagNames []string
}
