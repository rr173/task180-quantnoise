// 共享辅助函数。
package store

import (
	"database/sql"
	"time"

	"task180-quantnoise/internal/model"
)

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func intBool(i int) bool { return i == 1 }

// scanDevice 扫描设备行。
func scanDevice(r rowScanner) (*model.Device, error) {
	var d model.Device
	var nd int
	var createdAt, updatedAt string
	if err := r.Scan(&d.ID, &d.Name, &d.QubitCount, &d.Status, &d.MaxShots, &nd, &d.NoiseRate, &createdAt, &updatedAt); err != nil {
		return nil, err
	}
	d.NoiseDeclared = nd == 1
	d.CreatedAt = parseTime(createdAt)
	d.UpdatedAt = parseTime(updatedAt)
	return &d, nil
}

// beginTx 开启事务。
func (s *DB) beginTx() (*sql.Tx, error) {
	return s.db.Begin()
}

// stats helpers

func (s *DB) count(table string) (int, error) {
	var n int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

// countWhere 按条件统计。
func (s *DB) countWhere(table, where string, args ...any) (int, error) {
	var n int
	q := "SELECT COUNT(*) FROM " + table
	if where != "" {
		q += " WHERE " + where
	}
	if err := s.db.QueryRow(q, args...).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

// now returns current UTC time.
func now() time.Time { return time.Now().UTC() }
