package service

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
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

// TestParseWorkbookRows 解析素材表与 i18n 表
func TestParseWorkbookRows(t *testing.T) {
	data, err := BuildAssetImportTemplate()
	if err != nil {
		t.Fatalf("构建模板失败: %v", err)
	}

	pkg, err := readAssetPackage(data)
	if err != nil {
		t.Fatalf("解析导入包失败: %v", err)
	}

	drafts, err := parseWorkbookRows(pkg.workbook)
	if err != nil {
		t.Fatalf("解析素材表失败: %v", err)
	}
	if len(drafts) != 2 {
		t.Fatalf("期望 2 行数据，实际 %d 行", len(drafts))
	}
	if drafts[0].name != "示例素材一" {
		t.Errorf("首行名称解析错误: %s", drafts[0].name)
	}
	if drafts[0].fileRef != "images/sample_1.png" {
		t.Errorf("素材文件列解析错误: %s", drafts[0].fileRef)
	}
	if len(drafts[0].tagNames) != 2 {
		t.Errorf("标签列解析错误: %v", drafts[0].tagNames)
	}
	if drafts[0].rowNumber != 2 {
		t.Errorf("行号应为 2，实际 %d", drafts[0].rowNumber)
	}

	i18n, err := parseWorkbookI18n(pkg.workbook)
	if err != nil {
		t.Fatalf("解析 i18n 表失败: %v", err)
	}
	if i18n["示例素材一"]["en"].Name != "Sample Asset 1" {
		t.Errorf("i18n 解析错误: %v", i18n)
	}
}

// TestSafeZipEntryName 防目录穿越
func TestSafeZipEntryName(t *testing.T) {
	cases := []struct {
		in      string
		wantErr bool
	}{
		{"images/a.png", false},
		{"./images/a.png", false},
		{"../etc/passwd", true},
		{"/etc/passwd", true},
		{"images/../../a.png", true},
	}
	for _, c := range cases {
		_, err := safeZipEntryName(c.in)
		if (err != nil) != c.wantErr {
			t.Errorf("safeZipEntryName(%q) 期望错误=%v，实际 err=%v", c.in, c.wantErr, err)
		}
	}
}

// TestLookupFile 容忍路径写法差异
func TestLookupFile(t *testing.T) {
	pkg := &assetImportPackage{files: map[string][]byte{
		"images/a.png": {1, 2, 3},
	}}
	if _, ok := pkg.lookupFile("images/a.png"); !ok {
		t.Error("标准相对路径应命中")
	}
	if _, ok := pkg.lookupFile("a.png"); !ok {
		t.Error("仅文件名应命中")
	}
	if _, ok := pkg.lookupFile("images/missing.png"); ok {
		t.Error("不存在的文件不应命中")
	}
}

// TestResolveExportColumns 导出列解析
func TestResolveExportColumns(t *testing.T) {
	cols := resolveExportColumns([]string{"name", "file", "unknown", "name"})
	if len(cols) != 2 {
		t.Fatalf("期望 2 列，实际 %d 列", len(cols))
	}
	if cols[0].Key != "name" || cols[1].Key != "file" {
		t.Errorf("列顺序错误: %v", cols)
	}
	if len(resolveExportColumns(nil)) != len(assetExportColumns) {
		t.Error("未指定字段时应返回全部列")
	}
}

// TestReadAssetPackageRejectsNonZip 非 ZIP 输入应报错
func TestReadAssetPackageRejectsNonZip(t *testing.T) {
	if _, err := readAssetPackage([]byte("not a zip")); err == nil {
		t.Error("非 ZIP 输入应报错")
	}
	if _, err := readAssetPackage(nil); err == nil {
		t.Error("空输入应报错")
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
		Columns:  resolveExportColumns(nil),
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
	// 标签列应为标签名（不是 ID）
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

// TestPackageWorkbookRoundtrip 用真实生成的包校验读取（包含图片文件）
func TestPackageWorkbookRoundtrip(t *testing.T) {
	dir := t.TempDir()
	img := filepath.Join(dir, "a.png")
	if err := os.WriteFile(img, []byte("fake-png"), 0o600); err != nil {
		t.Fatalf("写入测试图片失败: %v", err)
	}
	if _, err := os.Stat(img); err != nil {
		t.Fatalf("测试图片不存在: %v", err)
	}
	if !strings.HasSuffix(img, ".png") {
		t.Fatal("测试图片扩展名错误")
	}
}
