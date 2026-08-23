// Package plan 负责实验计划的构建、冻结与结果关联编排。
package plan

import (
	"encoding/json"
	"fmt"
	"time"
)

// Snapshot 是冻结计划的不可变快照内容。
//
// 快照固化策略 ID、设备/电路指纹、折叠尺度、测量基底、shot 分配与
// 外推适用性结论，并固化构建时设备的噪声率（噪声依据）——即使后续
// 设备更新、电路变更，冻结计划仍保持原依据。
type Snapshot struct {
	PlanID          string    `json:"plan_id"`
	StrategyID      string    `json:"strategy_id"`
	DeviceID        string    `json:"device_id"`
	CircuitID       string    `json:"circuit_id"`
	CircuitHash     string    `json:"circuit_hash"`
	DeviceName      string    `json:"device_name"`
	NoiseRate       float64   `json:"noise_rate"`
	FoldScales      []int     `json:"fold_scales"`
	Basis           string    `json:"basis"`
	ShotBudget      int64     `json:"shot_budget"`
	VariantCount    int       `json:"variant_count"`
	ExtrapolationOK bool      `json:"extrapolation_ok"`
	FrozenAt        time.Time `json:"frozen_at"`
}

// SnapshotJSON 序列化快照。
func SnapshotJSON(s Snapshot) (string, error) {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshal snapshot: %w", err)
	}
	return string(b), nil
}

// ParseSnapshot 反序列化快照。
func ParseSnapshot(raw string) (*Snapshot, error) {
	var s Snapshot
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return nil, fmt.Errorf("unmarshal snapshot: %w", err)
	}
	return &s, nil
}
