package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"goserver/internal/model"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

type MaterialStore interface {
	// 材料
	CreateMaterial(ctx context.Context, m *model.Material) error
	UpdateMaterial(ctx context.Context, m *model.Material) error
	DeleteMaterial(ctx context.Context, id int) (bool, error)
	ListMaterials(ctx context.Context, categoryID int, keyword, locale string, page, size int) ([]model.Material, int, error)
	GetMaterialDetail(ctx context.Context, id int, locale string) (*model.Material, error)

	// 工艺
	CreateScheme(ctx context.Context, s *model.MaterialScheme) error
	UpdateScheme(ctx context.Context, s *model.MaterialScheme) error
	DeleteScheme(ctx context.Context, id int) (bool, error)
	SetDefaultScheme(ctx context.Context, id int) error
}

var _ MaterialStore = (*MySQLStore)(nil)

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
		valueStrings := make([]string, 0, len(m.I18n))
		valueArgs := make([]interface{}, 0, len(m.I18n)*3)
		for locale, name := range m.I18n {
			valueStrings = append(valueStrings, "(?, ?, ?)")
			valueArgs = append(valueArgs, m.ID, locale, name)
		}
		query := fmt.Sprintf("INSERT INTO material_i18n (material_id, locale, name) VALUES %s", strings.Join(valueStrings, ","))
		if _, err = tx.ExecContext(ctx, query, valueArgs...); err != nil {
			return err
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
		if scheme.ParamsList == nil {
			scheme.ParamsList = []string{}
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

	// 更新多语言表
	if m.I18n != nil {
		_, err = tx.ExecContext(ctx, "DELETE FROM material_i18n WHERE material_id = ?", m.ID)
		if err != nil {
			return err
		}
		for locale, name := range m.I18n {
			_, err := tx.ExecContext(ctx, "INSERT INTO material_i18n (material_id, locale, name) VALUES (?, ?, ?)", m.ID, locale, name)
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
func (s *MySQLStore) ListMaterials(ctx context.Context, categoryID int, keyword, locale string, page, size int) ([]model.Material, int, error) {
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
	listQuery := `
		SELECT 
			m.id, m.stable_material_id, m.category_id, m.source, m.brand, m.thickness_mm,
			COALESCE(MAX(i.name), m.name) AS display_name,
			GROUP_CONCAT(mf.feature_id) AS feature_ids,
			m.created_at, m.updated_at
		FROM materials m
		LEFT JOIN material_i18n i ON m.id = i.material_id AND i.locale = ?
		LEFT JOIN material_material_features mf ON m.id = mf.material_id` + whereSQL + `
		GROUP BY m.id
		ORDER BY m.id DESC
		LIMIT ? OFFSET ?
	`

	// 参数顺序：先 locale，再 where 条件里的参数，最后 limit 和 offset
	listArgs := append([]interface{}{locale}, args...)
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

	// 批量查询所有 Scheme 个数 (使用 GORM)
	type SchemeCountRecord struct {
		MaterialID int `gorm:"column:material_id"`
		Count      int `gorm:"column:count"`
	}
	var schemeCounts []SchemeCountRecord

	err = s.gormDB.WithContext(ctx).
		Table("material_i18n").
		Select("material_id", "locale", "name").
		Where("material_id IN ?", materialIDs).
		Scan(&i18nRecords).Error
	if err != nil {
		return nil, 0, err
	}

	err = s.gormDB.WithContext(ctx).
		Table("material_schemes").
		Select("material_id, COUNT(*) as count").
		Where("material_id IN ?", materialIDs).
		Group("material_id").
		Scan(&schemeCounts).Error
	if err != nil {
		return nil, 0, err
	}

	// 在内存中组装 I18n Map
	i18nMap := make(map[int]map[string]string)
	for _, rec := range i18nRecords {
		if i18nMap[rec.MaterialID] == nil {
			i18nMap[rec.MaterialID] = make(map[string]string)
		}
		i18nMap[rec.MaterialID][rec.Locale] = rec.Name
	}
	// 组装 Scheme 数量映射
	countMap := make(map[int]int)
	for _, rec := range schemeCounts {
		countMap[rec.MaterialID] = rec.Count
	}

	// 填充到材料结构体中
	for i := range materials {
		// I18n 填充
		if m, ok := i18nMap[materials[i].ID]; ok {
			materials[i].I18n = m
		} else {
			materials[i].I18n = map[string]string{} // 防空
		}

		// SchemeCount 填充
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
	query := `
		SELECT
			m.id, m.stable_material_id, m.category_id, m.source, m.brand, m.thickness_mm, m.characteristics, 
			COALESCE(i.name, m.name) AS display_name, m.created_at, m.updated_at
		FROM materials m
		LEFT JOIN material_i18n i ON m.id = i.material_id AND i.locale = ?
		WHERE m.id = ?
	`
	var m model.Material
	err := s.db.QueryRowContext(ctx, query, locale, id).Scan(
		&m.ID,
		&m.StableMaterialID,
		&m.CategoryID,
		&m.Source,
		&m.Brand,
		&m.ThicknessMm,
		&m.Characteristics,
		&m.Name,
		&m.CreatedAt,
		&m.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	// 查询该材料的特性 ID
	fRows, err := s.db.QueryContext(
		ctx,
		"SELECT feature_id FROM material_material_features WHERE material_id = ?",
		id,
	)
	if err == nil {
		defer fRows.Close()
		m.FeatureIDs = []int{}
		for fRows.Next() {
			var fid int
			fRows.Scan(&fid)
			m.FeatureIDs = append(m.FeatureIDs, fid)
		}
	}

	if err := fRows.Err(); err != nil {
		return nil, err
	}

	// 查询该材料的工艺方案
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
		var paramsStr string // 先接字符串
		sc.MaterialID = id
		err := sRows.Scan(
			&sc.ID,
			&sc.StableSchemeID,
			&sc.SchemeName,
			&sc.MachineID,
			&sc.ModeID,
			&sc.ProcessType,
			&sc.LaserType,
			&sc.IsDefault,
			&paramsStr,
			&sc.EffectImageRef,
			&sc.MaterialTestMatrixJSON,
			&sc.CreatedAt,
			&sc.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		// 反序列化回 []string
		if paramsStr != "" {
			if err := json.Unmarshal([]byte(paramsStr), &sc.ParamsList); err != nil {
				return nil, fmt.Errorf("unmarshal params_json failed: %w", err)
			}
		} else {
			sc.ParamsList = []string{}
		}
		m.Schemes = append(m.Schemes, sc)
	}

	if err := sRows.Err(); err != nil {
		return nil, err
	}

	return &m, nil
}

// ! ----- 工艺 -----

// * 创建工艺
func (s *MySQLStore) CreateScheme(ctx context.Context, scheme *model.MaterialScheme) error {
	if scheme.StableSchemeID == nil {
		sid := uuid.NewString()
		scheme.StableSchemeID = &sid
	}
	if scheme.ParamsList == nil {
		scheme.ParamsList = []string{}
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
