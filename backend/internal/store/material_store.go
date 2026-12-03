package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"goserver/internal/model"
	"log/slog"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MaterialStore interface {
	// 材料
	CreateMaterial(ctx context.Context, m *model.Material) error
	UpdateMaterial(ctx context.Context, m *model.Material) error
	DeleteMaterial(ctx context.Context, id int) (bool, error)
	ListMaterials(ctx context.Context, categoryID int, keyword, locale string, page, size int, sortBy, sortOrder string) ([]model.Material, int, error)
	GetMaterialDetail(ctx context.Context, id int, locale string) (*model.Material, error)

	// 工艺
	CreateScheme(ctx context.Context, s *model.MaterialScheme) error
	UpdateScheme(ctx context.Context, s *model.MaterialScheme) error
	DeleteScheme(ctx context.Context, id int) (bool, error)
	SetDefaultScheme(ctx context.Context, id int) error

	// * 引用预检
	GetSchemeOwner(ctx context.Context, schemeID int) (*model.ReferenceSample, bool, error)
	CountMaterialSchemes(ctx context.Context, materialID int) (int64, error)

	// * 导入导出
	// GetMaterialI18nByIDs 批量取材料的多语言内容（导出用）
	GetMaterialI18nByIDs(ctx context.Context, ids []int) (map[int]map[string]model.MaterialI18n, error)
	// CreateMaterialsImport 事务内批量导入材料（含多语言与特性关联）
	CreateMaterialsImport(ctx context.Context, rows []model.MaterialImportRow) error
}

var _ MaterialStore = (*MySQLStore)(nil)

// materialSortableColumns 材料列表可排序字段白名单（前端字段名 -> SQL 排序表达式）
var materialSortableColumns = map[string]string{
	"name":        "LOWER(CONVERT(m.name USING gbk))",
	"brand":       "m.brand",
	"thicknessMm": "m.thickness_mm",
	"createdAt":   "m.created_at",
	"updatedAt":   "m.updated_at",
}

// ! ----- 材料 -----

// * 创建材料
func (s *MySQLStore) CreateMaterial(ctx context.Context, m *model.Material) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 生成uuid
	if m.StableMaterialID == nil {
		id := uuid.NewString()
		m.StableMaterialID = &id
	}
	if m.Source == "" {
		m.Source = "user"
	}

	// 插入主表
	res, err := tx.ExecContext(
		ctx,
		`INSERT INTO materials (stable_material_id, category_id, source, name, brand, thickness_mm, characteristics)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		m.StableMaterialID,
		m.CategoryID,
		m.Source,
		m.Name,
		m.Brand,
		m.ThicknessMm,
		m.Characteristics,
	)
	if err != nil {
		return err
	}
	materialID, _ := res.LastInsertId()
	m.ID = int(materialID)

	// 插入多语言表 material_i18n
	if len(m.I18n) > 0 {
		for loc, i18n := range m.I18n {
			_, err := tx.Exec("INSERT INTO material_i18n (material_id, locale, name) VALUES (?, ?, ?)", m.ID, loc, i18n.Name)
			if err != nil {
				return err
			}
		}
	}

	// 插入多对多特性关联 material_material_features
	if len(m.FeatureIDs) > 0 {
		valueStrings := make([]string, 0, len(m.FeatureIDs))
		valueArgs := make([]interface{}, 0, len(m.FeatureIDs)*2)
		for _, fID := range m.FeatureIDs {
			valueStrings = append(valueStrings, "(?, ?)")
			valueArgs = append(valueArgs, m.ID, fID)
		}
		query := fmt.Sprintf("INSERT INTO material_material_features (material_id, feature_id) VALUES %s", strings.Join(valueStrings, ","))
		if _, err := tx.ExecContext(ctx, query, valueArgs...); err != nil {
			return err
		}
	}

	// 插入嵌套的工艺方案 material_schemes
	for i := range m.Schemes {
		scheme := &m.Schemes[i]
		if scheme.StableSchemeID == nil {
			sid := uuid.NewString()
			scheme.StableSchemeID = &sid
		}
		if len(scheme.ParamsList) == 0 {
			scheme.ParamsList = []json.RawMessage{}
		}

		paramsJSON, _ := json.Marshal(scheme.ParamsList)

		res, err := tx.ExecContext(
			ctx,
			`INSERT INTO material_schemes (material_id, stable_scheme_id, scheme_name, machine_id, mode_id, process_type, laser_type, is_default, params_json)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			m.ID,
			scheme.StableSchemeID,
			scheme.SchemeName,
			scheme.MachineID,
			scheme.ModeID,
			scheme.ProcessType,
			scheme.LaserType,
			scheme.IsDefault,
			string(paramsJSON),
		)
		if err != nil {
			return err
		}
		schemeID, _ := res.LastInsertId()
		scheme.ID = int(schemeID)
		scheme.MaterialID = m.ID
	}

	return tx.Commit()
}

// * 更新材料
func (s *MySQLStore) UpdateMaterial(ctx context.Context, m *model.Material) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 先取旧 name（顺便确认记录存在），判断 name 是否变化
	var oldName string
	err = tx.QueryRowContext(ctx, "SELECT name FROM materials WHERE id = ?", m.ID).Scan(&oldName)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	nameChanged := oldName != m.Name

	// 更新主表
	res, err := tx.ExecContext(
		ctx,
		"UPDATE materials SET category_id = ?, name = ?, brand = ?, thickness_mm = ?, characteristics = ? WHERE id = ?",
		m.CategoryID, m.Name, m.Brand, m.ThicknessMm, m.Characteristics, m.ID,
	)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		var exists int
		if err := tx.QueryRowContext(ctx, "SELECT 1 FROM materials WHERE id = ?", m.ID).Scan(&exists); err != nil {
			return ErrNotFound
		}
	}

	// 需要清空翻译的情形：name 变化，或调用方显式传了新的 I18n
	if nameChanged || m.I18n != nil {
		if _, err := tx.ExecContext(ctx, "DELETE FROM material_i18n WHERE material_id = ?", m.ID); err != nil {
			return err
		}
	}

	// 更新多语言表
	if m.I18n != nil {
		for loc, i18n := range m.I18n {
			_, err := tx.Exec("INSERT INTO material_i18n (material_id, locale, name) VALUES (?, ?, ?)", m.ID, loc, i18n.Name)
			if err != nil {
				return err
			}
		}
	}

	// 更新特性关联表
	if m.FeatureIDs != nil {
		_, err = tx.ExecContext(ctx, "DELETE FROM material_material_features WHERE material_id = ?", m.ID)
		if err != nil {
			return err
		}
		if len(m.FeatureIDs) > 0 {
			valueStrings := make([]string, 0, len(m.FeatureIDs))
			valueArgs := make([]interface{}, 0, len(m.FeatureIDs)*2)

			for _, fID := range m.FeatureIDs {
				valueStrings = append(valueStrings, "(?, ?)")
				valueArgs = append(valueArgs, m.ID, fID)
			}

			query := fmt.Sprintf("INSERT INTO material_material_features (material_id, feature_id) VALUES %s", strings.Join(valueStrings, ","))
			if _, err := tx.ExecContext(ctx, query, valueArgs...); err != nil {
				return err
			}
		}
	}

	return tx.Commit()
}

// * 删除材料
func (s *MySQLStore) DeleteMaterial(ctx context.Context, id int) (bool, error) {
	res, err := s.db.ExecContext(ctx, "DELETE FROM materials WHERE id = ?", id)
	if err != nil {
		return false, err
	}
	affected, _ := res.RowsAffected()
	return affected > 0, nil

}

// * 获取材料列表
func (s *MySQLStore) ListMaterials(ctx context.Context, categoryID int, keyword, locale string, page, size int, sortBy, sortOrder string) ([]model.Material, int, error) {
	var whereClauses []string
	var args []interface{}

	if categoryID > 0 {
		whereClauses = append(whereClauses, "m.category_id = ?")
		args = append(args, categoryID)
	}
	if keyword != "" {
		whereClauses = append(whereClauses, "(m.name LIKE ? OR m.search_text LIKE ?)")
		args = append(args, "%"+keyword+"%", "%"+keyword+"%")
	}

	whereSQL := ""
	if len(whereClauses) > 0 {
		whereSQL = " WHERE " + strings.Join(whereClauses, " AND ")
	}

	// 查询总数
	var total int
	countQuery := "SELECT COUNT(*) FROM materials m" + whereSQL
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// 查询列表
	offset := (page - 1) * size
	orderBy := resolveOrderBy(sortBy, sortOrder, materialSortableColumns, "m.id", "m.id DESC")
	listQuery := `
		SELECT 
			m.id, m.stable_material_id, m.category_id, m.source, m.brand, m.thickness_mm,
			m.name,
			GROUP_CONCAT(mf.feature_id) AS feature_ids,
			m.created_at, m.updated_at
		FROM materials m
		LEFT JOIN material_material_features mf ON m.id = mf.material_id` + whereSQL + `
		GROUP BY m.id
		ORDER BY ` + orderBy + `
		LIMIT ? OFFSET ?
	`

	listArgs := append([]interface{}{}, args...)
	listArgs = append(listArgs, size, offset)

	rows, err := s.db.QueryContext(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	materials := make([]model.Material, 0)
	var materialIDs []int // 收集当前页的 material_id 用于批量查询 I18n

	for rows.Next() {
		var m model.Material
		var featIDsStr *string
		err := rows.Scan(
			&m.ID, &m.StableMaterialID, &m.CategoryID, &m.Source, &m.Brand, &m.ThicknessMm, &m.Name, &featIDsStr, &m.CreatedAt, &m.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		// 解析逗号分隔的 feature_ids
		if featIDsStr != nil && *featIDsStr != "" {
			parts := strings.Split(*featIDsStr, ",")
			for _, p := range parts {
				id, _ := strconv.Atoi(p)
				m.FeatureIDs = append(m.FeatureIDs, id)
			}
		} else {
			m.FeatureIDs = []int{}
		}

		materials = append(materials, m)
		materialIDs = append(materialIDs, m.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	if len(materials) == 0 {
		return materials, total, nil
	}

	// 批量查询所有 I18n 翻译数据 (使用 GORM)
	type I18nRecord struct {
		MaterialID int    `gorm:"column:material_id"`
		Locale     string `gorm:"column:locale"`
		Name       string `gorm:"column:name"`
	}
	var i18nRecords []I18nRecord

	// 批量查询所有 I18n
	err = s.gormDB.WithContext(ctx).Table("material_i18n").
		Where("material_id IN ?", materialIDs).
		Scan(&i18nRecords).Error
	if err != nil {
		return nil, 0, err
	}

	// 按 MaterialID 分组
	i18nMap := make(map[int][]I18nRecord)
	for _, rec := range i18nRecords {
		i18nMap[rec.MaterialID] = append(i18nMap[rec.MaterialID], rec)
	}

	// 批量查询所有 Scheme 个数 (使用 GORM)
	type SchemeCountRecord struct {
		MaterialID int `gorm:"column:material_id"`
		Count      int `gorm:"column:count"`
	}
	var schemeCounts []SchemeCountRecord

	err = s.gormDB.WithContext(ctx).
		Table("material_schemes").
		Select("material_id, COUNT(*) as count").
		Where("material_id IN ?", materialIDs).
		Group("material_id").
		Scan(&schemeCounts).Error
	if err != nil {
		return nil, 0, err
	}

	countMap := make(map[int]int)
	for _, rec := range schemeCounts {
		countMap[rec.MaterialID] = rec.Count
	}

	// 填充到材料结构体中
	for i := range materials {
		// 初始化，防止 nil
		materials[i].I18n = make(map[string]model.MaterialI18n)
		materials[i].Locale = make([]string, 0) // 初始化为空数组
		finalName := materials[i].Name          // 默认兜底主表的名字

		// 组装 I18n 数据
		for _, rec := range i18nMap[materials[i].ID] {
			materials[i].I18n[rec.Locale] = model.MaterialI18n{Name: rec.Name}
			materials[i].Locale = append(materials[i].Locale, rec.Locale)

			// 如果匹配到当前请求的语言，替换名字
			if rec.Locale == locale {
				finalName = rec.Name
			}
		}

		// 赋值最终名字
		materials[i].Name = finalName

		// 填充 Scheme 数量
		if c, ok := countMap[materials[i].ID]; ok {
			materials[i].SchemeCount = c
		} else {
			materials[i].SchemeCount = 0
		}
	}

	return materials, total, nil
}

// * 获取材料详情
func (s *MySQLStore) GetMaterialDetail(ctx context.Context, id int, locale string) (*model.Material, error) {
	var m model.Material

	// 查主表
	err := s.gormDB.WithContext(ctx).First(&m, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	// 查 I18n 并实现多语言回退
	type Record struct {
		Locale string `gorm:"column:locale"`
		Name   string `gorm:"column:name"`
	}
	var records []Record
	s.gormDB.WithContext(ctx).Table("material_i18n").
		Where("material_id = ?", id).
		Scan(&records)

	m.I18n = make(map[string]model.MaterialI18n)
	finalName := m.Name
	for _, r := range records {
		m.I18n[r.Locale] = model.MaterialI18n{Name: r.Name}
		m.Locale = append(m.Locale, r.Locale)
		if r.Locale == locale {
			finalName = r.Name
		}
	}
	m.Name = finalName

	// 插特性
	var featureIDs []int
	_ = s.gormDB.WithContext(ctx).Table("material_material_features").
		Where("material_id=?", id).
		Pluck("feature_id", &featureIDs).Error

	if featureIDs == nil {
		m.FeatureIDs = []int{}
	} else {
		m.FeatureIDs = featureIDs
	}

	// 查工艺
	sQuery := `
		SELECT id, stable_scheme_id, scheme_name, machine_id, mode_id, process_type, laser_type, is_default,
		params_json, effect_image_ref, material_test_matrix_json, created_at, updated_at 
		FROM material_schemes WHERE material_id = ?
	`
	sRows, err := s.db.QueryContext(ctx, sQuery, id)
	if err != nil {
		return nil, err
	}
	defer sRows.Close()

	m.Schemes = make([]model.MaterialScheme, 0)
	for sRows.Next() {
		var sc model.MaterialScheme
		var paramsStr string
		sc.MaterialID = id

		err := sRows.Scan(&sc.ID, &sc.StableSchemeID, &sc.SchemeName, &sc.MachineID, &sc.ModeID, &sc.ProcessType, &sc.LaserType,
			&sc.IsDefault, &paramsStr, &sc.EffectImageRef, &sc.MaterialTestMatrixJSON, &sc.CreatedAt, &sc.UpdatedAt)
		if err != nil {
			return nil, err
		}

		if paramsStr != "" {
			if err := json.Unmarshal([]byte(paramsStr), &sc.ParamsList); err != nil {
				slog.Warn("invalid params_json", "schemeId", sc.ID, "error", err)
				sc.ParamsList = []json.RawMessage{}
			}
		} else {
			sc.ParamsList = []json.RawMessage{}
		}
		m.Schemes = append(m.Schemes, sc)
	}

	if err := sRows.Err(); err != nil {
		return nil, err
	}

	m.SchemeCount = len(m.Schemes)

	return &m, nil
}

// ! ----- 工艺 -----

// * 创建工艺
func (s *MySQLStore) CreateScheme(ctx context.Context, scheme *model.MaterialScheme) error {
	if scheme.StableSchemeID == nil {
		sid := uuid.NewString()
		scheme.StableSchemeID = &sid
	}
	if len(scheme.ParamsList) == 0 {
		scheme.ParamsList = []json.RawMessage{}
	}
	paramsJSON, _ := json.Marshal(scheme.ParamsList)

	res, err := s.db.ExecContext(
		ctx,
		`
		INSERT INTO 
			material_schemes (material_id, stable_scheme_id, scheme_name, machine_id,
			mode_id, process_type, laser_type, is_default, params_json)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		`,
		scheme.MaterialID, scheme.StableSchemeID, scheme.SchemeName, scheme.MachineID,
		scheme.ModeID, scheme.ProcessType, scheme.LaserType, scheme.IsDefault, string(paramsJSON),
	)
	if err != nil {
		return err
	}

	id, _ := res.LastInsertId()
	scheme.ID = int(id)

	if scheme.IsDefault {
		return s.SetDefaultScheme(ctx, scheme.ID)
	}
	return nil
}

// * 更新工艺
func (s *MySQLStore) UpdateScheme(ctx context.Context, scheme *model.MaterialScheme) error {
	paramsJSON, _ := json.Marshal(scheme.ParamsList)
	_, err := s.db.ExecContext(
		ctx,
		`UPDATE material_schemes SET 
			scheme_name = ?, machine_id = ?, mode_id = ?, process_type = ?, 
			laser_type = ?, params_json = ? WHERE id = ?
		`,
		scheme.SchemeName, scheme.MachineID, scheme.ModeID, scheme.ProcessType,
		scheme.LaserType, string(paramsJSON), scheme.ID,
	)
	return err
}

// * 删除工艺
func (s *MySQLStore) DeleteScheme(ctx context.Context, id int) (bool, error) {
	res, err := s.db.ExecContext(
		ctx,
		`Delete FROM material_schemes WHERE id = ?`,
		id,
	)
	if err != nil {
		return false, err
	}
	affected, _ := res.RowsAffected()
	return affected > 0, nil
}

// * 查询方案归属的材料与是否为默认方案
func (s *MySQLStore) GetSchemeOwner(ctx context.Context, schemeID int) (*model.ReferenceSample, bool, error) {
	var owner model.ReferenceSample
	var isDefault bool
	err := s.db.QueryRowContext(
		ctx,
		`SELECT m.id, m.name, COALESCE(s.is_default, 0)
		FROM material_schemes s
		JOIN materials m ON m.id = s.material_id
		WHERE s.id = ?`,
		schemeID,
	).Scan(&owner.ID, &owner.Name, &isDefault)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, false, ErrNotFound
		}
		return nil, false, err
	}
	return &owner, isDefault, nil
}

// * 统计材料下的方案数量
func (s *MySQLStore) CountMaterialSchemes(ctx context.Context, materialID int) (int64, error) {
	var count int64
	err := s.db.QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM material_schemes WHERE material_id = ?",
		materialID,
	).Scan(&count)
	return count, err
}

// * 设置默认方案
func (s *MySQLStore) SetDefaultScheme(ctx context.Context, id int) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 查询这套方案的具体组合
	var materialID int
	var machine, mode string
	var processType, laserType sql.NullString
	err = tx.QueryRowContext(
		ctx,
		`SELECT material_id, machine_id, mode_id, process_type, laser_type FROM material_schemes WHERE id = ?`,
		id,
	).Scan(&materialID, &machine, &mode, &processType, &laserType)

	if err != nil {
		return err
	}

	// 把同组的所有方案置为非默认
	_, err = tx.ExecContext(
		ctx,
		`UPDATE material_schemes SET is_default = 0
		WHERE material_id = ? AND machine_id = ? AND mode_id = ?
		AND (process_type = ? OR (process_type IS NULL AND ? IS NULL))
		AND (laser_type = ? OR (laser_type IS NULL AND ? IS NULL))
		`,
		materialID, machine, mode, processType, processType, laserType, laserType,
	)
	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, "UPDATE material_schemes SET is_default = 1 WHERE id = ?", id)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// ! ----- 导入导出相关 -----
//#region

// * 批量取材料的多语言内容
func (s *MySQLStore) GetMaterialI18nByIDs(ctx context.Context, ids []int) (map[int]map[string]model.MaterialI18n, error) {
	result := make(map[int]map[string]model.MaterialI18n, len(ids))
	if len(ids) == 0 {
		return result, nil
	}

	type Record struct {
		MaterialID int    `gorm:"column:material_id"`
		Locale     string `gorm:"column:locale"`
		Name       string `gorm:"column:name"`
	}
	var records []Record
	err := s.gormDB.WithContext(ctx).Table("material_i18n").
		Where("material_id IN ?", ids).Scan(&records).Error
	if err != nil {
		return nil, err
	}

	for _, r := range records {
		if result[r.MaterialID] == nil {
			result[r.MaterialID] = make(map[string]model.MaterialI18n)
		}
		result[r.MaterialID][r.Locale] = model.MaterialI18n{Name: r.Name}
	}
	return result, nil
}

// * 事务内批量导入材料（材料主表 + 多语言 + 特性关联）
func (s *MySQLStore) CreateMaterialsImport(ctx context.Context, rows []model.MaterialImportRow) error {
	if len(rows) == 0 {
		return nil
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, row := range rows {
		m := row.Material
		if m == nil {
			continue
		}
		if m.StableMaterialID == nil {
			id := uuid.NewString()
			m.StableMaterialID = &id
		}
		if m.Source == "" {
			m.Source = "user"
		}

		res, err := tx.ExecContext(
			ctx,
			`INSERT INTO materials (stable_material_id, category_id, source, name, brand, thickness_mm, characteristics)
			VALUES (?, ?, ?, ?, ?, ?, ?)`,
			m.StableMaterialID,
			m.CategoryID,
			m.Source,
			m.Name,
			m.Brand,
			m.ThicknessMm,
			m.Characteristics,
		)
		if err != nil {
			return err
		}
		materialID, _ := res.LastInsertId()
		m.ID = int(materialID)

		for loc, i18n := range m.I18n {
			if _, err := tx.ExecContext(ctx,
				"INSERT INTO material_i18n (material_id, locale, name) VALUES (?, ?, ?)",
				m.ID, loc, i18n.Name); err != nil {
				return err
			}
		}

		if len(row.FeatureIDs) > 0 {
			valueStrings := make([]string, 0, len(row.FeatureIDs))
			valueArgs := make([]interface{}, 0, len(row.FeatureIDs)*2)
			for _, fID := range row.FeatureIDs {
				valueStrings = append(valueStrings, "(?, ?)")
				valueArgs = append(valueArgs, m.ID, fID)
			}
			query := fmt.Sprintf("INSERT INTO material_material_features (material_id, feature_id) VALUES %s", strings.Join(valueStrings, ","))
			if _, err := tx.ExecContext(ctx, query, valueArgs...); err != nil {
				return err
			}
		}
	}

	return tx.Commit()
}

//#endregion
