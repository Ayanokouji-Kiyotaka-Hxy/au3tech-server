package store

import (
	"context"
	"goserver/internal/model"
)

type FeatureStore interface {
	ListFeatures(ctx context.Context, locale string) ([]model.MaterialFeature, error)
}

var _ FeatureStore = (*MySQLStore)(nil)

// * 获取特性列表
func (s *MySQLStore) ListFeatures(ctx context.Context, locale string) ([]model.MaterialFeature, error) {
	query :=
		`
		SELECT f.id, f.slug, f.icon_ref, f.detail_url, f.sort_order, i.name, i.description
		FROM material_features f
		LEFT JOIN material_feature_i18n i ON f.id = i.feature_id AND i.locale = ?
		ORDER BY f.sort_order ASC
		`
	rows, err := s.db.QueryContext(ctx, query, locale)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	features := make([]model.MaterialFeature, 0)
	for rows.Next() {
		var f model.MaterialFeature
		var name, desc *string
		if err := rows.Scan(&f.ID, &f.Slug, &f.IconRef, &f.DetailURL, &f.SortOrder, &name, &desc); err != nil {
			return nil, err
		}

		// TODO 回退逻辑：如果当前语言没有翻译，后续可以在 Service 层补，这里先赋初始值
		if name != nil {
			f.Name = *name
		}
		if desc != nil {
			f.Description = *desc
		}
		features = append(features, f)
	}

	return features, rows.Err()
}
