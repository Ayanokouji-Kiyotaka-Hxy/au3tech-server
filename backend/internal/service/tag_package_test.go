package service

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"testing"

	"goserver/internal/model"

	"github.com/xuri/excelize/v2"
)

// TestBuildTagImportTemplate 标签模板包结构与内容
func TestBuildTagImportTemplate(t *testing.T) {
	data, err := BuildTagImportTemplate()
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
	if !names[TagPackageWorkbookName] {
		t.Fatalf("模板缺少 %s", TagPackageWorkbookName)
	}
	if !names[PackageReadmeName] {
		t.Fatalf("模板缺少 %s", PackageReadmeName)
	}
}

// TestParseTagPackageSheet 解析标签表与 i18n 表
func TestParseTagPackageSheet(t *testing.T) {
	data, err := BuildTagImportTemplate()
	if err != nil {
		t.Fatalf("构建模板失败: %v", err)
	}

	files, workbook, err := readPackage(data)
	if err != nil {
		t.Fatalf("解析导入包失败: %v", err)
	}
	if _, ok := files[PackageReadmeName]; !ok {
		t.Errorf("模板包内缺少 %s", PackageReadmeName)
	}

	sheet, err := ParsePackageSheet(workbook, TagPackageSheetName, tagPackageColumns)
	if err != nil {
		t.Fatalf("解析标签表失败: %v", err)
	}
	if len(sheet.Rows) != 2 {
		t.Fatalf("期望 2 行数据，实际 %d 行", len(sheet.Rows))
	}
	if sheet.Cell(sheet.Rows[0], "name") != "示例标签一" {
		t.Errorf("标签名列解析错误: %s", sheet.Cell(sheet.Rows[0], "name"))
	}
	if sheet.RowNumbers[0] != 2 {
		t.Errorf("行号应为 2，实际 %d", sheet.RowNumbers[0])
	}
	if sheet.I18n["示例标签一"]["en"] != "Sample Tag 1" {
		t.Errorf("i18n 解析错误: %v", sheet.I18n)
	}
}

// TestWriteTagPackage 写出的标签包内容
func TestWriteTagPackage(t *testing.T) {
	count := 3
	plan := &TagExportPlan{
		Tags: []model.AssetTag{
			{ID: 1, Name: "标签一", AssetCount: &count, Locale: []string{"zh"}},
		},
		Columns: resolveExportColumns(nil, tagPackageColumns),
		I18nMap: map[int]map[string]model.TagI18n{1: {"en": {Name: "Tag 1"}}},
	}

	var buf bytes.Buffer
	svc := &AssetService{}
	if err := svc.WriteTagPackage(context.Background(), plan, &buf); err != nil {
		t.Fatalf("写包失败: %v", err)
	}

	workbook := readPackageWorkbook(t, buf.Bytes(), TagPackageWorkbookName)

	f, err := excelize.OpenReader(bytes.NewReader(workbook))
	if err != nil {
		t.Fatalf("Excel 无法解析: %v", err)
	}
	defer f.Close()

	rows, err := f.GetRows(TagPackageSheetName)
	if err != nil {
		t.Fatalf("读取标签表失败: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("期望表头 + 1 行数据，实际 %d 行", len(rows))
	}
	if rows[1][0] != "标签一" {
		t.Errorf("标签名列错误: %v", rows[1])
	}
	if rows[1][1] != "3" {
		t.Errorf("素材数列错误: %v", rows[1])
	}

	i18nRows, err := f.GetRows("i18n")
	if err != nil {
		t.Fatalf("读取 i18n 表失败: %v", err)
	}
	if len(i18nRows) != 2 || i18nRows[1][0] != "标签一" || i18nRows[1][2] != "Tag 1" {
		t.Errorf("i18n 表内容错误: %v", i18nRows)
	}
}

// readPackageWorkbook 从 ZIP 中取出指定 Excel 文件内容
func readPackageWorkbook(t *testing.T, data []byte, name string) []byte {
	t.Helper()

	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("产物不是合法 ZIP: %v", err)
	}
	for _, f := range zr.File {
		if f.Name != name {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("打开 Excel 失败: %v", err)
		}
		defer rc.Close()
		content, err := io.ReadAll(rc)
		if err != nil {
			t.Fatalf("读取 Excel 失败: %v", err)
		}
		return content
	}
	t.Fatalf("包内缺少 %s", name)
	return nil
}
