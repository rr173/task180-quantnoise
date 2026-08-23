// 设备持久化：设备表与门集表。
package store

import (
	"database/sql"
	"errors"
	"fmt"

	"task180-quantnoise/internal/model"
)

// CreateDevice 插入设备。
func (s *DB) CreateDevice(d *model.Device) error {
	_, err := s.db.Exec(
		`INSERT INTO devices (id, name, qubit_count, status, max_shots, noise_declared, noise_rate, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		d.ID, d.Name, d.QubitCount, d.Status, d.MaxShots, boolInt(d.NoiseDeclared), d.NoiseRate,
		d.CreatedAt.Format(timeLayout), d.UpdatedAt.Format(timeLayout),
	)
	if err != nil {
		return fmt.Errorf("insert device: %w", err)
	}
	return nil
}

// GetDevice 按 ID 查询设备。
func (s *DB) GetDevice(id string) (*model.Device, error) {
	row := s.db.QueryRow(
		`SELECT id, name, qubit_count, status, max_shots, noise_declared, noise_rate, created_at, updated_at
		 FROM devices WHERE id = ?`, id)
	d, err := scanDevice(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: device %s", model.ErrNotFound, id)
	}
	if err != nil {
		return nil, err
	}
	return d, nil
}

// ListDevices 列出全部设备（按创建时间倒序）。
func (s *DB) ListDevices() ([]*model.Device, error) {
	rows, err := s.db.Query(
		`SELECT id, name, qubit_count, status, max_shots, noise_declared, noise_rate, created_at, updated_at
		 FROM devices ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list devices: %w", err)
	}
	defer rows.Close()
	var out []*model.Device
	for rows.Next() {
		d, err := scanDevice(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// UpdateDeviceStatus 更新设备状态与更新时间。
func (s *DB) UpdateDeviceStatus(id, status string) error {
	res, err := s.db.Exec(
		`UPDATE devices SET status = ?, updated_at = ? WHERE id = ?`,
		status, NowUTC().Format(timeLayout), id)
	if err != nil {
		return fmt.Errorf("update device status: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("%w: device %s", model.ErrNotFound, id)
	}
	return nil
}

// UpdateDeviceNoise 声明/更新设备噪声模型。
func (s *DB) UpdateDeviceNoise(id string, declared bool, rate float64) error {
	res, err := s.db.Exec(
		`UPDATE devices SET noise_declared = ?, noise_rate = ?, updated_at = ? WHERE id = ?`,
		boolInt(declared), rate, NowUTC().Format(timeLayout), id)
	if err != nil {
		return fmt.Errorf("update device noise: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("%w: device %s", model.ErrNotFound, id)
	}
	return nil
}

// AddDeviceGate 登记设备门集（幂等）。
func (s *DB) AddDeviceGate(g model.DeviceGate) error {
	_, err := s.db.Exec(
		`INSERT OR IGNORE INTO device_gates (device_id, gate, basis, single_q, two_q)
		 VALUES (?, ?, ?, ?, ?)`,
		g.DeviceID, g.Gate, g.Basis, boolInt(g.SingleQ), boolInt(g.TwoQ))
	if err != nil {
		return fmt.Errorf("insert device gate: %w", err)
	}
	return nil
}

// ListDeviceGates 列出设备门集。
func (s *DB) ListDeviceGates(deviceID string) ([]model.DeviceGate, error) {
	rows, err := s.db.Query(
		`SELECT device_id, gate, basis, single_q, two_q FROM device_gates WHERE device_id = ?`,
		deviceID)
	if err != nil {
		return nil, fmt.Errorf("list device gates: %w", err)
	}
	defer rows.Close()
	var out []model.DeviceGate
	for rows.Next() {
		var g model.DeviceGate
		var sq, tq int
		if err := rows.Scan(&g.DeviceID, &g.Gate, &g.Basis, &sq, &tq); err != nil {
			return nil, err
		}
		g.SingleQ = sq == 1
		g.TwoQ = tq == 1
		out = append(out, g)
	}
	return out, rows.Err()
}

// DeviceCount 统计设备数量。
func (s *DB) DeviceCount() (int, error) {
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM devices`).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}
