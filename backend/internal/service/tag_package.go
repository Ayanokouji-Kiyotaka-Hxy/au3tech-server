package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strconv"

	"goserver/internal/model"
)

// ! ----- 素材标签域导入导出包 -----
//#region

const (
	// TagPackageSheetName 标签数据表 Sheet 名
	TagPackageSheetName = "标签"
	// TagPackageWorkbookName 包内 Excel 文件名
	TagPackageWorkbookName = "tags.xlsx"
	// maxTagNameLength 标签名最大长度（对齐数据库字段长度）
	maxTagNameLength = 50
)

// tagPackageColumns 标签导出列
var tagPackageColumns = []PackageColumn{
	{Key: "name", Title: "标签名", Aliases: []string{"名称", "name"}},
	{Key: "assetCount", Title: "素材数", Aliases: []string{"素材数量", "assetCount"}},
	{Key: "locale", Title: "语言", Aliases: []string{"locale"}},
	{Key: "createdAt", Title: "创建时间", Aliases: []string{"createdAt"}},
	{Key: "updatedAt", Title: "更新时间", Aliases: []string{"updatedAt"}},
}

// tagPackageNotes 包内说明的列说明
var tagPackageNotes = []string{
	"标签名      必填，最长 50 个字符；导入时若系统中已存在则校验失败",
	"素材数      导出参考信息，导入时忽略",
	"语言        导出参考信息，导入时忽略（多语言请填写 i18n 表）",
}

// TagExportQuery 标签包导出查询条件
type TagExportQuery struct {
	// Scope 导出范围：current 当前页 / all 全部筛选结果 / selected 选中行
	Scope string
	// IDs 选中行导出的标签 ID
	IDs []int
	// Page 当前页码（Scope=current 时生效）
	Page int
	// Size 每页条数（Scope=current 时生效）
	Size int
	// Keyword 关键词筛选
	Keyword string
	// Fields 导出列（顺序即列序）
	Fields []string
}

// TagExportPlan 标签导出计划
type TagExportPlan struct {
	Tags    []model.AssetTag
	Columns []PackageColumn
	I18nMap map[int]map[string]model.TagI18n
}

// PrepareTagExport 收集并校验导出内容
func (s *AssetService) PrepareTagExport(ctx context.Context, q TagExportQuery) (*TagExportPlan, error) {
	tags, err := s.store.ListTags(ctx, "", q.Keyword, true)
	if err != nil {
		return nil, err
	}

	if q.Scope == "selected" {
		if len(q.IDs) == 0 {
			return nil, errors.New("未选择要导出的标签")
		}
		selected := make(map[int]struct{}, len(q.IDs))
		for _, id := range q.IDs {
			selected[id] = struct{}{}
		}
		filtered := make([]model.AssetTag, 0, len(q.IDs))
		for _, t := range tags {
			if _, ok := selected[t.ID]; ok {
				filtered = append(filtered, t)
			}
		}
		tags = filtered
	} else if q.Scope == "current" {
		// 标签列表在前端分页，这里按页码/页长裁剪
		page := q.Page
		if page < 1 {
			page = 1
		}
		size := q.Size
		if size < 1 {
			size = 20
		}
		start := (page - 1) * size
		if start >= len(tags) {
			return nil, errors.New("当前页没有可导出的标签")
		}
		end := start + size
		if end > len(tags) {
			end = len(tags)
		}
		tags = tags[start:end]
	}

	if len(tags) > maxExportRows {
		return nil, fmt.Errorf("导出条数超过上限 %d 条，请缩小筛选范围后重试", maxExportRows)
	}

	ids := make([]int, 0, len(tags))
	for _, t := range tags {
		ids = append(ids, t.ID)
	}
	i18nMap, err := s.store.GetTagI18nByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}

	return &TagExportPlan{
		Tags:    tags,
		Columns: resolveExportColumns(q.Fields, tagPackageColumns),
		I18nMap: i18nMap,
	}, nil
}

// WriteTagPackage 按计划写出标签包（ZIP）
func (s *AssetService) WriteTagPackage(ctx context.Context, plan *TagExportPlan, w io.Writer) error {
	rows := make([][]any, 0, len(plan.Tags))
	i18nRows := make([]PackageI18nRow, 0)

	for _, t := range plan.Tags {
		row := make([]any, 0, len(plan.Columns))
		for _, c := range plan.Columns {
			switch c.Key {
			case "name":
				row = append(row, t.Name)
			case "assetCount":
				if t.AssetCount != nil {
					row = append(row, *t.AssetCount)
				} else {
					row = append(row, "")
				}
			case "locale":
				row = append(row, joinLocaleList(t.Locale))
			case "createdAt":
				row = append(row, formatPackageTime(t.CreatedAt))
			case "updatedAt":
				row = append(row, formatPackageTime(t.UpdatedAt))
			}
		}
		rows = append(rows, row)

		for locale, i18n := range plan.I18nMap[t.ID] {
			i18nRows = append(i18nRows, PackageI18nRow{Key: t.Name, Locale: locale, Value: i18n.Name})
		}
	}

	return WritePackage(w, PackageWriteOptions{
		WorkbookName: TagPackageWorkbookName,
		SheetName:    TagPackageSheetName,
		Columns:      plan.Columns,
		Rows:         rows,
		I18nRows:     i18nRows,
		Readme:       packageReadme("素材标签导入导出包说明", tagPackageNotes),
	})
}

// tagImportDraft 标签导入行
type tagImportDraft struct {
	rowNumber int
	name      string
	i18n      map[string]model.TagI18n
	issues    []PackageImportIssue
}

// tagImportPlan 标签导入解析结果
type tagImportPlan struct {
	drafts      []*tagImportDraft
	existingTag []string
}

// buildTagImportPlan 解析并校验标签包
func (s *AssetService) buildTagImportPlan(ctx context.Context, workbook []byte) (*tagImportPlan, error) {
	sheet, err := ParsePackageSheet(workbook, TagPackageSheetName, tagPackageColumns)
	if err != nil {
		return nil, err
	}
	if len(sheet.Rows) == 0 {
		return nil, errors.New("标签表没有数据行")
	}

	names := make([]string, 0, len(sheet.Rows))
	for _, row := range sheet.Rows {
		names = append(names, sheet.Cell(row, "name"))
	}
	existing, err := s.store.ListTagsByNames(ctx, names)
	if err != nil {
		return nil, err
	}
	existingSet := make(map[string]struct{}, len(existing))
	existingNames := make([]string, 0)
	for _, t := range existing {
		existingSet[t.Name] = struct{}{}
		existingNames = append(existingNames, t.Name)
	}

	plan := &tagImportPlan{existingTag: existingNames}
	seen := make(map[string]struct{}, len(sheet.Rows))

	for i, row := range sheet.Rows {
		draft := &tagImportDraft{
			rowNumber: sheet.RowNumbers[i],
			name:      sheet.Cell(row, "name"),
			i18n:      map[string]model.TagI18n{},
		}

		if draft.name == "" {
			draft.issues = append(draft.issues, PackageImportIssue{Field: "标签名", Message: "不能为空"})
		} else if len([]rune(draft.name)) > maxTagNameLength {
			draft.issues = append(draft.issues, PackageImportIssue{Field: "标签名", Message: fmt.Sprintf("不超过 %d 个字符", maxTagNameLength)})
		} else if _, dup := seen[draft.name]; dup {
			draft.issues = append(draft.issues, PackageImportIssue{Field: "标签名", Message: "包内重复"})
		} else {
			seen[draft.name] = struct{}{}
			if _, ok := existingSet[draft.name]; ok {
				draft.issues = append(draft.issues, PackageImportIssue{Field: "标签名", Message: "系统中已存在该标签"})
			}
		}

		for locale, value := range sheet.I18n[draft.name] {
			draft.i18n[locale] = model.TagI18n{Name: value}
		}

		plan.drafts = append(plan.drafts, draft)
	}

	return plan, nil
}

// PreviewTagImport 预览标签包（不写库）
func (s *AssetService) PreviewTagImport(ctx context.Context, data []byte) (*PackageImportPreview, error) {
	_, workbook, err := readPackage(data)
	if err != nil {
		return nil, err
	}

	plan, err := s.buildTagImportPlan(ctx, workbook)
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

	return buildImportPreview(rows, plan.existingTag), nil
}

// ImportTags 导入标签包：单事务写入，任一行失败整批回滚
func (s *AssetService) ImportTags(ctx context.Context, data []byte) (*PackageImportResult, error) {
	_, workbook, err := readPackage(data)
	if err != nil {
		return nil, err
	}

	plan, err := s.buildTagImportPlan(ctx, workbook)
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

	tags := make([]*model.AssetTag, 0, len(plan.drafts))
	for _, d := range plan.drafts {
		tags = append(tags, &model.AssetTag{
			Name: d.name,
			I18n: d.i18n,
		})
	}

	if err := s.store.CreateTagsBatch(ctx, tags); err != nil {
		return nil, err
	}

	result := &PackageImportResult{
		Created:     len(tags),
		CreatedRefs: []string{},
		IDs:         make([]string, 0, len(tags)),
	}
	for _, t := range tags {
		result.IDs = append(result.IDs, strconv.Itoa(t.ID))
	}
	return result, nil
}

// BuildTagImportTemplate 生成标签示例包
func BuildTagImportTemplate() ([]byte, error) {
	sample := [][]any{
		{"示例标签一", 0, "zh", "2026-01-01 10:00:00", "2026-01-01 10:00:00"},
		{"Sample Tag 2", 3, "zh,en", "2026-01-02 10:00:00", "2026-01-02 10:00:00"},
	}
	sampleI18n := []PackageI18nRow{
		{Key: "示例标签一", Locale: "en", Value: "Sample Tag 1"},
	}
	return BuildPackageTemplate(TagPackageWorkbookName, TagPackageSheetName, tagPackageColumns, sample, sampleI18n,
		packageReadme("素材标签导入导出包说明", tagPackageNotes))
}

//#endregion