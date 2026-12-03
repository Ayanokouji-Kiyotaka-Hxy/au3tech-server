package service

import (
	"bytes"
	"context"
	"testing"

	"goserver/internal/model"

	"github.com/xuri/excelize/v2"
)

// TestBuildMaterialImportTemplate 材料模板包结构与内容
func TestBuildMaterialImportTemplate(t *testing.T) {
	data, err := BuildMaterialImportTemplate()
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

	sheet, err := ParsePackageSheet(workbook, MaterialPackageSheetName, materialPackageColumns)
	if err != nil {
		t.Fatalf("解析材料表失败: %v", err)
	}
	if len(sheet.Rows) != 2 {
		t.Fatalf("期望 2 行数据，实际 %d 行", len(sheet.Rows))
	}
	if sheet.Cell(sheet.Rows[0], "name") != "示例材料一" {
		t.Errorf("材料名称列解析错误: %s", sheet.Cell(sheet.Rows[0], "name"))
	}
	if sheet.Cell(sheet.Rows[0], "category") != "背景" {
		t.Errorf("分类列解析错误: %s", sheet.Cell(sheet.Rows[0], "category"))
	}
	if len(splitPackageList(sheet.Cell(sheet.Rows[0], "features"))) != 2 {
		t.Errorf("特性标签列解析错误: %s", sheet.Cell(sheet.Rows[0], "features"))
	}
	if sheet.I18n["示例材料一"]["en"] != "Sample Material 1" {
		t.Errorf("i18n 解析错误: %v", sheet.I18n)
	}
}

// TestWriteMaterialPackage 写出的材料包内容
func TestWriteMaterialPackage(t *testing.T) {
	brand := "品牌A"
	thickness := 1.5
	plan := &MaterialExportPlan{
		Materials: []model.Material{
			{
				ID:           1,
				Name:         "材料一",
				CategoryID:   9,
				Brand:        &brand,
				ThicknessMm:  &thickness,
				FeatureIDs:   []int{3},
				Locale:       []string{"zh"},
			},
		},
		Columns:       resolveExportColumns(nil, materialPackageColumns),
		CategoryNames: map[int]string{9: "背景"},
		FeatureNames:  map[int]string{3: "阻燃"},
		I18nMap:       map[int]map[string]model.MaterialI18n{1: {"en": {Name: "Material 1"}}},
	}

	var buf bytes.Buffer
	svc := &MaterialService{}
	if err := svc.WriteMaterialPackage(context.Background(), plan, &buf); err != nil {
		t.Fatalf("写包失败: %v", err)
	}

	workbook := readPackageWorkbook(t, buf.Bytes(), MaterialPackageWorkbookName)

	f, err := excelize.OpenReader(bytes.NewReader(workbook))
	if err != nil {
		t.Fatalf("Excel 无法解析: %v", err)
	}
	defer f.Close()

	rows, err := f.GetRows(MaterialPackageSheetName)
	if err != nil {
		t.Fatalf("读取材料表失败: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("期望表头 + 1 行数据，实际 %d 行", len(rows))
	}

	header := map[string]int{}
	for i, title := range rows[0] {
		header[title] = i
	}
	if rows[1][header["材料名称"]] != "材料一" {
		t.Errorf("材料名称列错误: %v", rows[1])
	}
	if rows[1][header["分类"]] != "背景" {
		t.Errorf("分类列错误: %v", rows[1])
	}
	if rows[1][header["特性标签"]] != "阻燃" {
		t.Errorf("特性标签列错误: %v", rows[1])
	}
	if rows[1][header["品牌"]] != "品牌A" {
		t.Errorf("品牌列错误: %v", rows[1])
	}
}
