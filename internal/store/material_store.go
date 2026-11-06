package store

import (
	"context"
	"fmt"
	"goserver/internal/model"
	"strings"

	"github.com/google/uuid"
)

type MaterialStore interface {
	CreateMaterial(ctx context.Context, m *model.Material) error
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
