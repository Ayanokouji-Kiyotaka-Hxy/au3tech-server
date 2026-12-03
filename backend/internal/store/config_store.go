package store

import (
	"context"
	"errors"
	"goserver/internal/model"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

type ConfigStore interface {
	GetConfig(ctx context.Context, machineID string) (*model.MachineConfig, error)
	CreateConfig(ctx context.Context, cfg *model.MachineConfig) error
	UpdateConfig(ctx context.Context, cfg *model.MachineConfig) error
	DeleteConfig(ctx context.Context, machineID string) (bool, error)
	ListConfigs(ctx context.Context) ([]model.MachineConfig, error)
	ListMachineBasics(ctx context.Context) ([]model.MachineBasic, error)
	// CreateConfigsBatch 事务内批量创建机型配置（导入用）
	CreateConfigsBatch(ctx context.Context, configs []*model.MachineConfig) error
}

var _ ConfigStore = (*MySQLStore)(nil)

// * 获取配置
func (s *MySQLStore) GetConfig(ctx context.Context, machineID string) (*model.MachineConfig, error) {
	var cfg model.MachineConfig
	err := s.gormDB.WithContext(ctx).First(&cfg, "machine_id = ?", machineID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}

// * 创建配置
func (s *MySQLStore) CreateConfig(ctx context.Context, cfg *model.MachineConfig) error {
	err := s.gormDB.WithContext(ctx).Create(cfg).Error
	if err != nil {
		var mysqlErr *mysql.MySQLError
		// 1062 为主键或唯一键冲突
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return ErrDuplicate
		}
		return err
	}
	return nil
}

// * 更新配置
func (s *MySQLStore) UpdateConfig(ctx context.Context, cfg *model.MachineConfig) error {
	updates := map[string]interface{}{
		"machine_name": cfg.MachineName,
		"config_data":  cfg.ConfigData,
	}

	res := s.gormDB.WithContext(ctx).Model(&model.MachineConfig{}).Where("machine_id = ?", cfg.MachineID).Updates(updates)
	if res.Error != nil {
		return res.Error
	}

	// 如果影响行数为 0，可能是因为 ID 不存在，也可能是因为数据没变
	if res.RowsAffected == 0 {
		var count int64
		s.gormDB.WithContext(ctx).Model(&model.MachineConfig{}).Where("machine_id = ?", cfg.MachineID).Count(&count)
		if count == 0 {
			return ErrNotFound
		}
	}
	return nil
}

// * 删除配置
func (s *MySQLStore) DeleteConfig(ctx context.Context, machineID string) (bool, error) {
	res := s.gormDB.WithContext(ctx).Where("machine_id = ?", machineID).Delete(&model.MachineConfig{})

	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

// * 获取配置列表
func (s *MySQLStore) ListConfigs(ctx context.Context) ([]model.MachineConfig, error) {
	var cfgs []model.MachineConfig
	err := s.gormDB.WithContext(ctx).Order("machine_id ASC").Find(&cfgs).Error
	if err != nil {
		return nil, err
	}
	return cfgs, nil
}

// * 获取基础信息列表
func (s *MySQLStore) ListMachineBasics(ctx context.Context) ([]model.MachineBasic, error) {
	var basics []model.MachineBasic
	err := s.gormDB.WithContext(ctx).
		Model(&model.MachineConfig{}).
		Select("machine_id", "machine_name").
		Order("machine_id ASC").
		Scan(&basics).Error
	if err != nil {
		return nil, err
	}

	return basics, nil
}

// * 事务内批量创建机型配置（导入用）
func (s *MySQLStore) CreateConfigsBatch(ctx context.Context, configs []*model.MachineConfig) error {
	if len(configs) == 0 {
		return nil
	}
	return s.gormDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, cfg := range configs {
			if err := tx.Create(cfg).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
