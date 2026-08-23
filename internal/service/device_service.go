// 设备服务：登记、门集、噪声模型与状态流转。
package service

import (
	"context"
	"fmt"
	"strings"

	"task180-quantnoise/internal/device"
	"task180-quantnoise/internal/model"
	"task180-quantnoise/internal/store"
)

// DeviceService 提供设备域操作。
type DeviceService struct {
	db *store.DB
}

// CreateInput 登记设备入参。
type DeviceCreateInput struct {
	Name       string `json:"name"`
	QubitCount int    `json:"qubit_count"`
	MaxShots   int64  `json:"max_shots"`
}

// Create 登记一台设备（初始状态 draft）。
func (s *DeviceService) Create(ctx context.Context, in DeviceCreateInput) (*model.Device, error) {
	if err := device.ValidateDeviceInput(in.Name, in.QubitCount, in.MaxShots); err != nil {
		return nil, err
	}
	d := &model.Device{
		ID:         newID("dev"),
		Name:       strings.TrimSpace(in.Name),
		QubitCount: in.QubitCount,
		Status:     model.DeviceDraft,
		MaxShots:   in.MaxShots,
		CreatedAt:  store.NowUTC(),
		UpdatedAt:  store.NowUTC(),
	}
	if err := s.db.CreateDevice(d); err != nil {
		return nil, fmt.Errorf("create device: %w", err)
	}
	return d, nil
}

// Get 查询设备。
func (s *DeviceService) Get(ctx context.Context, id string) (*model.Device, error) {
	return s.db.GetDevice(id)
}

// List 列出设备。
func (s *DeviceService) List(ctx context.Context) ([]*model.Device, error) {
	return s.db.ListDevices()
}

// SetStatus 流转设备状态。
func (s *DeviceService) SetStatus(ctx context.Context, id, to string) (*model.Device, error) {
	d, err := s.db.GetDevice(id)
	if err != nil {
		return nil, err
	}
	if err := model.ValidateDeviceTransition(d.Status, to); err != nil {
		return nil, err
	}
	if err := s.db.UpdateDeviceStatus(id, to); err != nil {
		return nil, err
	}
	d.Status = to
	return d, nil
}

// AddGate 登记设备门集。
func (s *DeviceService) AddGate(ctx context.Context, deviceID, gate, basis string, singleQ, twoQ bool) (*model.DeviceGate, error) {
	if _, err := s.db.GetDevice(deviceID); err != nil {
		return nil, err
	}
	if err := device.ValidateGateInput(gate, basis, singleQ, twoQ); err != nil {
		return nil, err
	}
	g := model.DeviceGate{DeviceID: deviceID, Gate: strings.ToUpper(gate), Basis: strings.ToUpper(basis), SingleQ: singleQ, TwoQ: twoQ}
	if err := s.db.AddDeviceGate(g); err != nil {
		return nil, err
	}
	return &g, nil
}

// ListGates 列出设备门集。
func (s *DeviceService) ListGates(ctx context.Context, deviceID string) ([]model.DeviceGate, error) {
	if _, err := s.db.GetDevice(deviceID); err != nil {
		return nil, err
	}
	return s.db.ListDeviceGates(deviceID)
}

// DeclareNoise 声明设备噪声模型。
func (s *DeviceService) DeclareNoise(ctx context.Context, id string, rate float64) (*model.Device, error) {
	if _, err := s.db.GetDevice(id); err != nil {
		return nil, err
	}
	if err := device.ValidateNoiseRate(rate); err != nil {
		return nil, err
	}
	if err := s.db.UpdateDeviceNoise(id, true, rate); err != nil {
		return nil, err
	}
	return s.db.GetDevice(id)
}
