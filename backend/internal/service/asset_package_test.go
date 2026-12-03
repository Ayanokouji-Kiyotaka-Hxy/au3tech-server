package service

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"testing"

	"goserver/internal/model"

	"github.com/xuri/excelize/v2"
)

// TestBuildAssetImportTemplate 模板包结构与内容
func TestBuildAssetImportTemplate(t *testing.T) {
	data, err := BuildAssetImportTemplate()
	if err != nil {
		t.Fatalf("构建模板失败: %v", err)
	}

	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("模板不是合法 ZIP: %v", err)
	}

	names := map[string]bool{}
	for _, f := range zr.File {
		names[f.Name] = true
	}
	if !names[PackageWorkbookName] {
		t.Fatalf("模板缺少 %s", PackageWorkbookName)
	}
	if !names[PackageReadmeName] {
		t.Fatalf("模板缺少 %s", PackageReadmeName)
	}
}

// TestParseAssetPackageSheet 解析素材表与 i18n 表
func TestParseAssetPackageSheet(t *testing.T) {
	data, err := BuildAssetImportTemplate()
	if err != nil {
		t.Fatalf("构建模板失败: %v", err)
	}

	files, workbook, err := readPackage(data)
	if err != nil {
		t.Fatalf("解析导入包失败: %v", err)
	}
	if len(files) != 1 {
		t.Errorf("模板包内应只有说明文件，实际 %d 个", len(files))
	}
	if _, ok := files[PackageReadmeName]; !ok {
		t.Errorf("模板包内缺少 %s", PackageReadmeName)
	}

	sheet, err := ParsePackageSheet(workbook, PackageSheetName, assetExportColumns)
	if err != nil {
		t.Fatalf("解析素材表失败: %v", err)
	}
	if len(sheet.Rows) != 2 {
		t.Fatalf("期望 2 行数据，实际 %d 行", len(sheet.Rows))
	}
	if sheet.Cell(sheet.Rows[0], "name") != "示例素材一" {
		t.Errorf("名称列解析错误: %s", sheet.Cell(sheet.Rows[0], "name"))
	}
	if sheet.Cell(sheet.Rows[0], "file") != "images/sample_1.png" {
		t.Errorf("素材文件列解析错误: %s", sheet.Cell(sheet.Rows[0], "file"))
	}
	if len(splitPackageList(sheet.Cell(sheet.Rows[0], "tags"))) != 2 {
		t.Errorf("标签列解析错误: %s", sheet.Cell(sheet.Rows[0], "tags"))
	}
	if sheet.RowNumbers[0] != 2 {
		t.Errorf("行号应为 2，实际 %d", sheet.RowNumbers[0])
	}
	if sheet.I18n["示例素材一"]["en"] != "Sample Asset 1" {
		t.Errorf("i18n 解析错误: %v", sheet.I18n)
	}
}

// TestWriteAssetPackage 写出的包结构与 Excel 内容
func TestWriteAssetPackage(t *testing.T) {
	size := int64(1024)
	plan := &AssetExportPlan{
		Assets: []model.DesignAsset{
			{
				ID:       1,
				Name:     "素材一",
				FileURL:  "https://example.com/a.png",
				Type:     "image",
				Size:     &size,
				Locale:   []string{"zh"},
				Metadata: json.RawMessage(`{"color":"red"}`),
				TagIDs:   []int{7},
			},
		},
		Columns:  resolveExportColumns(nil, assetExportColumns),
		TagNames: map[int]string{7: "背景"},
		I18nMap:  map[int]map[string]model.AssetI18n{1: {"en": {Name: "Asset 1"}}},
	}

	var buf bytes.Buffer
	svc := &AssetService{}
	if err := svc.WriteAssetPackage(context.Background(), plan, &buf); err != nil {
		t.Fatalf("写包失败: %v", err)
	}

	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatalf("产物不是合法 ZIP: %v", err)
	}

	var workbook []byte
	names := map[string]bool{}
	for _, f := range zr.File {
		names[f.Name] = true
		if f.Name == PackageWorkbookName {
			rc, err := f.Open()
			if err != nil {
				t.Fatalf("打开 Excel 失败: %v", err)
			}
			workbook, _ = io.ReadAll(rc)
			rc.Close()
		}
	}

	if !names[PackageWorkbookName] {
		t.Fatalf("包内缺少 %s", PackageWorkbookName)
	}
	if !names[PackageReadmeName] {
		t.Fatalf("包内缺少 %s", PackageReadmeName)
	}
	if len(workbook) == 0 {
		t.Fatal("Excel 内容为空")
	}

	f, err := excelize.OpenReader(bytes.NewReader(workbook))
	if err != nil {
		t.Fatalf("Excel 无法解析: %v", err)
	}
	defer f.Close()

	rows, err := f.GetRows(PackageSheetName)
	if err != nil {
		t.Fatalf("读取素材表失败: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("期望表头 + 1 行数据，实际 %d 行", len(rows))
	}
	if rows[1][0] != "素材一" {
		t.Errorf("名称列错误: %v", rows[1])
	}

	tagCol := -1
	for i, title := range rows[0] {
		if title == "标签" {
			tagCol = i
		}
	}
	if tagCol < 0 {
		t.Fatalf("表头缺少「标签」列: %v", rows[0])
	}
	if rows[1][tagCol] != "背景" {
		t.Errorf("标签列错误: %v", rows[1][tagCol])
	}

	i18nRows, err := f.GetRows(PackageI18nSheetName)
	if err != nil {
		t.Fatalf("读取 i18n 表失败: %v", err)
	}
	if len(i18nRows) != 2 || i18nRows[1][0] != "素材一" || i18nRows[1][2] != "Asset 1" {
		t.Errorf("i18n 表内容错误: %v", i18nRows)
	}
}

// readAll 读取全部内容
func readAll(r interface{ Read([]byte) (int, error) }) ([]byte, error) {
	var out bytes.Buffer
	buf := make([]byte, 32*1024)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			out.Write(buf[:n])
		}
		if err != nil {
			return out.Bytes(), nil
		}
	}
}