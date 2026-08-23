// 策略与变体持久化。
package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"task180-quantnoise/internal/model"
)

// CreateStrategy 插入策略（同一设备+电路+基底唯一）。
func (s *DB) CreateStrategy(st *model.Strategy) error {
	scalesJSON, err := json.Marshal(st.FoldScales)
	if err != nil {
		return fmt.Errorf("marshal fold scales: %w", err)
	}
	_, err = s.db.Exec(
		`INSERT INTO strategies (id, device_id, circuit_id, fold_scales_json, basis, shot_budget, status, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		st.ID, st.DeviceID, st.CircuitID, string(scalesJSON), st.Basis, st.ShotBudget, st.Status,
		st.CreatedAt.Format(timeLayout))
	if err != nil {
		return fmt.Errorf("insert strategy: %w", err)
	}
	return nil
}

// GetStrategy 按 ID 查询策略。
func (s *DB) GetStrategy(id string) (*model.Strategy, error) {
	row := s.db.QueryRow(
		`SELECT id, device_id, circuit_id, fold_scales_json, basis, shot_budget, status, created_at
		 FROM strategies WHERE id = ?`, id)
	st, err := scanStrategy(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: strategy %s", model.ErrNotFound, id)
	}
	if err != nil {
		return nil, err
	}
	return st, nil
}

// ListStrategies 列出全部策略。
func (s *DB) ListStrategies() ([]*model.Strategy, error) {
	rows, err := s.db.Query(
		`SELECT id, device_id, circuit_id, fold_scales_json, basis, shot_budget, status, created_at
		 FROM strategies ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list strategies: %w", err)
	}
	defer rows.Close()
	var out []*model.Strategy
	for rows.Next() {
		st, err := scanStrategy(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

// UpdateStrategyStatus 更新策略状态。
func (s *DB) UpdateStrategyStatus(id, status string) error {
	res, err := s.db.Exec(`UPDATE strategies SET status = ? WHERE id = ?`, status, id)
	if err != nil {
		return fmt.Errorf("update strategy status: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("%w: strategy %s", model.ErrNotFound, id)
	}
	return nil
}

// SaveVariants 事务性写入变体列表（覆盖该策略已有变体）。
func (s *DB) SaveVariants(strategyID string, variants []model.Variant) error {
	tx, err := s.beginTx()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM variants WHERE strategy_id = ?`, strategyID); err != nil {
		return fmt.Errorf("delete variants: %w", err)
	}
	for _, v := range variants {
		_, err := tx.Exec(
			`INSERT OR REPLACE INTO variants (id, strategy_id, fold_scale, depth, basis, shots, feasible, reason)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			v.ID, v.StrategyID, v.FoldScale, v.Depth, v.Basis, v.Shots, boolInt(v.Feasible), v.Reason)
		if err != nil {
			return fmt.Errorf("insert variant: %w", err)
		}
	}
	return tx.Commit()
}

// ListVariants 列出策略的全部变体。
func (s *DB) ListVariants(strategyID string) ([]model.Variant, error) {
	rows, err := s.db.Query(
		`SELECT id, strategy_id, fold_scale, depth, basis, shots, feasible, reason
		 FROM variants WHERE strategy_id = ? ORDER BY fold_scale`, strategyID)
	if err != nil {
		return nil, fmt.Errorf("list variants: %w", err)
	}
	defer rows.Close()
	var out []model.Variant
	for rows.Next() {
		var v model.Variant
		var fe int
		if err := rows.Scan(&v.ID, &v.StrategyID, &v.FoldScale, &v.Depth, &v.Basis, &v.Shots, &fe, &v.Reason); err != nil {
			return nil, err
		}
		v.Feasible = fe == 1
		out = append(out, v)
	}
	return out, rows.Err()
}

// UpdateVariantShots 更新变体 shot 分配。
func (s *DB) UpdateVariantShots(variantID string, shots int64) error {
	_, err := s.db.Exec(`UPDATE variants SET shots = ? WHERE id = ?`, shots, variantID)
	if err != nil {
		return fmt.Errorf("update variant shots: %w", err)
	}
	return nil
}

// StrategyCount 统计策略数量。
func (s *DB) StrategyCount() (int, error) { return s.count("strategies") }

// VariantCount 统计变体数量。
func (s *DB) VariantCount() (int, error) { return s.count("variants") }

// ExecutableStrategyCount 统计可用策略数量。
func (s *DB) ExecutableStrategyCount() (int, error) {
	return s.countWhere("strategies", "status = ?", model.StrategyUsable)
}

func scanStrategy(r rowScanner) (*model.Strategy, error) {
	var st model.Strategy
	var scalesJSON, createdAt string
	if err := r.Scan(&st.ID, &st.DeviceID, &st.CircuitID, &scalesJSON, &st.Basis, &st.ShotBudget, &st.Status, &createdAt); err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(scalesJSON), &st.FoldScales); err != nil {
		return nil, fmt.Errorf("unmarshal fold scales: %w", err)
	}
	st.CreatedAt = parseTime(createdAt)
	return &st, nil
}
