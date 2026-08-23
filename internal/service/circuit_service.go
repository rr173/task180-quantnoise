// 电路服务：上传、解析、门集冲突判定与封存。
package service

import (
	"context"
	"fmt"
	"strings"

	"task180-quantnoise/internal/circuit"
	"task180-quantnoise/internal/model"
	"task180-quantnoise/internal/store"
)

// CircuitService 提供电路域操作。
type CircuitService struct {
	db *store.DB
}

// CreateInput 上传电路入参。
type CircuitCreateInput struct {
	Name   string `json:"name"`
	Source string `json:"source"` // 多行门序列文本
}
// Upload 上传并解析电路。
//
// 若指纹已存在则复用既有记录（相同电路/策略/设备哈希复用计划的前提）。
func (s *CircuitService) Upload(ctx context.Context, in CircuitCreateInput) (*model.Circuit, error) {
	if strings.TrimSpace(in.Name) == "" {
		return nil, fmt.Errorf("%w: circuit name required", model.ErrInvalidInput)
	}
	parsed, err := circuit.Parse(in.Source)
	if err != nil {
		return nil, err
	}
	hash := circuit.Fingerprint(parsed.Gates)
	if existing, err := s.db.GetCircuitByHash(hash); err == nil {
		return existing, nil
	}
	c := &model.Circuit{
		ID:        newID("circ"),
		Name:      strings.TrimSpace(in.Name),
		Hash:      hash,
		Gates:     parsed.Gates,
		Depth:     parsed.Depth,
		Qubits:    parsed.Qubits,
		Status:    model.CircuitPending,
		CreatedAt: store.NowUTC(),
	}
	if err := s.db.CreateCircuit(c); err != nil {
		return nil, fmt.Errorf("create circuit: %w", err)
	}
	return c, nil
}

// Get 查询电路。
func (s *CircuitService) Get(ctx context.Context, id string) (*model.Circuit, error) {
	return s.db.GetCircuit(id)
}

// List 列出电路。
func (s *CircuitService) List(ctx context.Context) ([]*model.Circuit, error) {
	return s.db.ListCircuits()
}

// ValidateAgainstDevice 用设备门集校验电路，输出可编排/门集冲突。
//
// 返回更新后的电路与冲突明细（空 = 可编排）。
func (s *CircuitService) ValidateAgainstDevice(ctx context.Context, circuitID, deviceID string) (*model.Circuit, []string, error) {
	c, err := s.db.GetCircuit(circuitID)
	if err != nil {
		return nil, nil, err
	}
	gates, err := s.db.ListDeviceGates(deviceID)
	if err != nil {
		return nil, nil, err
	}
	conflicts := circuit.CheckGateConflict(c.Gates, gates)
	var to string
	if len(conflicts) == 0 {
		to = model.CircuitOrchestratable
	} else {
		to = model.CircuitGateConflict
	}
	if err := model.ValidateCircuitTransition(c.Status, to); err != nil {
		return nil, conflicts, err
	}
	if err := s.db.UpdateCircuitStatus(circuitID, to); err != nil {
		return nil, nil, err
	}
	c.Status = to
	return c, conflicts, nil
}

// Archive 封存电路。
func (s *CircuitService) Archive(ctx context.Context, id string) (*model.Circuit, error) {
	c, err := s.db.GetCircuit(id)
	if err != nil {
		return nil, err
	}
	if err := model.ValidateCircuitTransition(c.Status, model.CircuitArchived); err != nil {
		return nil, err
	}
	if err := s.db.UpdateCircuitStatus(id, model.CircuitArchived); err != nil {
		return nil, err
	}
	c.Status = model.CircuitArchived
	return c, nil
}
