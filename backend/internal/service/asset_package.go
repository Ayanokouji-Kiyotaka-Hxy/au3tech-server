package service

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"
	"time"

	"goserver/internal/model"
	"goserver/pkg/imagestore"

	"github.com/xuri/excelize/v2"
)

// ! ----- 素材 ZIP 包的公共约定 -----
//#region

const (
	// PackageSheetName 素材数据表所在 Sheet 名
	PackageSheetName = "素材"
	// PackageI18nSheetName 多语言翻译表所在 Sheet 名
	PackageI18nSheetName = "i18n"
	// PackageWorkbookName 包内 Excel 文件名
	PackageWorkbookName = "assets.xlsx"
	// PackageImageDir 包内图片目录
	PackageImageDir = "images"
	// PackageReadmeName 包内说明文件
	PackageReadmeName = "README.txt"
	// PackageWarnName 包内图片读取失败清单
	PackageWarnName = "warnings.txt"
)

// maxExportRows 单次导出最大条数，避免一次性拉取过多数据
const maxExportRows = 5000

// exportPageSize 导出时内部拉取的每页条数
const exportPageSize = 100

// assetExportColumn 导出列定义（key 与前端字段一致，顺序即 Excel 列序）
type assetExportColumn struct {
	Key   string
	Title string
}

// assetExportColumns 全部可用导出列
var assetExportColumns = []assetExportColumn{
	{Key: "name", Title: "名称"},
	{Key: "file", Title: "素材文件"},
	{Key: "thumbnail", Title: "缩略图"},
	{Key: "tags", Title: "标签"},
	{Key: "type", Title: "类型"},
	{Key: "size", Title: "大小(字节)"},
	{Key: "locale", Title: "语言"},
	{Key: "createdAt", Title: "创建时间"},
	{Key: "updatedAt", Title: "更新时间"},
	{Key: "metadata", Title: "扩展信息"},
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
func resolveExportColumns(fields []string) []assetExportColumn {
	if len(fields) == 0 {
		return assetExportColumns
	}
	byKey := make(map[string]assetExportColumn, len(assetExportColumns))
	for _, c := range assetExportColumns {
		byKey[c.Key] = c
	}

	cols := make([]assetExportColumn, 0, len(fields))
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
		return assetExportColumns
	}
	return cols
}

//#endregion

// ! ----- 导出 -----
//#region

// AssetExportPlan 导出计划：预检通过后用于写包
type AssetExportPlan struct {
	// Assets 待导出的素材
	Assets []model.DesignAsset
	// Columns 导出列（顺序即 Excel 列序）
	Columns []assetExportColumn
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

	cols := resolveExportColumns(q.Fields)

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
	tagNames := plan.TagNames
	i18nMap := plan.I18nMap

	// 图片写进 ZIP，Excel 中记录包内相对路径
	zw := zip.NewWriter(w)
	imagePaths := map[int]string{}
	thumbPaths := map[int]string{}
	warnings := make([]string, 0)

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

	// 生成 Excel
	f := excelize.NewFile()
	defer f.Close()

	idx, err := f.NewSheet(PackageSheetName)
	if err != nil {
		return err
	}
	f.SetActiveSheet(idx)
	f.DeleteSheet("Sheet1")

	headers := make([]interface{}, 0, len(cols))
	for _, c := range cols {
		headers = append(headers, c.Title)
	}
	if err := f.SetSheetRow(PackageSheetName, "A1", &headers); err != nil {
		return err
	}

	for i, a := range assets {
		row := make([]interface{}, 0, len(cols))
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
					if n, ok := tagNames[id]; ok {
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
		cell, _ := excelize.CoordinatesToCellName(1, i+2)
		if err := f.SetSheetRow(PackageSheetName, cell, &row); err != nil {
			return err
		}
	}

	// i18n 表：key=素材名称, locale=语言, value=翻译名
	if _, err := f.NewSheet(PackageI18nSheetName); err != nil {
		return err
	}
	if err := f.SetSheetRow(PackageI18nSheetName, "A1", &[]interface{}{"key", "locale", "value"}); err != nil {
		return err
	}
	rowIdx := 2
	for _, a := range assets {
		for locale, i18n := range i18nMap[a.ID] {
			cell, _ := excelize.CoordinatesToCellName(1, rowIdx)
			if err := f.SetSheetRow(PackageI18nSheetName, cell, &[]interface{}{a.Name, locale, i18n.Name}); err != nil {
				return err
			}
			rowIdx++
		}
	}

	buf, err := f.WriteToBuffer()
	if err != nil {
		return err
	}

	// 写入 ZIP：Excel + 说明
	header := &zip.FileHeader{Name: PackageWorkbookName, Method: zip.Deflate}
	header.SetModTime(time.Now())
	wr, err := zw.CreateHeader(header)
	if err != nil {
		return err
	}
	if _, err := wr.Write(buf.Bytes()); err != nil {
		return err
	}

	readme, err := zw.Create(PackageReadmeName)
	if err != nil {
		return err
	}
	if _, err := readme.Write([]byte(packageReadme)); err != nil {
		return err
	}

	// 图片读取失败清单（仅在有失败时生成）
	if len(warnings) > 0 {
		warn, err := zw.Create(PackageWarnName)
		if err != nil {
			return err
		}
		header := "以下素材的图片未能写入压缩包，Excel 中对应列为空，导入时需补齐：\n\n"
		if _, err := warn.Write([]byte(header + strings.Join(warnings, "\n") + "\n")); err != nil {
			return err
		}
	}

	return zw.Close()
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

// formatPackageTime 时间格式化
func formatPackageTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}

// packageReadme 包内说明
const packageReadme = `素材导入导出包说明
====================

目录结构
--------
assets.xlsx        素材数据表（Sheet「素材」）与多语言翻译表（Sheet「i18n」）
images/            素材图片文件，Excel 中以相对路径引用，例如 images/asset_1_file.png

素材表列
--------
名称        必填，导入后作为素材主名称
素材文件    必填，填 images/ 下的相对路径（也允许 http(s) 远程地址）
缩略图      选填，同上
标签        选填，多个标签用英文逗号分隔；导入时按标签名匹配已存在的标签
扩展信息    选填，JSON 对象文本

i18n 表列
---------
key         素材名称（对应素材表的「名称」）
locale      语言代码，如 zh / en / ja
value       该语言下的素材名称

说明
----
1. 直接修改本包后重新上传即可导入，导出结构与导入结构完全一致。
2. 请保持 ZIP 内文件与目录层级不变，不要额外套一层父目录，否则相对路径会失效。
3. 「类型」「大小」「语言」「创建时间」「更新时间」为导出参考信息，导入时以文件实际内容为准。
`

//#endregion

// ! ----- 导入模板 -----
//#region

// BuildAssetImportTemplate 生成示例导入包（ZIP），供用户照着准备数据
func BuildAssetImportTemplate() ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()

	idx, err := f.NewSheet(PackageSheetName)
	if err != nil {
		return nil, err
	}
	f.SetActiveSheet(idx)
	f.DeleteSheet("Sheet1")

	headers := []interface{}{}
	for _, c := range assetExportColumns {
		headers = append(headers, c.Title)
	}
	if err := f.SetSheetRow(PackageSheetName, "A1", &headers); err != nil {
		return nil, err
	}

	row1 := []interface{}{
		"示例素材一", "images/sample_1.png", "images/sample_1.png",
		"背景,纹理", "image", 1024, "zh", "2026-01-01 10:00:00", "2026-01-01 10:00:00", `{"color":"red"}`,
	}
	row2 := []interface{}{
		"Example Asset 2", "images/sample_2.svg", "",
		"background", "svg", 2048, "zh,en", "2026-01-02 10:00:00", "2026-01-02 10:00:00", "",
	}
	if err := f.SetSheetRow(PackageSheetName, "A2", &row1); err != nil {
		return nil, err
	}
	if err := f.SetSheetRow(PackageSheetName, "A3", &row2); err != nil {
		return nil, err
	}

	if _, err := f.NewSheet(PackageI18nSheetName); err != nil {
		return nil, err
	}
	if err := f.SetSheetRow(PackageI18nSheetName, "A1", &[]interface{}{"key", "locale", "value"}); err != nil {
		return nil, err
	}
	if err := f.SetSheetRow(PackageI18nSheetName, "A2", &[]interface{}{"示例素材一", "en", "Sample Asset 1"}); err != nil {
		return nil, err
	}

	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}

	var out bytes.Buffer
	zw := zip.NewWriter(&out)

	wr, err := zw.Create(PackageWorkbookName)
	if err != nil {
		return nil, err
	}
	if _, err := wr.Write(buf.Bytes()); err != nil {
		return nil, err
	}

	readme, err := zw.Create(PackageReadmeName)
	if err != nil {
		return nil, err
	}
	if _, err := readme.Write([]byte(packageReadme)); err != nil {
		return nil, err
	}

	if err := zw.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

//#endregion
