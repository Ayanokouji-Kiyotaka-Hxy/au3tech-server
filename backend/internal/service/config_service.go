package service

import (
	"context"
	"encoding/json"
	"errors"
	"goserver/internal/model"
	"goserver/internal/store"
)

type ConfigService struct {
	store store.ConfigStore
}

func NewConfigService(s store.ConfigStore) *ConfigService {
	return &ConfigService{store: s}
}

// * 获取配置
func (s *ConfigService) GetConfig(ctx context.Context, machineID string) (*model.MachineConfig, error) {
	cfg, err := s.store.GetConfig(ctx, machineID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return &model.MachineConfig{MachineID: machineID}, nil
		}
		return nil, err
	}
	return cfg, nil
}

// * 创建配置
func (s *ConfigService) CreateConfig(ctx context.Context, cfg *model.MachineConfig) error {
	if cfg.MachineID == "" {
		return errors.New("machineId is required")
	}
	if cfg.MachineName == "" {
		return errors.New("machineName is required")
	}
	if err := s.validateJSON(cfg.ConfigData); err != nil {
		return err
	}
	return s.store.CreateConfig(ctx, cfg)
}

// * 更新配置
func (s *ConfigService) UpdateConfig(ctx context.Context, cfg *model.MachineConfig) error {
	if cfg.MachineName == "" {
		return errors.New("machineName is required")
	}
	if err := s.validateJSON(cfg.ConfigData); err != nil {
		return err
	}
	return s.store.UpdateConfig(ctx, cfg)
}

// * 删除配置
func (s *ConfigService) DeleteConfig(ctx context.Context, machineID string) error {
	ok, err := s.store.DeleteConfig(ctx, machineID)
	if err != nil {
		return err
	}
	if !ok {
		return store.ErrNotFound
	}
	return nil
}

// * 获取配置列表
func (s *ConfigService) ListConfigs(ctx context.Context) ([]model.MachineConfig, error) {
	return s.store.ListConfigs(ctx)
}

// * 获取基础信息列表
func (s *ConfigService) ListMachineBasics(ctx context.Context) ([]model.MachineBasic, error) {
	return s.store.ListMachineBasics(ctx)
}

// 提取公共的 JSON 校验逻辑
func (s *ConfigService) validateJSON(data json.RawMessage) error {
	if len(data) > 0 {
		var js interface{}
		if err := json.Unmarshal(data, &js); err != nil {
			return errors.New("configData must be a valid JSON object")
		}
	}
	return nil
}
