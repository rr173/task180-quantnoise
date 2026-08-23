// Package model 定义量子电路噪声缓解实验编排领域实体与状态机。
package model

import (
	"fmt"
	"time"
)

// 设备配置状态机：draft → available → restricted → retired。
const (
	DeviceDraft      = "draft"
	DeviceAvailable  = "available"
	DeviceRestricted = "restricted"
	DeviceRetired    = "retired"
)

// 电路状态机：pending → orchestratable / gate_conflict → archived。
const (
	CircuitPending          = "pending"
	CircuitOrchestratable   = "orchestratable"
	CircuitGateConflict     = "gate_conflict"
	CircuitArchived         = "archived"
)

// 缓解策略状态机：pending → usable / budget_exceeded / not_extrapolatable。
const (
	StrategyPending          = "pending"
	StrategyUsable           = "usable"
	StrategyBudgetExceeded   = "budget_exceeded"
	StrategyNotExtrapolatable = "not_extrapolatable"
)

// 实验计划状态机：building → executable / needs_adjustment → frozen → results_attached。
const (
	PlanBuilding       = "building"
	PlanExecutable     = "executable"
	PlanNeedsAdjust    = "needs_adjustment"
	PlanFrozen         = "frozen"
	PlanResultsAttached = "results_attached"
)

// 测量基底。
const (
	BasisZ = "Z"
	BasisX = "X"
	BasisY = "Y"
)

// Device 表示一台量子设备的配置与能力声明。
type Device struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	QubitCount    int       `json:"qubit_count"`
	Status        string    `json:"status"`
	MaxShots      int64     `json:"max_shots"`
	NoiseDeclared bool      `json:"noise_declared"`
	NoiseRate     float64   `json:"noise_rate"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// DeviceGate 表示设备允许使用的一个门原语。
type DeviceGate struct {
	DeviceID string `json:"device_id"`
	Gate     string `json:"gate"`
	Basis    string `json:"basis"`
	SingleQ  bool   `json:"single_q"`
	TwoQ     bool   `json:"two_q"`
}

// Gate 表示逻辑电路中的一个门操作。
type Gate struct {
	Name   string  `json:"name"`
	Qubits []int   `json:"qubits"`
	Angle  float64 `json:"angle,omitempty"`
	Basis  string  `json:"basis,omitempty"`
}

// Circuit 表示一条已上传的逻辑电路。
type Circuit struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Hash      string    `json:"hash"`
	Gates     []Gate    `json:"gates"`
	Depth     int       `json:"depth"`
	Qubits    int       `json:"qubits"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// Strategy 表示一份噪声缓解策略：折叠尺度 + 测量基底 + shot 预算。
type Strategy struct {
	ID         string    `json:"id"`
	DeviceID   string    `json:"device_id"`
	CircuitID  string    `json:"circuit_id"`
	FoldScales []int     `json:"fold_scales"`
	Basis      string    `json:"basis"`
	ShotBudget int64     `json:"shot_budget"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

// Variant 表示策略展开出的一个电路变体。
type Variant struct {
	ID         string  `json:"id"`
	StrategyID string  `json:"strategy_id"`
	FoldScale  int     `json:"fold_scale"`
	Depth      int     `json:"depth"`
	Basis      string  `json:"basis"`
	Shots      int64   `json:"shots"`
	Feasible   bool    `json:"feasible"`
	Reason     string  `json:"reason,omitempty"`
}

// BudgetAllocation 表示一次 shot 预算分配结果。
type BudgetAllocation struct {
	VariantID string  `json:"variant_id"`
	Shots     int64   `json:"shots"`
	Weight    float64 `json:"weight"`
}

// ExtrapolationPoint 表示一个外推数据点（某折叠尺度下的期望值）。
type ExtrapolationPoint struct {
	FoldScale   int     `json:"fold_scale"`
	Expectation float64 `json:"expectation"`
}

// Evidence 表示零噪声外推（ZNE）验证证据。
type Evidence struct {
	PlanID       string                `json:"plan_id"`
	Method       string                `json:"method"`
	Points       []ExtrapolationPoint  `json:"points"`
	Extrapolated float64               `json:"extrapolated"`
	R2           float64               `json:"r2"`
	CreatedAt    time.Time             `json:"created_at"`
}

// Plan 表示一份实验计划（可冻结为不可变快照）。
type Plan struct {
	ID         string     `json:"id"`
	StrategyID string     `json:"strategy_id"`
	DeviceID   string     `json:"device_id"`
	CircuitID  string     `json:"circuit_id"`
	Status     string     `json:"status"`
	Snapshot   string     `json:"snapshot"`
	CreatedAt  time.Time  `json:"created_at"`
	FrozenAt   *time.Time `json:"frozen_at,omitempty"`
}

// PlanResult 表示计划关联的一条实验结果。
type PlanResult struct {
	PlanID      string  `json:"plan_id"`
	VariantID   string  `json:"variant_id"`
	FoldScale   int     `json:"fold_scale"`
	Expectation float64 `json:"expectation"`
	Shots       int64   `json:"shots"`
}

// Stats 汇总统计。
type Stats struct {
	DeviceCount        int `json:"device_count"`
	CircuitCount       int `json:"circuit_count"`
	StrategyCount      int `json:"strategy_count"`
	PlanCount          int `json:"plan_count"`
	FrozenPlanCount    int `json:"frozen_plan_count"`
	VariantCount       int `json:"variant_count"`
	EvidenceCount      int `json:"evidence_count"`
	ExecutableStrategy int `json:"executable_strategy"`
}

func (s Stats) String() string {
	return fmt.Sprintf("devices=%d circuits=%d strategies=%d variants=%d plans=%d frozen=%d evidence=%d",
		s.DeviceCount, s.CircuitCount, s.StrategyCount, s.VariantCount, s.PlanCount, s.FrozenPlanCount, s.EvidenceCount)
}
