package model

import (
	"encoding/json"
	"time"
)

// ! 机型完整配置实体
type MachineConfig struct {
	MachineID   string          `json:"machineId"`
	MachineName string          `json:"machineName"`
	ConfigData  json.RawMessage `json:"configData" gorm:"type:json"`
	CreatedAt   time.Time       `json:"createdAt"`
	UpdatedAt   time.Time       `json:"updatedAt"`
}

// ! 机型简略信息
type MachineBasic struct {
	MachineID   string `json:"machineId"`
	MachineName string `json:"machineName"`
}
