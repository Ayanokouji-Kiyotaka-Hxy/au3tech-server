package store

import (
	"context"
	"goserver/internal/model"
)

type DashboardStore interface {
	GetStats(ctx context.Context) (*model.DashboardStats, error)
}

var _ DashboardStore = (*MySQLStore)(nil)

func (s *MySQLStore) GetStats(ctx context.Context) (*model.DashboardStats, error) {
	stats := &model.DashboardStats{}

	err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM design_assets").Scan(&stats.AssetCount)
	if err != nil {
		return nil, err
	}

	err = s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM asset_tags").Scan(&stats.TagCount)
	if err != nil {
		return nil, err
	}

	err = s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM materials").Scan(&stats.MaterialCount)
	if err != nil {
		return nil, err
	}

	err = s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM material_categories").Scan(&stats.CategoryCount)
	if err != nil {
		return nil, err
	}

	return stats, nil
}
