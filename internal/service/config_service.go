package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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

// * 更新或插入配置
func (s *ConfigService) UpsertConfig(ctx context.Context, cfg *model.MachineConfig) error {
	if cfg.MachineID == "" {
		return errors.New("machineId is required")
	}

	// 校验函数
	validateAndInitJSON := func(data json.RawMessage, fieldName string) (json.RawMessage, error) {
		if len(data) == 0 || string(data) == "null" {
			return json.RawMessage("{}"), nil
		}
		var js interface{}
		if err := json.Unmarshal(data, &js); err != nil {
			return nil, fmt.Errorf("invalid %s JSON", fieldName)
		}

		return data, nil
	}

	var err error
	if cfg.AxisParams, err = validateAndInitJSON(cfg.AxisParams, "axisParams"); err != nil {
		return err
	}
	if cfg.CameraCalibration, err = validateAndInitJSON(cfg.CameraCalibration, "cameraCalibration"); err != nil {
		return err
	}
	if cfg.HeightCalibration, err = validateAndInitJSON(cfg.HeightCalibration, "heightCalibration"); err != nil {
		return err
	}
	if cfg.ScannerCalibration, err = validateAndInitJSON(cfg.ScannerCalibration, "scannerCalibration"); err != nil {
		return err
	}

	return s.store.UpsertConfig(ctx, cfg)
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
func (s *ConfigService) ListConfigs(ctx context.Context) (map[string]*model.MachineConfig, error) {
	list, err := s.store.ListConfigs(ctx)
	if err != nil {
		return nil, err
	}

	result := make(map[string]*model.MachineConfig)
	for i := range list {
		result[list[i].MachineID] = &list[i]
	}

	return result, nil
}
