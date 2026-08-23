// 电路持久化。
package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"task180-quantnoise/internal/model"
)

const timeLayout = "2006-01-02T15:04:05.999999999Z07:00"

// CreateCircuit 插入电路（哈希唯一）。
func (s *DB) CreateCircuit(c *model.Circuit) error {
	gatesJSON, err := json.Marshal(c.Gates)
	if err != nil {
		return fmt.Errorf("marshal circuit gates: %w", err)
	}
	_, err = s.db.Exec(
		`INSERT INTO circuits (id, name, hash, gates_json, depth, qubits, status, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		c.ID, c.Name, c.Hash, string(gatesJSON), c.Depth, c.Qubits, c.Status, c.CreatedAt.Format(timeLayout))
	if err != nil {
		return fmt.Errorf("insert circuit: %w", err)
	}
	return nil
}

// GetCircuitByHash 按指纹查电路（用于相同电路复用计划）。
func (s *DB) GetCircuitByHash(hash string) (*model.Circuit, error) {
	row := s.db.QueryRow(
		`SELECT id, name, hash, gates_json, depth, qubits, status, created_at
		 FROM circuits WHERE hash = ?`, hash)
	c, err := scanCircuit(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: circuit hash %s", model.ErrNotFound, hash)
	}
	if err != nil {
		return nil, err
	}
	return c, nil
}

// GetCircuit 按 ID 查询电路。
func (s *DB) GetCircuit(id string) (*model.Circuit, error) {
	row := s.db.QueryRow(
		`SELECT id, name, hash, gates_json, depth, qubits, status, created_at
		 FROM circuits WHERE id = ?`, id)
	c, err := scanCircuit(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: circuit %s", model.ErrNotFound, id)
	}
	if err != nil {
		return nil, err
	}
	return c, nil
}

// ListCircuits 列出全部电路。
func (s *DB) ListCircuits() ([]*model.Circuit, error) {
	rows, err := s.db.Query(
		`SELECT id, name, hash, gates_json, depth, qubits, status, created_at
		 FROM circuits ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list circuits: %w", err)
	}
	defer rows.Close()
	var out []*model.Circuit
	for rows.Next() {
		c, err := scanCircuit(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// UpdateCircuitStatus 更新电路状态。
func (s *DB) UpdateCircuitStatus(id, status string) error {
	res, err := s.db.Exec(`UPDATE circuits SET status = ? WHERE id = ?`, status, id)
	if err != nil {
		return fmt.Errorf("update circuit status: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("%w: circuit %s", model.ErrNotFound, id)
	}
	return nil
}

// CircuitCount 统计电路数量。
func (s *DB) CircuitCount() (int, error) {
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM circuits`).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanCircuit(r rowScanner) (*model.Circuit, error) {
	var c model.Circuit
	var gatesJSON, createdAt string
	if err := r.Scan(&c.ID, &c.Name, &c.Hash, &gatesJSON, &c.Depth, &c.Qubits, &c.Status, &createdAt); err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(gatesJSON), &c.Gates); err != nil {
		return nil, fmt.Errorf("unmarshal circuit gates: %w", err)
	}
	c.CreatedAt = parseTime(createdAt)
	return &c, nil
}

func parseTime(s string) time.Time {
	t, err := time.Parse(timeLayout, s)
	if err != nil {
		return time.Time{}
	}
	return t
}
