package service

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"

	"goserver/internal/model"
	"goserver/internal/store"
	"goserver/pkg/imagestore"

	"github.com/xuri/excelize/v2"
)

// ! ----- 导入包限制 -----
//#region

const (
	// maxImportPackageSize 导入包最大字节数（200MB）
	maxImportPackageSize = 200 * 1024 * 1024
	// maxImportFileSize 包内单文件最大字节数（20MB）
	maxImportFileSize = 20 * 1024 * 1024
	// maxImportFiles 包内文件数上限
	maxImportFiles = 3000
	// maxImportRows 导入行数上限
	maxImportRows = 2000
	// maxAssetNameLength 素材名称最大长度（对齐数据库字段长度）
	maxAssetNameLength = 255
)

//#endregion

// ! ----- 对外数据结构 -----
//#region

// AssetImportIssue 导入单行的问题
type AssetImportIssue struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// AssetImportRowPreview 导入单行的预览结果
type AssetImportRowPreview struct {
	RowNumber int                `json:"rowNumber"`
	Name      string             `json:"name"`
	Status    string             `json:"status"` // valid / invalid
	Issues    []AssetImportIssue `json:"issues,omitempty"`
}

// AssetImportPreview 导入预览结果（不写库）
type AssetImportPreview struct {
	Total       int                     `json:"total"`
	Valid       int                     `json:"valid"`
	Invalid     int                     `json:"invalid"`
	Rows        []AssetImportRowPreview `json:"rows"`
	MissingTags []string                `json:"missingTags"`
}

// AssetImportResult 导入提交结果
type AssetImportResult struct {
	Created     int      `json:"created"`
	CreatedTags []string `json:"createdTags"`
	AssetIDs    []int    `json:"assetIds"`
}

//#endregion

// ! ----- 包解析内部结构 -----
//#region

// assetImportPackage 已解开的导入包
type assetImportPackage struct {
	// files 包内文件：相对路径 -> 内容
	files map[string][]byte
	// workbook Excel 内容
	workbook []byte
}

// assetImportDraft 导入包中的一行（尚未落库）
type assetImportDraft struct {
	rowNumber int
	name      string
	fileRef   string
	thumbRef  string
	tagNames  []string
	metadata  string
	i18n      map[string]model.AssetI18n
	asset     *model.DesignAsset
	issues    []AssetImportIssue
}

// assetImportPlan 解析与校验结果
type assetImportPlan struct {
	drafts      []*assetImportDraft
	missingTags []string
}

// invalidRows 返回有问题的行
func (p *assetImportPlan) invalidRows() []*assetImportDraft {
	out := make([]*assetImportDraft, 0)
	for _, d := range p.drafts {
		if len(d.issues) > 0 {
			out = append(out, d)
		}
	}
	return out
}

//#endregion

// ! ----- ZIP 解包 -----
//#region

// readAssetPackage 解析导入包：解 ZIP、取 Excel、防目录穿越
func readAssetPackage(data []byte) (*assetImportPackage, error) {
	if len(data) == 0 {
		return nil, errors.New("导入包为空")
	}
	if len(data) > maxImportPackageSize {
		return nil, fmt.Errorf("导入包超过上限 %d MB", maxImportPackageSize/1024/1024)
	}

	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, errors.New("不是合法的 ZIP 文件")
	}

	pkg := &assetImportPackage{files: map[string][]byte{}}

	for _, entry := range zr.File {
		if entry.FileInfo().IsDir() {
			continue
		}
		if len(pkg.files) >= maxImportFiles {
			return nil, fmt.Errorf("包内文件数超过上限 %d 个", maxImportFiles)
		}

		name, err := safeZipEntryName(entry.Name)
		if err != nil {
			return nil, err
		}

		rc, err := entry.Open()
		if err != nil {
			return nil, fmt.Errorf("读取包内文件失败：%s", name)
		}
		content, err := io.ReadAll(io.LimitReader(rc, maxImportFileSize+1))
		rc.Close()
		if err != nil {
			return nil, fmt.Errorf("读取包内文件失败：%s", name)
		}
		if len(content) > maxImportFileSize {
			return nil, fmt.Errorf("包内文件 %s 超过 %d MB", name, maxImportFileSize/1024/1024)
		}

		lower := strings.ToLower(name)
		if strings.HasSuffix(lower, ".xlsx") && pkg.workbook == nil {
			pkg.workbook = content
			continue
		}
		pkg.files[name] = content
	}

	if pkg.workbook == nil {
		return nil, errors.New("包内未找到 Excel 文件（.xlsx）")
	}
	return pkg, nil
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

// lookupFile 在包内查找文件，容忍路径写法差异（去掉前导 ./ 或 images/ 前缀）
func (p *assetImportPackage) lookupFile(ref string) ([]byte, bool) {
	ref = strings.TrimSpace(strings.ReplaceAll(ref, "\\", "/"))
	if ref == "" {
		return nil, false
	}
	normalized := path.Clean(strings.TrimPrefix(ref, "./"))
	if data, ok := p.files[normalized]; ok {
		return data, true
	}

	// 回退：只写了文件名（如 sample_1.png）而实际放在 images/ 下
	base := path.Base(normalized)
	if base == "" || base == "." || base == "/" {
		return nil, false
	}
	for _, dir := range []string{PackageImageDir, ""} {
		prefix := ""
		if dir != "" {
			prefix = dir + "/"
		}
		if data, ok := p.files[prefix+base]; ok {
			return data, true
		}
	}
	return nil, false
}

//#endregion

// ! ----- Excel 解析 -----
//#region

// importColumnAliases 各字段可接受的表头写法
var importColumnAliases = map[string][]string{
	"name":      {"名称", "素材名称", "name"},
	"file":      {"素材文件", "素材文件路径", "素材文件URL", "图片", "file", "fileURL"},
	"thumbnail": {"缩略图", "缩略图路径", "缩略图URL", "thumbnail"},
	"tags":      {"标签", "标签名", "tags"},
	"type":      {"类型", "type"},
	"size":      {"大小", "大小(字节)", "size"},
	"locale":    {"语言", "locale"},
	"createdAt": {"创建时间", "createdAt"},
	"updatedAt": {"更新时间", "updatedAt"},
	"metadata":  {"扩展信息", "metadata"},
}

// matchImportHeader 表头名 -> 字段 key
func matchImportHeader(header string) string {
	h := strings.TrimSpace(strings.ToLower(header))
	if h == "" {
		return ""
	}
	for key, aliases := range importColumnAliases {
		for _, alias := range aliases {
			if strings.ToLower(alias) == h {
				return key
			}
		}
	}
	return ""
}

// parseWorkbookRows 读取素材表并解析为草稿行
func parseWorkbookRows(workbook []byte) ([]*assetImportDraft, error) {
	f, err := excelize.OpenReader(bytes.NewReader(workbook))
	if err != nil {
		return nil, errors.New("Excel 文件无法解析，请确认未损坏")
	}
	defer f.Close()

	sheet := PackageSheetName
	hasSheet := false
	for _, name := range f.GetSheetList() {
		if name == PackageSheetName {
			hasSheet = true
			break
		}
	}
	if !hasSheet {
		// 退化为第一个 Sheet
		list := f.GetSheetList()
		if len(list) == 0 {
			return nil, errors.New("Excel 中没有工作表")
		}
		sheet = list[0]
	}

	rows, err := f.GetRows(sheet)
	if err != nil {
		return nil, errors.New("读取素材表失败")
	}
	if len(rows) == 0 {
		return nil, errors.New("素材表为空")
	}

	// 表头映射
	headerMap := make(map[string]int)
	for i, h := range rows[0] {
		if key := matchImportHeader(h); key != "" {
			if _, dup := headerMap[key]; !dup {
				headerMap[key] = i
			}
		}
	}
	if _, ok := headerMap["name"]; !ok {
		return nil, errors.New("素材表缺少「名称」列")
	}
	if _, ok := headerMap["file"]; !ok {
		return nil, errors.New("素材表缺少「素材文件」列")
	}

	cell := func(row []string, key string) string {
		idx, ok := headerMap[key]
		if !ok || idx >= len(row) {
			return ""
		}
		return strings.TrimSpace(row[idx])
	}

	// 数据行（Excel 行号从 1 开始，表头是第 1 行）
	drafts := make([]*assetImportDraft, 0, len(rows)-1)
	for i := 1; i < len(rows); i++ {
		row := rows[i]
		if len(row) == 0 {
			continue
		}
		// 整行为空则跳过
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

		draft := &assetImportDraft{
			rowNumber: i + 1,
			name:      cell(row, "name"),
			fileRef:   cell(row, "file"),
			thumbRef:  cell(row, "thumbnail"),
			metadata:  cell(row, "metadata"),
			i18n:      map[string]model.AssetI18n{},
		}
		for _, tag := range strings.Split(cell(row, "tags"), ",") {
			tag = strings.TrimSpace(tag)
			if tag != "" {
				draft.tagNames = append(draft.tagNames, tag)
			}
		}
		drafts = append(drafts, draft)

		if len(drafts) > maxImportRows {
			return nil, fmt.Errorf("导入行数超过上限 %d 行", maxImportRows)
		}
	}

	return drafts, nil
}

// parseWorkbookI18n 读取 i18n 表：素材名称 -> 多语言内容
func parseWorkbookI18n(workbook []byte) (map[string]map[string]model.AssetI18n, error) {
	result := map[string]map[string]model.AssetI18n{}

	f, err := excelize.OpenReader(bytes.NewReader(workbook))
	if err != nil {
		return result, nil // i18n 表缺失不影响主流程
	}
	defer f.Close()

	hasSheet := false
	for _, name := range f.GetSheetList() {
		if name == PackageI18nSheetName {
			hasSheet = true
			break
		}
	}
	if !hasSheet {
		return result, nil
	}

	rows, err := f.GetRows(PackageI18nSheetName)
	if err != nil || len(rows) == 0 {
		return result, nil
	}

	for i := 1; i < len(rows); i++ {
		row := rows[i]
		if len(row) < 3 {
			continue
		}
		key := strings.TrimSpace(row[0])
		locale := strings.TrimSpace(row[1])
		value := strings.TrimSpace(row[2])
		if key == "" || locale == "" {
			continue
		}
		if result[key] == nil {
			result[key] = map[string]model.AssetI18n{}
		}
		result[key][locale] = model.AssetI18n{Name: value}
	}
	return result, nil
}

//#endregion

// ! ----- 校验 -----
//#region

// isRemoteRef 判断是否远程地址
func isRemoteRef(ref string) bool {
	return strings.HasPrefix(ref, "http://") || strings.HasPrefix(ref, "https://")
}

// buildImportPlan 解析并校验导入包，返回逐行结果
func (s *AssetService) buildImportPlan(ctx context.Context, pkg *assetImportPackage, autoCreateTags bool) (*assetImportPlan, error) {
	drafts, err := parseWorkbookRows(pkg.workbook)
	if err != nil {
		return nil, err
	}
	if len(drafts) == 0 {
		return nil, errors.New("素材表没有数据行")
	}

	i18nMap, err := parseWorkbookI18n(pkg.workbook)
	if err != nil {
		return nil, err
	}

	// 标签存在性检查
	allTagNames := make([]string, 0)
	for _, d := range drafts {
		allTagNames = append(allTagNames, d.tagNames...)
	}
	existingTags, err := s.store.ListTagsByNames(ctx, allTagNames)
	if err != nil {
		return nil, err
	}
	existing := make(map[string]struct{}, len(existingTags))
	for _, t := range existingTags {
		existing[t.Name] = struct{}{}
	}

	plan := &assetImportPlan{drafts: drafts}
	missing := make([]string, 0)
	missingSeen := make(map[string]struct{})

	nameSeen := make(map[string]struct{}, len(drafts))

	for _, d := range drafts {
		// 名称
		if d.name == "" {
			d.issues = append(d.issues, AssetImportIssue{Field: "名称", Message: "不能为空"})
		} else if len([]rune(d.name)) > maxAssetNameLength {
			d.issues = append(d.issues, AssetImportIssue{Field: "名称", Message: fmt.Sprintf("不超过 %d 个字符", maxAssetNameLength)})
		} else if _, dup := nameSeen[d.name]; dup {
			d.issues = append(d.issues, AssetImportIssue{Field: "名称", Message: "包内重复"})
		} else {
			nameSeen[d.name] = struct{}{}
		}

		// 素材文件
		if d.fileRef == "" {
			d.issues = append(d.issues, AssetImportIssue{Field: "素材文件", Message: "不能为空"})
		} else if !isRemoteRef(d.fileRef) {
			if _, ok := pkg.lookupFile(d.fileRef); !ok {
				d.issues = append(d.issues, AssetImportIssue{Field: "素材文件", Message: "包内找不到该文件：" + d.fileRef})
			}
		}

		// 缩略图
		if d.thumbRef != "" && !isRemoteRef(d.thumbRef) {
			if _, ok := pkg.lookupFile(d.thumbRef); !ok {
				d.issues = append(d.issues, AssetImportIssue{Field: "缩略图", Message: "包内找不到该文件：" + d.thumbRef})
			}
		}

		// 标签
		for _, tag := range d.tagNames {
			if _, ok := existing[tag]; ok {
				continue
			}
			if _, dup := missingSeen[tag]; !dup {
				missingSeen[tag] = struct{}{}
				missing = append(missing, tag)
			}
			if !autoCreateTags {
				d.issues = append(d.issues, AssetImportIssue{Field: "标签", Message: "标签不存在：" + tag})
			}
		}

		// 扩展信息
		if d.metadata != "" && d.metadata != "null" {
			var probe map[string]interface{}
			if err := json.Unmarshal([]byte(d.metadata), &probe); err != nil {
				d.issues = append(d.issues, AssetImportIssue{Field: "扩展信息", Message: "不是合法的 JSON 对象"})
			}
		}

		// 多语言：按名称匹配
		if translations, ok := i18nMap[d.name]; ok {
			d.i18n = translations
		}
	}

	plan.missingTags = missing
	return plan, nil
}

//#endregion

// ! ----- 预览与导入 -----
//#region

// PreviewAssetImport 预览导入包（不写库）
func (s *AssetService) PreviewAssetImport(ctx context.Context, data []byte, autoCreateTags bool) (*AssetImportPreview, error) {
	pkg, err := readAssetPackage(data)
	if err != nil {
		return nil, err
	}

	plan, err := s.buildImportPlan(ctx, pkg, autoCreateTags)
	if err != nil {
		return nil, err
	}

	preview := &AssetImportPreview{
		Total:       len(plan.drafts),
		Rows:        make([]AssetImportRowPreview, 0, len(plan.drafts)),
		MissingTags: plan.missingTags,
	}
	if preview.MissingTags == nil {
		preview.MissingTags = []string{}
	}

	for _, d := range plan.drafts {
		status := "valid"
		if len(d.issues) > 0 {
			status = "invalid"
			preview.Invalid++
		} else {
			preview.Valid++
		}
		preview.Rows = append(preview.Rows, AssetImportRowPreview{
			RowNumber: d.rowNumber,
			Name:      d.name,
			Status:    status,
			Issues:    d.issues,
		})
	}

	return preview, nil
}

// ImportAssets 导入素材包：图片落盘 + 单事务写库，任一行失败整批回滚
func (s *AssetService) ImportAssets(ctx context.Context, data []byte, autoCreateTags bool) (*AssetImportResult, error) {
	pkg, err := readAssetPackage(data)
	if err != nil {
		return nil, err
	}

	plan, err := s.buildImportPlan(ctx, pkg, autoCreateTags)
	if err != nil {
		return nil, err
	}

	// 整批事务：存在无效行则不写入任何数据
	if invalid := plan.invalidRows(); len(invalid) > 0 {
		return nil, fmt.Errorf("有 %d 行数据校验未通过，请修正后重新导入", len(invalid))
	}

	// 图片落盘（文件写入无法参与数据库事务，失败时补偿删除）
	savedFiles := make([]string, 0, len(plan.drafts)*2)
	cleanup := func() {
		for _, url := range savedFiles {
			imagestore.Remove(url)
		}
	}

	rows := make([]model.AssetImportRow, 0, len(plan.drafts))
	for _, d := range plan.drafts {
		asset := &model.DesignAsset{
			Name:     d.name,
			Metadata: json.RawMessage(d.metadata),
		}
		if asset.Metadata == nil || len(asset.Metadata) == 0 {
			asset.Metadata = json.RawMessage("null")
		}
		asset.I18n = d.i18n

		// 主图
		if isRemoteRef(d.fileRef) {
			asset.FileURL = d.fileRef
		} else {
			content, ok := pkg.lookupFile(d.fileRef)
			if !ok {
				cleanup()
				return nil, fmt.Errorf("第 %d 行的素材文件在包内丢失：%s", d.rowNumber, d.fileRef)
			}
			url, err := imagestore.Save(bytes.NewReader(content), path.Base(d.fileRef))
			if err != nil {
				cleanup()
				return nil, fmt.Errorf("第 %d 行的素材文件保存失败：%v", d.rowNumber, err)
			}
			asset.FileURL = url
			savedFiles = append(savedFiles, url)
		}

		// 缩略图：未指定时由服务端生成
		if d.thumbRef != "" {
			if isRemoteRef(d.thumbRef) {
				thumb := d.thumbRef
				asset.Thumbnail = &thumb
			} else {
				content, ok := pkg.lookupFile(d.thumbRef)
				if !ok {
					cleanup()
					return nil, fmt.Errorf("第 %d 行的缩略图在包内丢失：%s", d.rowNumber, d.thumbRef)
				}
				url, err := imagestore.Save(bytes.NewReader(content), path.Base(d.thumbRef))
				if err != nil {
					cleanup()
					return nil, fmt.Errorf("第 %d 行的缩略图保存失败：%v", d.rowNumber, err)
				}
				asset.Thumbnail = &url
				savedFiles = append(savedFiles, url)
			}
		}

		fillAssetInfo(asset)
		if asset.Thumbnail == nil && asset.FileURL != "" {
			asset.Thumbnail = generateThumbnail(asset.FileURL)
			if asset.Thumbnail != nil {
				savedFiles = append(savedFiles, *asset.Thumbnail)
			}
		}

		rows = append(rows, model.AssetImportRow{Asset: asset, TagNames: d.tagNames})
	}

	createdTags, err := s.store.CreateAssetsImport(ctx, rows, autoCreateTags)
	if err != nil {
		cleanup()
		if errors.Is(err, store.ErrTagNotFound) {
			return nil, errors.New("包内引用了不存在的标签，请开启「自动创建缺失标签」或先创建标签")
		}
		return nil, err
	}

	result := &AssetImportResult{
		Created:     len(rows),
		CreatedTags: createdTags,
		AssetIDs:    make([]int, 0, len(rows)),
	}
	if result.CreatedTags == nil {
		result.CreatedTags = []string{}
	}
	for _, r := range rows {
		if r.Asset != nil {
			result.AssetIDs = append(result.AssetIDs, r.Asset.ID)
		}
	}
	return result, nil
}

//#endregion
