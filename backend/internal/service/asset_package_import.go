package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strconv"
	"strings"

	"goserver/internal/model"
	"goserver/internal/store"
	"goserver/pkg/imagestore"
)

// ! ----- 素材域导入 -----
//#region

// maxAssetNameLength 素材名称最大长度（对齐数据库字段长度）
const maxAssetNameLength = 255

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
	issues    []PackageImportIssue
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

// isRemoteRef 判断是否远程地址
func isRemoteRef(ref string) bool {
	return strings.HasPrefix(ref, "http://") || strings.HasPrefix(ref, "https://")
}

// buildAssetImportPlan 解析并校验素材包
func (s *AssetService) buildAssetImportPlan(ctx context.Context, files map[string][]byte, workbook []byte, autoCreateTags bool) (*assetImportPlan, error) {
	sheet, err := ParsePackageSheet(workbook, PackageSheetName, assetExportColumns)
	if err != nil {
		return nil, err
	}
	if len(sheet.Rows) == 0 {
		return nil, errors.New("素材表没有数据行")
	}

	// 标签存在性检查
	allTagNames := make([]string, 0)
	for _, row := range sheet.Rows {
		allTagNames = append(allTagNames, splitPackageList(sheet.Cell(row, "tags"))...)
	}
	existingTags, err := s.store.ListTagsByNames(ctx, allTagNames)
	if err != nil {
		return nil, err
	}
	existing := make(map[string]struct{}, len(existingTags))
	for _, t := range existingTags {
		existing[t.Name] = struct{}{}
	}

	plan := &assetImportPlan{}
	missing := make([]string, 0)
	missingSeen := make(map[string]struct{})
	nameSeen := make(map[string]struct{}, len(sheet.Rows))

	for i, row := range sheet.Rows {
		draft := &assetImportDraft{
			rowNumber: sheet.RowNumbers[i],
			name:      sheet.Cell(row, "name"),
			fileRef:   sheet.Cell(row, "file"),
			thumbRef:  sheet.Cell(row, "thumbnail"),
			metadata:  sheet.Cell(row, "metadata"),
			i18n:      map[string]model.AssetI18n{},
		}
		draft.tagNames = splitPackageList(sheet.Cell(row, "tags"))

		// 名称
		if draft.name == "" {
			draft.issues = append(draft.issues, PackageImportIssue{Field: "名称", Message: "不能为空"})
		} else if len([]rune(draft.name)) > maxAssetNameLength {
			draft.issues = append(draft.issues, PackageImportIssue{Field: "名称", Message: fmt.Sprintf("不超过 %d 个字符", maxAssetNameLength)})
		} else if _, dup := nameSeen[draft.name]; dup {
			draft.issues = append(draft.issues, PackageImportIssue{Field: "名称", Message: "包内重复"})
		} else {
			nameSeen[draft.name] = struct{}{}
		}

		// 素材文件
		if draft.fileRef == "" {
			draft.issues = append(draft.issues, PackageImportIssue{Field: "素材文件", Message: "不能为空"})
		} else if !isRemoteRef(draft.fileRef) {
			if _, ok := lookupPackageFile(files, draft.fileRef); !ok {
				draft.issues = append(draft.issues, PackageImportIssue{Field: "素材文件", Message: "包内找不到该文件：" + draft.fileRef})
			}
		}

		// 缩略图
		if draft.thumbRef != "" && !isRemoteRef(draft.thumbRef) {
			if _, ok := lookupPackageFile(files, draft.thumbRef); !ok {
				draft.issues = append(draft.issues, PackageImportIssue{Field: "缩略图", Message: "包内找不到该文件：" + draft.thumbRef})
			}
		}

		// 标签
		for _, tag := range draft.tagNames {
			if _, ok := existing[tag]; ok {
				continue
			}
			if _, dup := missingSeen[tag]; !dup {
				missingSeen[tag] = struct{}{}
				missing = append(missing, tag)
			}
			if !autoCreateTags {
				draft.issues = append(draft.issues, PackageImportIssue{Field: "标签", Message: "标签不存在：" + tag})
			}
		}

		// 扩展信息
		if draft.metadata != "" && draft.metadata != "null" {
			var probe map[string]interface{}
			if err := json.Unmarshal([]byte(draft.metadata), &probe); err != nil {
				draft.issues = append(draft.issues, PackageImportIssue{Field: "扩展信息", Message: "不是合法的 JSON 对象"})
			}
		}

		// 多语言：按名称匹配
		for locale, value := range sheet.I18n[draft.name] {
			draft.i18n[locale] = model.AssetI18n{Name: value}
		}

		plan.drafts = append(plan.drafts, draft)
	}

	plan.missingTags = missing
	return plan, nil
}

// splitPackageList 按逗号切分多值列
func splitPackageList(raw string) []string {
	out := make([]string, 0)
	for _, item := range strings.Split(raw, ",") {
		item = strings.TrimSpace(item)
		if item != "" {
			out = append(out, item)
		}
	}
	return out
}

// PreviewAssetImport 预览导入包（不写库）
func (s *AssetService) PreviewAssetImport(ctx context.Context, data []byte, autoCreateTags bool) (*PackageImportPreview, error) {
	files, workbook, err := readPackage(data)
	if err != nil {
		return nil, err
	}

	plan, err := s.buildAssetImportPlan(ctx, files, workbook, autoCreateTags)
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
			Name:      d.name,
			Status:    status,
			Issues:    d.issues,
		})
	}

	return buildImportPreview(rows, plan.missingTags), nil
}

// ImportAssets 导入素材包：图片落盘 + 单事务写库，任一行失败整批回滚
func (s *AssetService) ImportAssets(ctx context.Context, data []byte, autoCreateTags bool) (*PackageImportResult, error) {
	files, workbook, err := readPackage(data)
	if err != nil {
		return nil, err
	}

	plan, err := s.buildAssetImportPlan(ctx, files, workbook, autoCreateTags)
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
			content, ok := lookupPackageFile(files, d.fileRef)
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
				content, ok := lookupPackageFile(files, d.thumbRef)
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

	result := &PackageImportResult{
		Created:     len(rows),
		CreatedRefs: createdTags,
		IDs:         make([]string, 0, len(rows)),
	}
	if result.CreatedRefs == nil {
		result.CreatedRefs = []string{}
	}
	for _, r := range rows {
		if r.Asset != nil {
			result.IDs = append(result.IDs, strconv.Itoa(r.Asset.ID))
		}
	}
	return result, nil
}

//#endregion