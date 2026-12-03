package model

import (
	"encoding/json"
	"time"
)

// ! ----- 分类 material_categories -----
type MaterialCategory struct {
	ID        int       `json:"id"`
	ParentID  *int      `json:"parentId"`
	Slug      string    `json:"slug" gorm:"default:(-)"`
	Source    string    `json:"source"`
	Name      string    `json:"name"`
	SortOrder int       `json:"sortOrder"`
	VendorKey *string   `json:"vendorKey" gorm:"column:vendor_category_key"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`

	Locale   []string                `json:"locale" gorm:"-"`
	I18n     map[string]CategoryI18n `json:"i18n" gorm:"-"`
	Children []*MaterialCategory     `json:"children,omitempty" gorm:"-"`

	// 仅在 withCount=true 时返回：
	// MaterialCount 该分类及其所有后代分类关联的材料数合计（子树累计）
	MaterialCount *int `json:"materialCount,omitempty" gorm:"-"`
	// DirectMaterialCount 该分类直接关联的材料数（不含子分类），与删除校验口径一致
	DirectMaterialCount *int `json:"directMaterialCount,omitempty" gorm:"-"`
}

// ! ----- 材料分类多语言类容 -----
type CategoryI18n struct {
	Name string `json:"name"`
}

// ! ----- 材料特性 material_features -----
type MaterialFeature struct {
	ID        int       `json:"id"`
	Content   string    `json:"content"`
	IconURL   *string   `json:"iconUrl"`
	DetailURL *string   `json:"detailUrl"`
	SortOrder int       `json:"sortOrder"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`

	Locale      []string               `json:"locale" gorm:"-"`
	I18n        map[string]FeatureI18n `json:"i18n" gorm:"-"`
	Description *string                `json:"description" gorm:"-"`

	// 仅在 withCount=true 时返回：引用该特性的材料数
	MaterialCount *int `json:"materialCount,omitempty" gorm:"-"`
}

// ! ----- 材料特性多语言内容 -----
type FeatureI18n struct {
	Content     string  `json:"content"`
	Description *string `json:"description"`
}

// ! ----- 材料实体 materials -----
type Material struct {
	ID               int       `json:"id"`
	StableMaterialID *string   `json:"stableMaterialId"`
	CategoryID       int       `json:"categoryId"`
	Source           string    `json:"source"`
	Name             string    `json:"name"`
	SearchText       *string   `json:"searchText"`
	Remark           *string   `json:"remark"`
	PurchaseURL      *string   `json:"purchaseURL"`
	Brand            *string   `json:"brand"`
	CoverImageRef    *string   `json:"coverImageRef"`
	ThicknessMm      *float64  `json:"thicknessMm"`
	Characteristics  *string   `json:"characteristics"`
	CreatedAt        time.Time `json:"createdAt"`
	UpdatedAt        time.Time `json:"updatedAt"`

	FeatureIDs  []int            `json:"featureIds" gorm:"-"`        // 多对多关联
	Schemes     []MaterialScheme `json:"schemes,omitempty" gorm:"-"` // 嵌套方案
	SchemeCount int              `json:"schemeCount" gorm:"-"`       // 仅用于列表统计，数据库无此列

	Locale []string                `json:"locale" gorm:"-"`
	I18n   map[string]MaterialI18n `json:"i18n" gorm:"-"` // key 为 locale, value 为名称
}

// ! ----- 材料实体多语言内容 -----
type MaterialI18n struct {
	Name string `json:"name"`
}

// MaterialImportRow 材料导入包中的一行（特性以名称给出，事务内解析为 ID）
type MaterialImportRow struct {
	Material   *Material
	FeatureIDs []int
}

// ! ----- 工艺方案 material_schemes -----
type MaterialScheme struct {
	ID                     int               `json:"id"`
	MaterialID             int               `json:"materialId"`
	StableSchemeID         *string           `json:"stableSchemeId"`
	SchemeName             *string           `json:"schemeName"`
	MachineID              string            `json:"machineId"`
	ModeID                 string            `json:"modeId"`
	ProcessType            *string           `json:"processType"`
	LaserType              *string           `json:"laserType"`
	IsDefault              bool              `json:"isDefault"`
	ParamsList             []json.RawMessage `json:"paramsList"`
	EffectImageRef         *string           `json:"effectImageRef"`
	MaterialTestMatrixJSON *string           `json:"materialTestMatrixJson"`
	CreatedAt              time.Time         `json:"createdAt"`
	UpdatedAt              time.Time         `json:"updatedAt"`
}
