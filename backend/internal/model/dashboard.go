package model

type DashboardStats struct {
	AssetCount    int `json:"assetCount"`
	TagCount      int `json:"tagCount"`
	MaterialCount int `json:"materialCount"`
	CategoryCount int `json:"categoryCount"`
}
