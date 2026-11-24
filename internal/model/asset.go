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
}

type AssetI18n struct {
	Name string `json:"name"`
}
