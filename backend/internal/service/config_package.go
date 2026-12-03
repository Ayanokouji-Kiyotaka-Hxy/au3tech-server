package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"goserver/internal/model"
)

// ! ----- 机型配置域导入导出包 -----
//#region

const (
	// ConfigPackageSheetName 机型配置数据表 Sheet 名
	ConfigPackageSheetName = "机型配置"
	// ConfigPackageWorkbookName 包内 Excel 文件名
	ConfigPackageWorkbookName = "configs.xlsx"
	// maxMachineIDLength 机型 ID 最大长度（对齐数据库字段长度）
	maxMachineIDLength = 50
	// maxMachineNameLength 机型名称最大长度
	maxMachineNameLength = 100
)

// configPackageColumns 机型配置导出列
var configPackageColumns = []PackageColumn{
	{Key: "machineId", Title: "机型ID", Aliases: []string{"机型编号", "machineId"}},
	{Key: "machineName", Title: "机型名称", Aliases: []string{"名称", "machineName"}},
	{Key: "configData", Title: "配置数据", Aliases: []string{"配置", "configData"}},
	{Key: "createdAt", Title: "创建时间", Aliases: []string{"createdAt"}},
	{Key: "updatedAt", Title: "更新时间", Aliases: []string{"updatedAt"}},
}

// configPackageNotes 包内说明的列说明
var configPackageNotes = []string{
	"机型ID      必填，最长 50 个字符，主键；导入时若系统中已存在则校验失败",
	"机型名称    必填，最长 100 个字符",
	"配置数据    选填，JSON 对象文本",
}

// ConfigExportQuery 机型配置导出查询条件
type ConfigExportQuery struct {
	// Scope 导出范围：current 当前页 / all 全部 / selected 选中行
	Scope string
	// MachineIDs 选中行导出的机型 ID
	MachineIDs []string
	// Page 当前页码（Scope=current 时生效）
	Page int
	// Size 每页条数（Scope=current 时生效）
	Size int
	// Fields 导出列（顺序即列序）
	Fields []string
}

// ConfigExportPlan 机型配置导出计划
type ConfigExportPlan struct {
	Configs []model.MachineConfig
	Columns []PackageColumn
}

// PrepareConfigExport 收集并校验导出内容
func (s *ConfigService) PrepareConfigExport(ctx context.Context, q ConfigExportQuery) (*ConfigExportPlan, error) {
	configs, err := s.store.ListConfigs(ctx)
	if err != nil {
		return nil, err
	}

	if q.Scope == "selected" {
		if len(q.MachineIDs) == 0 {
			return nil, errors.New("未选择要导出的机型配置")
		}
		selected := make(map[string]struct{}, len(q.MachineIDs))
		for _, id := range q.MachineIDs {
			selected[strings.TrimSpace(id)] = struct{}{}
		}
		filtered := make([]model.MachineConfig, 0, len(q.MachineIDs))
		for _, c := range configs {
			if _, ok := selected[c.MachineID]; ok {
				filtered = append(filtered, c)
			}
		}
		configs = filtered
	} else if q.Scope == "current" {
		// 机型配置列表在前端分页，这里按页码/页长裁剪
		page := q.Page
		if page < 1 {
			page = 1
		}
		size := q.Size
		if size < 1 {
			size = 20
		}
		start := (page - 1) * size
		if start >= len(configs) {
			return nil, errors.New("当前页没有可导出的机型配置")
		}
		end := start + size
		if end > len(configs) {
			end = len(configs)
		}
		configs = configs[start:end]
	}

	if len(configs) > maxExportRows {
		return nil, fmt.Errorf("导出条数超过上限 %d 条，请缩小筛选范围后重试", maxExportRows)
	}
	return &ConfigExportPlan{
		Configs: configs,
		Columns: resolveExportColumns(q.Fields, configPackageColumns),
	}, nil
}

// WriteConfigPackage 按计划写出机型配置包（ZIP）
func (s *ConfigService) WriteConfigPackage(ctx context.Context, plan *ConfigExportPlan, w io.Writer) error {
	rows := make([][]any, 0, len(plan.Configs))
	for _, c := range plan.Configs {
		row := make([]any, 0, len(plan.Columns))
		for _, col := range plan.Columns {
			switch col.Key {
			case "machineId":
				row = append(row, c.MachineID)
			case "machineName":
				row = append(row, c.MachineName)
			case "configData":
				if len(c.ConfigData) > 0 {
					row = append(row, string(c.ConfigData))
				} else {
					row = append(row, "")
				}
			case "createdAt":
				row = append(row, formatPackageTime(c.CreatedAt))
			case "updatedAt":
				row = append(row, formatPackageTime(c.UpdatedAt))
			}
		}
		rows = append(rows, row)
	}

	return WritePackage(w, PackageWriteOptions{
		WorkbookName: ConfigPackageWorkbookName,
		SheetName:    ConfigPackageSheetName,
		Columns:      plan.Columns,
		Rows:         rows,
		Readme:       packageReadme("机型配置导入导出包说明", configPackageNotes),
	})
}

// configImportDraft 机型配置导入行
type configImportDraft struct {
	rowNumber int
	machineID string
	name      string
	configData string
	issues    []PackageImportIssue
}

// configImportPlan 机型配置导入解析结果
type configImportPlan struct {
	drafts      []*configImportDraft
	existingIDs []string
}

// buildConfigImportPlan 解析并校验机型配置包
func (s *ConfigService) buildConfigImportPlan(ctx context.Context, workbook []byte) (*configImportPlan, error) {
	sheet, err := ParsePackageSheet(workbook, ConfigPackageSheetName, configPackageColumns)
	if err != nil {
		return nil, err
	}
	if len(sheet.Rows) == 0 {
		return nil, errors.New("机型配置表没有数据行")
	}

	existing, err := s.store.ListConfigs(ctx)
	if err != nil {
		return nil, err
	}
	existingSet := make(map[string]struct{}, len(existing))
	existingIDs := make([]string, 0)
	for _, c := range existing {
		existingSet[c.MachineID] = struct{}{}
		existingIDs = append(existingIDs, c.MachineID)
	}

	plan := &configImportPlan{existingIDs: existingIDs}
	seen := map[string]struct{}{}

	for i, row := range sheet.Rows {
		draft := &configImportDraft{
			rowNumber:  sheet.RowNumbers[i],
			machineID:  sheet.Cell(row, "machineId"),
			name:       sheet.Cell(row, "machineName"),
			configData: sheet.Cell(row, "configData"),
		}

		if draft.machineID == "" {
			draft.issues = append(draft.issues, PackageImportIssue{Field: "机型ID", Message: "不能为空"})
		} else if len([]rune(draft.machineID)) > maxMachineIDLength {
			draft.issues = append(draft.issues, PackageImportIssue{Field: "机型ID", Message: fmt.Sprintf("不超过 %d 个字符", maxMachineIDLength)})
		} else if _, dup := seen[draft.machineID]; dup {
			draft.issues = append(draft.issues, PackageImportIssue{Field: "机型ID", Message: "包内重复"})
		} else {
			seen[draft.machineID] = struct{}{}
			if _, ok := existingSet[draft.machineID]; ok {
				draft.issues = append(draft.issues, PackageImportIssue{Field: "机型ID", Message: "系统中已存在该机型配置"})
			}
		}

		if draft.name == "" {
			draft.issues = append(draft.issues, PackageImportIssue{Field: "机型名称", Message: "不能为空"})
		} else if len([]rune(draft.name)) > maxMachineNameLength {
			draft.issues = append(draft.issues, PackageImportIssue{Field: "机型名称", Message: fmt.Sprintf("不超过 %d 个字符", maxMachineNameLength)})
		}

		if draft.configData != "" {
			var probe map[string]interface{}
			if err := json.Unmarshal([]byte(draft.configData), &probe); err != nil {
				draft.issues = append(draft.issues, PackageImportIssue{Field: "配置数据", Message: "不是合法的 JSON 对象"})
			}
		}

		plan.drafts = append(plan.drafts, draft)
	}

	return plan, nil
}

// PreviewConfigImport 预览机型配置包（不写库）
func (s *ConfigService) PreviewConfigImport(ctx context.Context, data []byte) (*PackageImportPreview, error) {
	_, workbook, err := readPackage(data)
	if err != nil {
		return nil, err
	}

	plan, err := s.buildConfigImportPlan(ctx, workbook)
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
			Name:      d.machineID,
			Status:    status,
			Issues:    d.issues,
		})
	}

	return buildImportPreview(rows, plan.existingIDs), nil
}

// ImportConfigs 导入机型配置包：单事务写入，任一行失败整批回滚
func (s *ConfigService) ImportConfigs(ctx context.Context, data []byte) (*PackageImportResult, error) {
	_, workbook, err := readPackage(data)
	if err != nil {
		return nil, err
	}

	plan, err := s.buildConfigImportPlan(ctx, workbook)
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

	configs := make([]*model.MachineConfig, 0, len(plan.drafts))
	for _, d := range plan.drafts {
		cfg := &model.MachineConfig{
			MachineID:   d.machineID,
			MachineName: d.name,
		}
		if d.configData != "" {
			cfg.ConfigData = json.RawMessage(d.configData)
		} else {
			cfg.ConfigData = json.RawMessage("null")
		}
		configs = append(configs, cfg)
	}

	if err := s.store.CreateConfigsBatch(ctx, configs); err != nil {
		return nil, err
	}

	result := &PackageImportResult{
		Created:     len(configs),
		CreatedRefs: []string{},
		IDs:         make([]string, 0, len(configs)),
	}
	for _, c := range configs {
		result.IDs = append(result.IDs, c.MachineID)
	}
	return result, nil
}

// BuildConfigImportTemplate 生成机型配置示例包
func BuildConfigImportTemplate() ([]byte, error) {
	sample := [][]any{
		{"MACHINE-001", "示例机型一", `{"mode":[{"id":"m1","name":"模式一"}]}`, "2026-01-01 10:00:00", "2026-01-01 10:00:00"},
		{"MACHINE-002", "Example Machine 2", `{}`, "2026-01-02 10:00:00", "2026-01-02 10:00:00"},
	}
	return BuildPackageTemplate(ConfigPackageWorkbookName, ConfigPackageSheetName, configPackageColumns, sample, nil,
		packageReadme("机型配置导入导出包说明", configPackageNotes))
}

//#endregion