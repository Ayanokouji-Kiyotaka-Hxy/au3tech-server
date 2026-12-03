package service

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"
	"time"

	"goserver/internal/model"
	"goserver/pkg/imagestore"
)

// ! ----- 素材域导入导出包 -----
//#region

const (
	// PackageSheetName 素材数据表所在 Sheet 名
	PackageSheetName = "素材"
	// PackageI18nSheetName 多语言翻译表所在 Sheet 名
	PackageI18nSheetName = "i18n"
	// PackageWorkbookName 包内 Excel 文件名
	PackageWorkbookName = "assets.xlsx"
)

// maxExportRows 单次导出最大条数，避免一次性拉取过多数据
const maxExportRows = 5000

// exportPageSize 导出时内部拉取的每页条数
const exportPageSize = 100

// assetExportColumns 素材导出列
var assetExportColumns = []PackageColumn{
	{Key: "name", Title: "名称", Aliases: []string{"素材名称", "name"}},
	{Key: "file", Title: "素材文件", Aliases: []string{"素材文件路径", "素材文件URL", "图片", "file", "fileURL"}},
	{Key: "thumbnail", Title: "缩略图", Aliases: []string{"缩略图路径", "缩略图URL", "thumbnail"}},
	{Key: "tags", Title: "标签", Aliases: []string{"标签名", "tags"}},
	{Key: "type", Title: "类型", Aliases: []string{"type"}},
	{Key: "size", Title: "大小(字节)", Aliases: []string{"大小", "size"}},
	{Key: "locale", Title: "语言", Aliases: []string{"locale"}},
	{Key: "createdAt", Title: "创建时间", Aliases: []string{"createdAt"}},
	{Key: "updatedAt", Title: "更新时间", Aliases: []string{"updatedAt"}},
	{Key: "metadata", Title: "扩展信息", Aliases: []string{"metadata"}},
}

// AssetExportQuery 素材包导出查询条件
type AssetExportQuery struct {
	// Scope 导出范围：current 当前页 / all 全部筛选结果 / selected 选中行
	Scope string
	// IDs 选中行导出的素材 ID 集合
	IDs []int
	// Page 当前页（Scope=current 时生效）
	Page int
	// Size 每页条数（Scope=current 时生效）
	Size int
	// 以下为列表筛选条件
	Keyword      string
	Type         string
	TagIDs       []int
	TagMatch     string
	SearchFields string
	Locale       string
	SortBy       string
	SortOrder    string
	// Fields 导出列（顺序即列序），为空表示全部列
	Fields []string
}

// resolveExportColumns 按请求的字段顺序解析导出列，未知字段忽略
func resolveExportColumns(fields []string, columns []PackageColumn) []PackageColumn {
	if len(fields) == 0 {
		return columns
	}
	byKey := make(map[string]PackageColumn, len(columns))
	for _, c := range columns {
		byKey[c.Key] = c
	}

	cols := make([]PackageColumn, 0, len(fields))
	seen := make(map[string]struct{}, len(fields))
	for _, f := range fields {
		f = strings.TrimSpace(f)
		c, ok := byKey[f]
		if !ok {
			continue
		}
		if _, dup := seen[c.Key]; dup {
			continue
		}
		seen[c.Key] = struct{}{}
		cols = append(cols, c)
	}
	if len(cols) == 0 {
		return columns
	}
	return cols
}

// AssetExportPlan 导出计划：预检通过后用于写包
type AssetExportPlan struct {
	// Assets 待导出的素材
	Assets []model.DesignAsset
	// Columns 导出列（顺序即 Excel 列序）
	Columns []PackageColumn
	// TagNames 标签 ID -> 名称
	TagNames map[int]string
	// I18nMap 素材 ID -> 多语言内容
	I18nMap map[int]map[string]model.AssetI18n
}

// PrepareAssetExport 收集并校验导出内容，不写任何响应。
// 校验失败（如超过导出上限）由调用方转成 4xx 返回，避免已开始写响应后才发现错误。
func (s *AssetService) PrepareAssetExport(ctx context.Context, q AssetExportQuery) (*AssetExportPlan, error) {
	assets, err := s.collectExportAssets(ctx, q)
	if err != nil {
		return nil, err
	}

	cols := resolveExportColumns(q.Fields, assetExportColumns)

	// 标签 ID -> 名称，用于「标签」列
	tagNames := map[int]string{}
	tags, err := s.store.ListTags(ctx, "", "", false)
	if err != nil {
		return nil, err
	}
	for _, t := range tags {
		tagNames[t.ID] = t.Name
	}

	// 素材 ID -> 多语言内容，用于 i18n 表
	assetIDs := make([]int, 0, len(assets))
	for _, a := range assets {
		assetIDs = append(assetIDs, a.ID)
	}
	i18nMap, err := s.store.GetAssetI18nByIDs(ctx, assetIDs)
	if err != nil {
		return nil, err
	}

	return &AssetExportPlan{
		Assets:   assets,
		Columns:  cols,
		TagNames: tagNames,
		I18nMap:  i18nMap,
	}, nil
}

// WriteAssetPackage 按计划写出素材包（ZIP）到 w。
// 包内结构：assets.xlsx（素材主表 + i18n 表）与 images/（图片文件），
// Excel 中的图片列为包内相对路径（如 images/asset_1_file.png）。
func (s *AssetService) WriteAssetPackage(ctx context.Context, plan *AssetExportPlan, w io.Writer) error {
	assets := plan.Assets
	cols := plan.Columns

	// 图片写进 ZIP，Excel 中记录包内相对路径
	imagePaths := map[int]string{}
	thumbPaths := map[int]string{}
	warnings := make([]string, 0)

	i18nRows := make([]PackageI18nRow, 0)

	extraFiles := func(zw *zip.Writer) error {
		for _, a := range assets {
			if rel, ok := writeImageToZip(zw, a.ID, "file", a.FileURL); ok {
				imagePaths[a.ID] = rel
			} else {
				warnings = append(warnings, fmt.Sprintf("素材 %d（%s）：素材文件读取失败，Excel 中该列为空", a.ID, a.Name))
			}
			if a.Thumbnail != nil && *a.Thumbnail != "" {
				if rel, ok := writeImageToZip(zw, a.ID, "thumb", *a.Thumbnail); ok {
					thumbPaths[a.ID] = rel
				} else {
					warnings = append(warnings, fmt.Sprintf("素材 %d（%s）：缩略图读取失败，Excel 中该列为空", a.ID, a.Name))
				}
			}
		}
		return nil
	}

	for _, a := range assets {
		for locale, i18n := range plan.I18nMap[a.ID] {
			i18nRows = append(i18nRows, PackageI18nRow{Key: a.Name, Locale: locale, Value: i18n.Name})
		}
	}

	rowsBuilder := func() [][]any {
		out := make([][]any, 0, len(assets))
		for _, a := range assets {
			row := make([]any, 0, len(cols))
			for _, c := range cols {
				switch c.Key {
				case "name":
					row = append(row, a.Name)
				case "file":
					row = append(row, imagePaths[a.ID])
				case "thumbnail":
					row = append(row, thumbPaths[a.ID])
				case "tags":
					names := make([]string, 0, len(a.TagIDs))
					for _, id := range a.TagIDs {
						if n, ok := plan.TagNames[id]; ok {
							names = append(names, n)
						}
					}
					row = append(row, strings.Join(names, ","))
				case "type":
					row = append(row, a.Type)
				case "size":
					if a.Size != nil {
						row = append(row, *a.Size)
					} else {
						row = append(row, "")
					}
				case "locale":
					row = append(row, strings.Join(a.Locale, ","))
				case "createdAt":
					row = append(row, formatPackageTime(a.CreatedAt))
				case "updatedAt":
					row = append(row, formatPackageTime(a.UpdatedAt))
				case "metadata":
					row = append(row, string(a.Metadata))
				}
			}
			out = append(out, row)
		}
		return out
	}

	return WritePackage(w, PackageWriteOptions{
		WorkbookName: PackageWorkbookName,
		SheetName:    PackageSheetName,
		Columns:      cols,
		RowsBuilder:  rowsBuilder,
		I18nRows:     i18nRows,
		Readme:       packageReadme("素材导入导出包说明", assetPackageNotes),
		Warnings:     warnings,
		ExtraFiles:   extraFiles,
	})
}

// collectExportAssets 按范围收集要导出的素材
func (s *AssetService) collectExportAssets(ctx context.Context, q AssetExportQuery) ([]model.DesignAsset, error) {
	switch q.Scope {
	case "selected":
		if len(q.IDs) == 0 {
			return nil, errors.New("未选择要导出的素材")
		}
		return s.store.ListAssetsByIDs(ctx, q.IDs)

	case "current":
		page := q.Page
		if page < 1 {
			page = 1
		}
		size := q.Size
		if size < 1 || size > 100 {
			size = 20
		}
		assets, _, err := s.ListAssets(ctx, q.TagIDs, q.Type, q.Keyword, "", q.TagMatch, q.SearchFields, page, size, q.SortBy, q.SortOrder)
		return assets, err

	default: // all
		var all []model.DesignAsset
		page := 1
		for {
			assets, total, err := s.ListAssets(ctx, q.TagIDs, q.Type, q.Keyword, "", q.TagMatch, q.SearchFields, page, exportPageSize, q.SortBy, q.SortOrder)
			if err != nil {
				return nil, err
			}
			all = append(all, assets...)
			if len(all) > maxExportRows {
				return nil, fmt.Errorf("导出条数超过上限 %d 条，请缩小筛选范围后重试", maxExportRows)
			}
			if len(assets) < exportPageSize || len(all) >= total {
				break
			}
			page++
		}
		return all, nil
	}
}

// writeImageToZip 把图片写入 ZIP 的 images/ 目录，返回包内相对路径。
// 读取失败（文件不存在、远程不可达等）时返回 false，Excel 中该列留空。
func writeImageToZip(zw *zip.Writer, assetID int, role, fileURL string) (string, bool) {
	if fileURL == "" {
		return "", false
	}

	data, name, err := imagestore.Read(fileURL)
	if err != nil || len(data) == 0 {
		return "", false
	}

	ext := strings.ToLower(path.Ext(name))
	if ext == "" {
		ext = ".png"
	}

	rel := fmt.Sprintf("%s/asset_%d_%s%s", PackageImageDir, assetID, role, ext)
	header := &zip.FileHeader{Name: rel, Method: zip.Deflate}
	header.SetModTime(time.Now())
	wr, err := zw.CreateHeader(header)
	if err != nil {
		return "", false
	}
	if _, err := wr.Write(data); err != nil {
		return "", false
	}
	return rel, true
}

// assetPackageNotes 包内说明的列说明
var assetPackageNotes = []string{
	"名称        必填，导入后作为素材主名称",
	"素材文件    必填，填 images/ 下的相对路径（也允许 http(s) 远程地址）",
	"缩略图      选填，同上",
	"标签        选填，多个标签用英文逗号分隔；导入时按标签名匹配已存在的标签",
	"扩展信息    选填，JSON 对象文本",
}

// BuildAssetImportTemplate 生成示例导入包（ZIP），供用户照着准备数据
func BuildAssetImportTemplate() ([]byte, error) {
	sample := [][]any{
		{"示例素材一", "images/sample_1.png", "images/sample_1.png", "背景,纹理", "image", 1024, "zh", "2026-01-01 10:00:00", "2026-01-01 10:00:00", `{"color":"red"}`},
		{"Example Asset 2", "images/sample_2.svg", "", "background", "svg", 2048, "zh,en", "2026-01-02 10:00:00", "2026-01-02 10:00:00", ""},
	}
	sampleI18n := []PackageI18nRow{
		{Key: "示例素材一", Locale: "en", Value: "Sample Asset 1"},
	}
	return BuildPackageTemplate(PackageWorkbookName, PackageSheetName, assetExportColumns, sample, sampleI18n,
		packageReadme("素材导入导出包说明", assetPackageNotes))
}