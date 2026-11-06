package store

import (
	"context"
	"goserver/internal/model"
)

type CategoryStore interface {
	ListAllCategories(ctx context.Context, locale string) ([]model.MaterialCategory, error)
}

var _ CategoryStore = (*MySQLStore)(nil)

// * 获取树形分类
func (s *MySQLStore) ListAllCategories(ctx context.Context, locale string) ([]model.MaterialCategory, error) {
	query := `
		SELECT 
			c.id, c.parent_id, c.slug, c.source, c.sort_order, c.vendor_category_key,
			COALESCE(i.name, c.name) AS display_name,
			c.created_at, c.updated_at
		FROM material_categories c
		LEFT JOIN category_i18n i on c.id = i.category_id AND i.locale = ?
		ORDER BY c.sort_order ASC, c.id ASC
	`
	rows, err := s.db.QueryContext(ctx, query, locale)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := make([]model.MaterialCategory, 0)
	for rows.Next() {
		var c model.MaterialCategory
		err := rows.Scan(
			&c.ID, &c.ParentID, &c.Slug, &c.Source, &c.SortOrder, &c.VendorKey, &c.Name, &c.CreatedAt, &c.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, rows.Err()
}
