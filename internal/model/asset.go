package model

import "time"

// AssetCategory 对应数据库 asset_categories 表
type AssetCategory struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Color       string    `json:"color"`
	Description *string   `json:"description"`
	ModeKey     string    `json:"modeKey"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// DesignAsset 对应数据库 design_assets 表
type DesignAsset struct {
	ID         int       `json:"id"`
	CategoryID int       `json:"categoryId"`
	Name       string    `json:"name"`
	FilePath   string    `json:"filePath"`
	FileName   string    `json:"fileName"`
	FileSize   *int64    `json:"fileSize"`
	Type       string    `json:"type"`
	Thumbnail  *string   `json:"thumbnail"`
	MetaData   *string   `json:"metaData"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
