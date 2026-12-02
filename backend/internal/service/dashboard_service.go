package service

import (
	"context"
	"goserver/internal/model"
	"goserver/internal/store"
)

type DashboardService struct {
	store store.DashboardStore
}

func NewDashboardService(s store.DashboardStore) *DashboardService {
	return &DashboardService{store: s}
}

func (s *DashboardService) GetStats(ctx context.Context) (*model.DashboardStats, error) {
	return s.store.GetStats(ctx)
}
