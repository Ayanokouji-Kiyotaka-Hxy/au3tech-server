package model

import "time"

// AssetTag 对应数据库 asset_tags 表 标签实体
type AssetTag struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// DesignAsset 对应数据库 design_assets 表 素材实体
type DesignAsset struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	TagIDs    []int     `json:"tagIds"`
	FileURL   string    `json:"fileURL"`
	Size      *int64    `json:"size"`
	Type      string    `json:"type"`
	Thumbnail *string   `json:"thumbnail"`
	Metadata  *string   `json:"metadata"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
