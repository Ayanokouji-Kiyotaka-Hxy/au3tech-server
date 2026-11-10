package store

import (
	"context"
	"database/sql"
	"errors"
	"goserver/internal/model"
)

type ConfigStore interface {
	GetConfig(ctx context.Context, machineID string) (*model.MachineConfig, error)
	UpsertConfig(ctx context.Context, cfg *model.MachineConfig) error
	DeleteConfig(ctx context.Context, machineID string) (bool, error)
	ListConfigs(ctx context.Context) ([]model.MachineConfig, error)
}

var _ ConfigStore = (*MySQLStore)(nil)

// * 获取配置
func (s *MySQLStore) GetConfig(ctx context.Context, machineID string) (*model.MachineConfig, error) {
	var cfg model.MachineConfig
	err := s.db.QueryRowContext(
		ctx,
		`SELECT machine_id, axis_params, camera_calibration, height_calibration, 
		scanner_calibration, created_at,updated_at FROM machine_configs
		WHERE machine_id = ?`,
		machineID,
	).Scan(
		&cfg.MachineID, &cfg.AxisParams, &cfg.CameraCalibration, &cfg.HeightCalibration,
		&cfg.ScannerCalibration, &cfg.CreatedAt, &cfg.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &cfg, nil

}

// * 更新或插入配置
func (s *MySQLStore) UpsertConfig(ctx context.Context, cfg *model.MachineConfig) error {
	query := `
		INSERT INTO machine_configs (machine_id, axis_params, camera_calibration, height_calibration, scanner_calibration) 
		VALUES (?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			axis_params = VALUES(axis_params),
			camera_calibration = VALUES(camera_calibration),
			height_calibration = VALUES(height_calibration),
			scanner_calibration = VALUES(scanner_calibration)
	`
	_, err := s.db.ExecContext(
		ctx,
		query,
		cfg.MachineID,
		cfg.AxisParams,
		cfg.CameraCalibration,
		cfg.HeightCalibration,
		cfg.ScannerCalibration,
	)
	return err
}

// * 删除配置
func (s *MySQLStore) DeleteConfig(ctx context.Context, machineID string) (bool, error) {
	res, err := s.db.ExecContext(
		ctx,
		`DELETE FROM machine_configs WHERE machine_id = ?`,
		machineID,
	)
	if err != nil {
		return false, err
	}
	affected, _ := res.RowsAffected()
	return affected > 0, nil
}

// * 获取配置列表
func (s *MySQLStore) ListConfigs(ctx context.Context) ([]model.MachineConfig, error) {
	query := `
		SELECT 
			machine_id, COALESCE(axis_params, '{}') AS axis_params, 
			COALESCE(camera_calibration, '{}') AS camera_calibration, 
			COALESCE(height_calibration, '{}') AS height_calibration, 
			COALESCE(scanner_calibration, '{}') AS scanner_calibration, 
			created_at,
			updated_at
		FROM machine_configs
	`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	configs := make([]model.MachineConfig, 0)
	for rows.Next() {
		var cfg model.MachineConfig
		err := rows.Scan(
			&cfg.MachineID,
			&cfg.AxisParams,
			&cfg.CameraCalibration,
			&cfg.HeightCalibration,
			&cfg.ScannerCalibration,
			&cfg.CreatedAt,
			&cfg.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		configs = append(configs, cfg)
	}
	return configs, rows.Err()
}
