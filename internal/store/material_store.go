package store

import (
	"context"
	"database/sql"
	"fmt"
	"goserver/internal/model"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

type MaterialStore interface {
	CreateMaterial(ctx context.Context, m *model.Material) error
	UpdateMaterial(ctx context.Context, m *model.Material) error
	DeleteMaterial(ctx context.Context, id int) (bool, error)
	ListMaterials(ctx context.Context, categoryID int, keyword, locale string, page, size int) ([]model.Material, int, error)
	GetMaterialDetail(ctx context.Context, id int, locale string) (*model.Material, error)
}

var _ MaterialStore = (*MySQLStore)(nil)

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
		if scheme.ParamsJSON == "" {
			scheme.ParamsJSON = "{}"
		}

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
			scheme.ParamsJSON,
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
	}

	return materials, total, rows.Err()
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
			&sc.ParamsJSON,
			&sc.EffectImageRef,
			&sc.MaterialTestMatrixJSON,
			&sc.CreatedAt,
			&sc.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		m.Schemes = append(m.Schemes, sc)
	}

	if err := sRows.Err(); err != nil {
		return nil, err
	}

	return &m, nil
}
