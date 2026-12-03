package service

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

// ! ----- 通用导入导出包（ZIP + Excel）-----
//
// 所有业务域共用同一套包结构，导出与导入完全对称：
//
//	<workbook>.xlsx   数据表（Sheet「数据」）+ 多语言表（Sheet「i18n」）
//	images/           图片目录（可选），Excel 中以相对路径引用
//	README.txt        结构说明
//
//#region

// 通用限制
const (
	// maxPackageSize 导入包最大字节数（200MB）
	maxPackageSize = 200 * 1024 * 1024
	// maxPackageFileSize 包内单文件最大字节数（20MB）
	maxPackageFileSize = 20 * 1024 * 1024
	// maxPackageFiles 包内文件数上限
	maxPackageFiles = 3000
	// maxPackageRows 导入行数上限
	maxPackageRows = 2000
)

// 通用文件名
const (
	// PackageReadmeName 包内说明文件
	PackageReadmeName = "README.txt"
	// PackageWarnName 包内告警清单
	PackageWarnName = "warnings.txt"
	// PackageImageDir 包内图片目录
	PackageImageDir = "images"
)

// PackageColumn 导出列定义（Key 为字段标识，Title 为 Excel 表头）
type PackageColumn struct {
	Key   string
	Title string
	// Aliases 导入时可接受的表头别名（不含 Key 本身）
	Aliases []string
}

// PackageI18nRow 多语言行（key 对应数据表的主名称）
type PackageI18nRow struct {
	Key    string
	Locale string
	Value  string
}

// PackageSheet 解析后的数据表
type PackageSheet struct {
	// Headers 字段 key -> 列索引
	Headers map[string]int
	// Rows 数据行
	Rows [][]string
	// RowNumbers 每行对应的 Excel 行号（表头为第 1 行）
	RowNumbers []int
	// I18n 主名称 -> 语言 -> 译文
	I18n map[string]map[string]string
}

// Cell 取单元格文本
func (s *PackageSheet) Cell(row []string, key string) string {
	idx, ok := s.Headers[key]
	if !ok || idx >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[idx])
}

// readPackage 解 ZIP：取出 Excel 与其它文件
func readPackage(data []byte) (map[string][]byte, []byte, error) {
	if len(data) == 0 {
		return nil, nil, errors.New("导入包为空")
	}
	if len(data) > maxPackageSize {
		return nil, nil, fmt.Errorf("导入包超过上限 %d MB", maxPackageSize/1024/1024)
	}

	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, nil, errors.New("不是合法的 ZIP 文件")
	}

	files := map[string][]byte{}
	var workbook []byte

	for _, entry := range zr.File {
		if entry.FileInfo().IsDir() {
			continue
		}
		if len(files) >= maxPackageFiles {
			return nil, nil, fmt.Errorf("包内文件数超过上限 %d 个", maxPackageFiles)
		}

		name, err := safeZipEntryName(entry.Name)
		if err != nil {
			return nil, nil, err
		}

		rc, err := entry.Open()
		if err != nil {
			return nil, nil, fmt.Errorf("读取包内文件失败：%s", name)
		}
		content, err := io.ReadAll(io.LimitReader(rc, maxPackageFileSize+1))
		rc.Close()
		if err != nil {
			return nil, nil, fmt.Errorf("读取包内文件失败：%s", name)
		}
		if len(content) > maxPackageFileSize {
			return nil, nil, fmt.Errorf("包内文件 %s 超过 %d MB", name, maxPackageFileSize/1024/1024)
		}

		if strings.HasSuffix(strings.ToLower(name), ".xlsx") && workbook == nil {
			workbook = content
			continue
		}
		files[name] = content
	}

	if workbook == nil {
		return nil, nil, errors.New("包内未找到 Excel 文件（.xlsx）")
	}
	return files, workbook, nil
}

// safeZipEntryName 规范化包内路径，拒绝目录穿越
func safeZipEntryName(name string) (string, error) {
	normalized := strings.ReplaceAll(name, "\\", "/")
	normalized = path.Clean(normalized)
	if normalized == "." || normalized == "/" {
		return "", errors.New("包内存在非法路径")
	}
	if strings.HasPrefix(normalized, "../") || strings.HasPrefix(normalized, "/") {
		return "", fmt.Errorf("包内存在非法路径：%s", name)
	}
	return normalized, nil
}

// lookupPackageFile 在包内查找文件，容忍只写文件名的写法
func lookupPackageFile(files map[string][]byte, ref string) ([]byte, bool) {
	ref = strings.TrimSpace(strings.ReplaceAll(ref, "\\", "/"))
	if ref == "" {
		return nil, false
	}
	normalized := path.Clean(strings.TrimPrefix(ref, "./"))
	if data, ok := files[normalized]; ok {
		return data, true
	}

	base := path.Base(normalized)
	if base == "" || base == "." || base == "/" {
		return nil, false
	}
	for _, dir := range []string{PackageImageDir, ""} {
		prefix := ""
		if dir != "" {
			prefix = dir + "/"
		}
		if data, ok := files[prefix+base]; ok {
			return data, true
		}
	}
	return nil, false
}

// matchPackageHeader 表头名 -> 字段 key
func matchPackageHeader(header string, columns []PackageColumn) string {
	h := strings.TrimSpace(strings.ToLower(header))
	if h == "" {
		return ""
	}
	for _, col := range columns {
		if strings.ToLower(col.Title) == h {
			return col.Key
		}
		for _, alias := range col.Aliases {
			if strings.ToLower(alias) == h {
				return col.Key
			}
		}
	}
	return ""
}

// ParsePackageSheet 解析 Excel：数据表 + i18n 表
func ParsePackageSheet(workbook []byte, sheetName string, columns []PackageColumn) (*PackageSheet, error) {
	f, err := excelize.OpenReader(bytes.NewReader(workbook))
	if err != nil {
		return nil, errors.New("Excel 文件无法解析，请确认未损坏")
	}
	defer f.Close()

	sheet := sheetName
	hasSheet := false
	for _, name := range f.GetSheetList() {
		if name == sheetName {
			hasSheet = true
			break
		}
	}
	if !hasSheet {
		list := f.GetSheetList()
		if len(list) == 0 {
			return nil, errors.New("Excel 中没有工作表")
		}
		sheet = list[0]
	}

	rows, err := f.GetRows(sheet)
	if err != nil {
		return nil, errors.New("读取数据表失败")
	}
	if len(rows) == 0 {
		return nil, errors.New("数据表为空")
	}

	headers := make(map[string]int)
	for i, h := range rows[0] {
		if key := matchPackageHeader(h, columns); key != "" {
			if _, dup := headers[key]; !dup {
				headers[key] = i
			}
		}
	}

	result := &PackageSheet{Headers: headers, I18n: map[string]map[string]string{}}

	for i := 1; i < len(rows); i++ {
		row := rows[i]
		if len(row) == 0 {
			continue
		}
		empty := true
		for _, v := range row {
			if strings.TrimSpace(v) != "" {
				empty = false
				break
			}
		}
		if empty {
			continue
		}
		result.Rows = append(result.Rows, row)
		result.RowNumbers = append(result.RowNumbers, i+1)
		if len(result.Rows) > maxPackageRows {
			return nil, fmt.Errorf("导入行数超过上限 %d 行", maxPackageRows)
		}
	}

	// i18n 表（可选）
	if i18nRows, err := f.GetRows("i18n"); err == nil && len(i18nRows) > 1 {
		for _, row := range i18nRows[1:] {
			if len(row) < 3 {
				continue
			}
			key := strings.TrimSpace(row[0])
			locale := strings.TrimSpace(row[1])
			value := strings.TrimSpace(row[2])
			if key == "" || locale == "" {
				continue
			}
			if result.I18n[key] == nil {
				result.I18n[key] = map[string]string{}
			}
			result.I18n[key][locale] = value
		}
	}

	return result, nil
}

// ! ----- 导入结果（各业务域共用）-----
//#region

// PackageImportIssue 导入单行的问题
type PackageImportIssue struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// PackageImportRowPreview 导入单行的预览结果
type PackageImportRowPreview struct {
	RowNumber int                `json:"rowNumber"`
	Name      string             `json:"name"`
	Status    string             `json:"status"` // valid / invalid
	Issues    []PackageImportIssue `json:"issues,omitempty"`
}

// PackageImportPreview 导入预览结果（不写库）
type PackageImportPreview struct {
	Total   int                     `json:"total"`
	Valid   int                     `json:"valid"`
	Invalid int                     `json:"invalid"`
	Rows    []PackageImportRowPreview `json:"rows"`
	// MissingRefs 引用了但系统中不存在的关联项（标签、分类等）
	MissingRefs []string `json:"missingRefs"`
}

// PackageImportResult 导入提交结果
type PackageImportResult struct {
	Created int      `json:"created"`
	// CreatedRefs 本次自动创建的关联项
	CreatedRefs []string `json:"createdRefs"`
	// IDs 新建记录的主键
	IDs []string `json:"ids"`
}

// buildImportPreview 由逐行结果组装预览
func buildImportPreview(rows []PackageImportRowPreview, missingRefs []string) *PackageImportPreview {
	preview := &PackageImportPreview{
		Total:       len(rows),
		Rows:        rows,
		MissingRefs: missingRefs,
	}
	if preview.Rows == nil {
		preview.Rows = []PackageImportRowPreview{}
	}
	if preview.MissingRefs == nil {
		preview.MissingRefs = []string{}
	}
	for _, row := range rows {
		if row.Status == "invalid" {
			preview.Invalid++
		} else {
			preview.Valid++
		}
	}
	return preview
}

//#endregion

// PackageWriteOptions 写包参数
type PackageWriteOptions struct {
	// WorkbookName 包内 Excel 文件名
	WorkbookName string
	// SheetName 数据表 Sheet 名
	SheetName string
	// Columns 导出列（顺序即列序）
	Columns []PackageColumn
	// Rows 数据行（与 Columns 对齐）
	Rows [][]any
	// RowsBuilder 动态构造数据行（优先于 Rows），在额外文件写入之后调用
	RowsBuilder func() [][]any
	// I18nRows 多语言行
	I18nRows []PackageI18nRow
	// Readme 包内说明
	Readme string
	// Warnings 告警清单（写入 warnings.txt）
	Warnings []string
	// ExtraFiles 在写 Excel 之前注入额外文件（如 images/）
	ExtraFiles func(zw *zip.Writer) error
}

// WritePackage 写出 ZIP 包：Excel（数据表 + i18n 表）+ 说明
func WritePackage(w io.Writer, opts PackageWriteOptions) error {
	zw := zip.NewWriter(w)

	if opts.ExtraFiles != nil {
		if err := opts.ExtraFiles(zw); err != nil {
			return err
		}
	}

	f := excelize.NewFile()
	defer f.Close()

	idx, err := f.NewSheet(opts.SheetName)
	if err != nil {
		return err
	}
	f.SetActiveSheet(idx)
	f.DeleteSheet("Sheet1")

	headers := make([]interface{}, 0, len(opts.Columns))
	for _, col := range opts.Columns {
		headers = append(headers, col.Title)
	}
	if err := f.SetSheetRow(opts.SheetName, "A1", &headers); err != nil {
		return err
	}

	rows := opts.Rows
	if opts.RowsBuilder != nil {
		rows = opts.RowsBuilder()
	}
	for i, row := range rows {
		cell, _ := excelize.CoordinatesToCellName(1, i+2)
		if err := f.SetSheetRow(opts.SheetName, cell, &row); err != nil {
			return err
		}
	}

	if _, err := f.NewSheet("i18n"); err != nil {
		return err
	}
	if err := f.SetSheetRow("i18n", "A1", &[]interface{}{"key", "locale", "value"}); err != nil {
		return err
	}
	for i, row := range opts.I18nRows {
		cell, _ := excelize.CoordinatesToCellName(1, i+2)
		if err := f.SetSheetRow("i18n", cell, &[]interface{}{row.Key, row.Locale, row.Value}); err != nil {
			return err
		}
	}

	buf, err := f.WriteToBuffer()
	if err != nil {
		return err
	}

	header := &zip.FileHeader{Name: opts.WorkbookName, Method: zip.Deflate}
	header.SetModTime(time.Now())
	wr, err := zw.CreateHeader(header)
	if err != nil {
		return err
	}
	if _, err := wr.Write(buf.Bytes()); err != nil {
		return err
	}

	if opts.Readme != "" {
		readme, err := zw.Create(PackageReadmeName)
		if err != nil {
			return err
		}
		if _, err := readme.Write([]byte(opts.Readme)); err != nil {
			return err
		}
	}

	if len(opts.Warnings) > 0 {
		warn, err := zw.Create(PackageWarnName)
		if err != nil {
			return err
		}
		text := "以下内容未能写入压缩包，Excel 中对应列为空，导入时需补齐：\n\n" + strings.Join(opts.Warnings, "\n") + "\n"
		if _, err := warn.Write([]byte(text)); err != nil {
			return err
		}
	}

	return zw.Close()
}

// BuildPackageTemplate 生成示例包（只有 Excel 与说明）
func BuildPackageTemplate(workbookName, sheetName string, columns []PackageColumn, sampleRows [][]any, i18nRows []PackageI18nRow, readme string) ([]byte, error) {
	var buf bytes.Buffer
	err := WritePackage(&buf, PackageWriteOptions{
		WorkbookName: workbookName,
		SheetName:    sheetName,
		Columns:      columns,
		Rows:         sampleRows,
		I18nRows:     i18nRows,
		Readme:       readme,
	})
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// joinLocaleList 语言数组转逗号分隔文本
func joinLocaleList(locales []string) string {
	return strings.Join(locales, ",")
}

// formatPackageTime 时间格式化
func formatPackageTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}

// packageReadme 生成通用说明文本
func packageReadme(title string, sheetNotes []string) string {
	var b strings.Builder
	b.WriteString(title)
	b.WriteString("\n====================\n\n目录结构\n--------\n")
	b.WriteString("xlsx 文件      数据表（Sheet「数据」）与多语言翻译表（Sheet「i18n」）\n")
	b.WriteString("images/        图片文件，Excel 中以相对路径引用，例如 images/a_1.png\n")
	b.WriteString("README.txt     本说明\n\n数据表列\n--------\n")
	for _, note := range sheetNotes {
		b.WriteString(note)
		b.WriteString("\n")
	}
	b.WriteString("\ni18n 表列\n---------\n")
	b.WriteString("key         主名称（对应数据表的名称列）\n")
	b.WriteString("locale      语言代码，如 zh / en / ja\n")
	b.WriteString("value       该语言下的名称\n\n说明\n----\n")
	b.WriteString("1. 直接修改本包后重新上传即可导入，导出结构与导入结构完全一致。\n")
	b.WriteString("2. 请保持 ZIP 内文件与目录层级不变，不要额外套一层父目录，否则相对路径会失效。\n")
	b.WriteString("3. 时间、计数等列为导出参考信息，导入时以系统实际数据为准。\n")
	return b.String()
}