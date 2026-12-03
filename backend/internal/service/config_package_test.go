package service

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"goserver/internal/model"

	"github.com/xuri/excelize/v2"
)

// TestBuildConfigImportTemplate 机型配置模板包结构与内容
func TestBuildConfigImportTemplate(t *testing.T) {
	data, err := BuildConfigImportTemplate()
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

	sheet, err := ParsePackageSheet(workbook, ConfigPackageSheetName, configPackageColumns)
	if err != nil {
		t.Fatalf("解析机型配置表失败: %v", err)
	}
	if len(sheet.Rows) != 2 {
		t.Fatalf("期望 2 行数据，实际 %d 行", len(sheet.Rows))
	}
	if sheet.Cell(sheet.Rows[0], "machineId") != "MACHINE-001" {
		t.Errorf("机型ID列解析错误: %s", sheet.Cell(sheet.Rows[0], "machineId"))
	}
	var probe map[string]interface{}
	if err := json.Unmarshal([]byte(sheet.Cell(sheet.Rows[0], "configData")), &probe); err != nil {
		t.Errorf("配置数据列不是合法 JSON: %s", sheet.Cell(sheet.Rows[0], "configData"))
	}
}

// TestWriteConfigPackage 写出的机型配置包内容
func TestWriteConfigPackage(t *testing.T) {
	plan := &ConfigExportPlan{
		Configs: []model.MachineConfig{
			{
				MachineID:   "MACHINE-001",
				MachineName: "示例机型一",
				ConfigData:  json.RawMessage(`{"mode":[]}`),
			},
		},
		Columns: resolveExportColumns(nil, configPackageColumns),
	}

	var buf bytes.Buffer
	svc := &ConfigService{}
	if err := svc.WriteConfigPackage(context.Background(), plan, &buf); err != nil {
		t.Fatalf("写包失败: %v", err)
	}

	workbook := readPackageWorkbook(t, buf.Bytes(), ConfigPackageWorkbookName)

	f, err := excelize.OpenReader(bytes.NewReader(workbook))
	if err != nil {
		t.Fatalf("Excel 无法解析: %v", err)
	}
	defer f.Close()

	rows, err := f.GetRows(ConfigPackageSheetName)
	if err != nil {
		t.Fatalf("读取机型配置表失败: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("期望表头 + 1 行数据，实际 %d 行", len(rows))
	}
	if rows[1][0] != "MACHINE-001" {
		t.Errorf("机型ID列错误: %v", rows[1])
	}
	if rows[1][1] != "示例机型一" {
		t.Errorf("机型名称列错误: %v", rows[1])
	}
	if rows[1][2] != `{"mode":[]}` {
		t.Errorf("配置数据列错误: %v", rows[1])
	}
}
