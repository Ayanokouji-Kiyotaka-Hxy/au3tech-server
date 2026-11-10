package model

import (
	"encoding/json"
	"time"
)

type MachineConfig struct {
	MachineID string `json:"machineId"`

	AxisParams         json.RawMessage `json:"axisParams"`
	CameraCalibration  json.RawMessage `json:"cameraCalibration"`
	HeightCalibration  json.RawMessage `json:"heightCalibration"`
	ScannerCalibration json.RawMessage `json:"scannerCalibration"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
