package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"goserver/internal/model"
)

// ! ----- 材料域导入导出包 -----
//#region

const (
	// MaterialPackageSheetName 材料数据表 Sheet 名
	MaterialPackageSheetName = "材料"
	// MaterialPackageWorkbookName 包内 Excel 文件名
	MaterialPackageWorkbookName = "materials.xlsx"
	// maxMaterialNameLength 材料名称最大长度（对齐数据库字段长度）
	maxMaterialNameLength = 255
	// maxMaterialBrandLength 品牌最大长度
	maxMaterialBrandLength = 100
)

// materialPackageColumns 材料导出列
var materialPackageColumns = []PackageColumn{
	{Key: "name", Title: "材料名称", Aliases: []string{"名称", "name"}},
	{Key: "category", Title: "分类", Aliases: []string{"分类名称", "category", "categoryName"}},
	{Key: "brand", Title: "品牌", Aliases: []string{"brand"}},
	{Key: "thicknessMm", Title: "厚度(mm)", Aliases: []string{"厚度", "thickness"}},
	{Key: "characteristics", Title: "特性描述", Aliases: []string{"特性", "characteristics"}},
	{Key: "features", Title: "特性标签", Aliases: []string{"特性", "features"}},
	{Key: "stableMaterialId", Title: "稳定ID", Aliases: []string{"stableMaterialId"}},
	{Key: "locale", Title: "语言", Aliases: []string{"locale"}},
	{Key: "createdAt", Title: "创建时间", Aliases: []string{"createdAt"}},
	{Key: "updatedAt", Title: "更新时间", Aliases: []string{"updatedAt"}},
}

// materialPackageNotes 包内说明的列说明
var materialPackageNotes = []string{
	"材料名称    必填，最长 255 个字符",
	"分类        必填，填已有的分类名称；二级分类可写成「一级分类/二级分类」",
	"品牌        选填，最长 100 个字符",
	"厚度(mm)    选填，数字",
	"特性描述    选填，自由文本",
	"特性标签    选填，多个特性用英文逗号分隔，填已有的特性名称",
	"稳定ID      选填，导入时留空则由系统生成",
	"说明：工艺方案（scheme）暂不支持通过导入包维护，请在材料详情中配置。",
}

// MaterialExportQuery 材料包导出查询条件
type MaterialExportQuery struct {
	Scope     string
	IDs       []int
	Page      int
	Size      int
	CategoryID int
	Keyword   string
	Locale    string
	SortBy    string
	SortOrder string
	Fields    []string
}

// MaterialExportPlan 材料导出计划
type MaterialExportPlan struct {
	Materials []model.Material
	Columns   []PackageColumn
	// CategoryNames 分类 ID -> 名称
	CategoryNames map[int]string
	// FeatureNames 特性 ID -> 内容
	FeatureNames map[int]string
	I18nMap      map[int]map[string]model.MaterialI18n
}

// PrepareMaterialExport 收集并校验导出内容
func (s *MaterialService) PrepareMaterialExport(ctx context.Context, q MaterialExportQuery) (*MaterialExportPlan, error) {
	var materials []model.Material

	switch q.Scope {
	case "selected":
		if len(q.IDs) == 0 {
			return nil, errors.New("未选择要导出的材料")
		}
		all, err := s.collectAllMaterials(ctx, q)
		if err != nil {
			return nil, err
		}
		selected := make(map[int]struct{}, len(q.IDs))
		for _, id := range q.IDs {
			selected[id] = struct{}{}
		}
		filtered := make([]model.Material, 0, len(q.IDs))
		for _, m := range all {
			if _, ok := selected[m.ID]; ok {
				filtered = append(filtered, m)
			}
		}
		materials = filtered
	case "all":
		all, err := s.collectAllMaterials(ctx, q)
		if err != nil {
			return nil, err
		}
		materials = all
	default:
		items, _, err := s.ListMaterials(ctx, q.CategoryID, q.Keyword, "", q.Page, q.Size, q.SortBy, q.SortOrder)
		if err != nil {
			return nil, err
		}
		materials = items
	}

	if len(materials) > maxExportRows {
		return nil, fmt.Errorf("导出条数超过上限 %d 条，请缩小筛选范围后重试", maxExportRows)
	}

	// 分类名称
	categories, err := s.categoryStore.ListAllCategories(ctx, "", false)
	if err != nil {
		return nil, err
	}
	categoryNames := map[int]string{}
	for _, c := range categories {
		categoryNames[c.ID] = c.Name
		for _, child := range c.Children {
			categoryNames[child.ID] = child.Name
		}
	}

	// 特性名称
	features, err := s.listAllFeatures(ctx)
	if err != nil {
		return nil, err
	}
	featureNames := map[int]string{}
	for _, f := range features {
		featureNames[f.ID] = f.Content
	}

	ids := make([]int, 0, len(materials))
	for _, m := range materials {
		ids = append(ids, m.ID)
	}
	i18nMap, err := s.store.GetMaterialI18nByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}

	return &MaterialExportPlan{
		Materials:     materials,
		Columns:       resolveExportColumns(q.Fields, materialPackageColumns),
		CategoryNames: categoryNames,
		FeatureNames:  featureNames,
		I18nMap:       i18nMap,
	}, nil
}

// collectAllMaterials 拉取全部筛选结果
func (s *MaterialService) collectAllMaterials(ctx context.Context, q MaterialExportQuery) ([]model.Material, error) {
	var all []model.Material
	page := 1
	size := 100
	for {
		items, total, err := s.ListMaterials(ctx, q.CategoryID, q.Keyword, "", page, size, q.SortBy, q.SortOrder)
		if err != nil {
			return nil, err
		}
		all = append(all, items...)
		if len(all) > maxExportRows {
			return nil, fmt.Errorf("导出条数超过上限 %d 条，请缩小筛选范围后重试", maxExportRows)
		}
		if len(items) < size || len(all) >= total {
			break
		}
		page++
	}
	return all, nil
}

// listAllFeatures 拉取全部材料特性
func (s *MaterialService) listAllFeatures(ctx context.Context) ([]model.MaterialFeature, error) {
	var all []model.MaterialFeature
	page := 1
	size := 100
	for {
		items, total, err := s.featureStore.ListFeatures(ctx, "", "", page, size, "", "", false)
		if err != nil {
			return nil, err
		}
		all = append(all, items...)
		if len(items) < size || len(all) >= total {
			break
		}
		page++
	}
	return all, nil
}

// WriteMaterialPackage 按计划写出材料包（ZIP）
func (s *MaterialService) WriteMaterialPackage(ctx context.Context, plan *MaterialExportPlan, w io.Writer) error {
	rows := make([][]any, 0, len(plan.Materials))
	i18nRows := make([]PackageI18nRow, 0)

	for _, m := range plan.Materials {
		row := make([]any, 0, len(plan.Columns))
		for _, c := range plan.Columns {
			switch c.Key {
			case "name":
				row = append(row, m.Name)
			case "category":
				row = append(row, plan.CategoryNames[m.CategoryID])
			case "brand":
				row = append(row, derefString(m.Brand))
			case "thicknessMm":
				if m.ThicknessMm != nil {
					row = append(row, *m.ThicknessMm)
				} else {
					row = append(row, "")
				}
			case "characteristics":
				row = append(row, derefString(m.Characteristics))
			case "features":
				names := make([]string, 0, len(m.FeatureIDs))
				for _, id := range m.FeatureIDs {
					if n, ok := plan.FeatureNames[id]; ok {
						names = append(names, n)
					}
				}
				row = append(row, strings.Join(names, ","))
			case "stableMaterialId":
				row = append(row, derefString(m.StableMaterialID))
			case "locale":
				row = append(row, joinLocaleList(m.Locale))
			case "createdAt":
				row = append(row, formatPackageTime(m.CreatedAt))
			case "updatedAt":
				row = append(row, formatPackageTime(m.UpdatedAt))
			}
		}
		rows = append(rows, row)

		for locale, i18n := range plan.I18nMap[m.ID] {
			i18nRows = append(i18nRows, PackageI18nRow{Key: m.Name, Locale: locale, Value: i18n.Name})
		}
	}

	return WritePackage(w, PackageWriteOptions{
		WorkbookName: MaterialPackageWorkbookName,
		SheetName:    MaterialPackageSheetName,
		Columns:      plan.Columns,
		Rows:         rows,
		I18nRows:     i18nRows,
		Readme:       packageReadme("材料导入导出包说明", materialPackageNotes),
	})
}

// derefString 解引用字符串指针
func derefString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// materialImportDraft 材料导入行
type materialImportDraft struct {
	rowNumber  int
	name       string
	category   string
	brand      string
	thickness  string
	characteristics string
	features   []string
	stableID   string
	i18n       map[string]model.MaterialI18n
	categoryID int
	featureIDs []int
	issues     []PackageImportIssue
}

// materialImportPlan 材料导入解析结果
type materialImportPlan struct {
	drafts      []*materialImportDraft
	missingRefs []string
}

// buildMaterialImportPlan 解析并校验材料包
func (s *MaterialService) buildMaterialImportPlan(ctx context.Context, workbook []byte) (*materialImportPlan, error) {
	sheet, err := ParsePackageSheet(workbook, MaterialPackageSheetName, materialPackageColumns)
	if err != nil {
		return nil, err
	}
	if len(sheet.Rows) == 0 {
		return nil, errors.New("材料表没有数据行")
	}

	// 分类索引：支持「一级/二级」与纯名称
	categories, err := s.categoryStore.ListAllCategories(ctx, "", false)
	if err != nil {
		return nil, err
	}
	categoryByName := map[string]int{}
	for _, c := range categories {
		categoryByName[c.Name] = c.ID
		for _, child := range c.Children {
			categoryByName[c.Name+"/"+child.Name] = child.ID
			if _, exists := categoryByName[child.Name]; !exists {
				categoryByName[child.Name] = child.ID
			}
		}
	}

	// 特性索引
	features, err := s.listAllFeatures(ctx)
	if err != nil {
		return nil, err
	}
	featureByContent := map[string]int{}
	for _, f := range features {
		if _, exists := featureByContent[f.Content]; !exists {
			featureByContent[f.Content] = f.ID
		}
	}

	plan := &materialImportPlan{}
	missing := make([]string, 0)
	missingSeen := map[string]struct{}{}
	seen := map[string]struct{}{}

	for i, row := range sheet.Rows {
		draft := &materialImportDraft{
			rowNumber:        sheet.RowNumbers[i],
			name:             sheet.Cell(row, "name"),
			category:         sheet.Cell(row, "category"),
			brand:            sheet.Cell(row, "brand"),
			thickness:        sheet.Cell(row, "thicknessMm"),
			characteristics:  sheet.Cell(row, "characteristics"),
			stableID:         sheet.Cell(row, "stableMaterialId"),
			i18n:             map[string]model.MaterialI18n{},
		}
		draft.features = splitPackageList(sheet.Cell(row, "features"))

		if draft.name == "" {
			draft.issues = append(draft.issues, PackageImportIssue{Field: "材料名称", Message: "不能为空"})
		} else if len([]rune(draft.name)) > maxMaterialNameLength {
			draft.issues = append(draft.issues, PackageImportIssue{Field: "材料名称", Message: fmt.Sprintf("不超过 %d 个字符", maxMaterialNameLength)})
		} else if _, dup := seen[draft.name]; dup {
			draft.issues = append(draft.issues, PackageImportIssue{Field: "材料名称", Message: "包内重复"})
		} else {
			seen[draft.name] = struct{}{}
		}

		// 分类
		if draft.category == "" {
			draft.issues = append(draft.issues, PackageImportIssue{Field: "分类", Message: "不能为空"})
		} else if id, ok := categoryByName[draft.category]; ok {
			draft.categoryID = id
		} else {
			draft.issues = append(draft.issues, PackageImportIssue{Field: "分类", Message: "系统中不存在该分类：" + draft.category})
			if _, dup := missingSeen[draft.category]; !dup {
				missingSeen[draft.category] = struct{}{}
				missing = append(missing, "分类："+draft.category)
			}
		}

		// 品牌长度
		if len([]rune(draft.brand)) > maxMaterialBrandLength {
			draft.issues = append(draft.issues, PackageImportIssue{Field: "品牌", Message: fmt.Sprintf("不超过 %d 个字符", maxMaterialBrandLength)})
		}

		// 厚度
		if draft.thickness != "" {
			if _, err := strconv.ParseFloat(draft.thickness, 64); err != nil {
				draft.issues = append(draft.issues, PackageImportIssue{Field: "厚度(mm)", Message: "必须是数字"})
			}
		}

		// 特性标签
		for _, name := range draft.features {
			if id, ok := featureByContent[name]; ok {
				draft.featureIDs = append(draft.featureIDs, id)
				continue
			}
			draft.issues = append(draft.issues, PackageImportIssue{Field: "特性标签", Message: "系统中不存在该特性：" + name})
			if _, dup := missingSeen[name]; !dup {
				missingSeen[name] = struct{}{}
				missing = append(missing, "特性："+name)
			}
		}

		for locale, value := range sheet.I18n[draft.name] {
			draft.i18n[locale] = model.MaterialI18n{Name: value}
		}

		plan.drafts = append(plan.drafts, draft)
	}

	plan.missingRefs = missing
	return plan, nil
}

// PreviewMaterialImport 预览材料包（不写库）
func (s *MaterialService) PreviewMaterialImport(ctx context.Context, data []byte) (*PackageImportPreview, error) {
	_, workbook, err := readPackage(data)
	if err != nil {
		return nil, err
	}

	plan, err := s.buildMaterialImportPlan(ctx, workbook)
	if err != nil {
		return nil, err
	}

	rows := make([]PackageImportRowPreview, 0, len(plan.drafts))
	for _, d := range plan.drafts {
		status := "valid"
		if len(d.issues) > 0 {
			status = "invalid"
		}
		rows = append(rows, PackageImportRowPreview{
			RowNumber: d.rowNumber,
			Name:      d.name,
			Status:    status,
			Issues:    d.issues,
		})
	}

	return buildImportPreview(rows, plan.missingRefs), nil
}

// ImportMaterials 导入材料包：单事务写入，任一行失败整批回滚
func (s *MaterialService) ImportMaterials(ctx context.Context, data []byte) (*PackageImportResult, error) {
	_, workbook, err := readPackage(data)
	if err != nil {
		return nil, err
	}

	plan, err := s.buildMaterialImportPlan(ctx, workbook)
	if err != nil {
		return nil, err
	}

	invalid := 0
	for _, d := range plan.drafts {
		if len(d.issues) > 0 {
			invalid++
		}
	}
	if invalid > 0 {
		return nil, fmt.Errorf("有 %d 行数据校验未通过，请修正后重新导入", invalid)
	}

	rows := make([]model.MaterialImportRow, 0, len(plan.drafts))
	for _, d := range plan.drafts {
		material := &model.Material{
			Name:            d.name,
			CategoryID:      d.categoryID,
			Source:          "user",
			I18n:            d.i18n,
		}
		if d.brand != "" {
			brand := d.brand
			material.Brand = &brand
		}
		if d.characteristics != "" {
			characteristics := d.characteristics
			material.Characteristics = &characteristics
		}
		if d.thickness != "" {
			if v, err := strconv.ParseFloat(d.thickness, 64); err == nil {
				material.ThicknessMm = &v
			}
		}
		if d.stableID != "" {
			stable := d.stableID
			material.StableMaterialID = &stable
		}

		rows = append(rows, model.MaterialImportRow{
			Material:   material,
			FeatureIDs: d.featureIDs,
		})
	}

	if err := s.store.CreateMaterialsImport(ctx, rows); err != nil {
		return nil, err
	}

	result := &PackageImportResult{
		Created:     len(rows),
		CreatedRefs: []string{},
		IDs:         make([]string, 0, len(rows)),
	}
	for _, r := range rows {
		if r.Material != nil {
			result.IDs = append(result.IDs, strconv.Itoa(r.Material.ID))
		}
	}
	return result, nil
}

// BuildMaterialImportTemplate 生成材料示例包
func BuildMaterialImportTemplate() ([]byte, error) {
	sample := [][]any{
		{"示例材料一", "背景", "品牌A", 1.5, "防火等级 A", "阻燃,防水", "", "zh", "2026-01-01 10:00:00", "2026-01-01 10:00:00"},
		{"Example Material 2", "纹理/木纹", "", "", "", "", "", "zh,en", "2026-01-02 10:00:00", "2026-01-02 10:00:00"},
	}
	sampleI18n := []PackageI18nRow{
		{Key: "示例材料一", Locale: "en", Value: "Sample Material 1"},
	}
	return BuildPackageTemplate(MaterialPackageWorkbookName, MaterialPackageSheetName, materialPackageColumns, sample, sampleI18n,
		packageReadme("材料导入导出包说明", materialPackageNotes))
}

//#endregion