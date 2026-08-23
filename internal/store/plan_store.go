// 实验计划、结果与证据持久化。
package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"task180-quantnoise/internal/model"
)

// CreatePlan 插入计划。
func (s *DB) CreatePlan(p *model.Plan) error {
	var frozenAt any
	if p.FrozenAt != nil {
		frozenAt = p.FrozenAt.Format(timeLayout)
	}
	_, err := s.db.Exec(
		`INSERT INTO plans (id, strategy_id, device_id, circuit_id, status, snapshot, created_at, frozen_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		p.ID, p.StrategyID, p.DeviceID, p.CircuitID, p.Status, p.Snapshot, p.CreatedAt.Format(timeLayout), frozenAt)
	if err != nil {
		return fmt.Errorf("insert plan: %w", err)
	}
	return nil
}

// GetPlan 按 ID 查询计划。
func (s *DB) GetPlan(id string) (*model.Plan, error) {
	row := s.db.QueryRow(
		`SELECT id, strategy_id, device_id, circuit_id, status, snapshot, created_at, frozen_at
		 FROM plans WHERE id = ?`, id)
	p, err := scanPlan(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: plan %s", model.ErrNotFound, id)
	}
	if err != nil {
		return nil, err
	}
	return p, nil
}

// ListPlans 列出全部计划。
func (s *DB) ListPlans() ([]*model.Plan, error) {
	rows, err := s.db.Query(
		`SELECT id, strategy_id, device_id, circuit_id, status, snapshot, created_at, frozen_at
		 FROM plans ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list plans: %w", err)
	}
	defer rows.Close()
	var out []*model.Plan
	for rows.Next() {
		p, err := scanPlan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// FindPlanByStrategy 查该策略是否存在计划（并发构建合并用）。
func (s *DB) FindPlanByStrategy(strategyID string) (*model.Plan, error) {
	row := s.db.QueryRow(
		`SELECT id, strategy_id, device_id, circuit_id, status, snapshot, created_at, frozen_at
		 FROM plans WHERE strategy_id = ? LIMIT 1`, strategyID)
	p, err := scanPlan(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: no plan for strategy %s", model.ErrNotFound, strategyID)
	}
	if err != nil {
		return nil, err
	}
	return p, nil
}

// UpdatePlanStatus 更新计划状态。
func (s *DB) UpdatePlanStatus(id, status string) error {
	res, err := s.db.Exec(`UPDATE plans SET status = ? WHERE id = ?`, status, id)
	if err != nil {
		return fmt.Errorf("update plan status: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("%w: plan %s", model.ErrNotFound, id)
	}
	return nil
}

// UpdatePlanSnapshot 更新计划快照与冻结时间。
func (s *DB) UpdatePlanSnapshot(id, snapshot string, frozenAt time.Time) error {
	_, err := s.db.Exec(
		`UPDATE plans SET snapshot = ?, frozen_at = ?, status = ? WHERE id = ?`,
		snapshot, frozenAt.Format(timeLayout), model.PlanFrozen, id)
	if err != nil {
		return fmt.Errorf("update plan snapshot: %w", err)
	}
	return nil
}

// SavePlanResults 事务性写入计划结果。
func (s *DB) SavePlanResults(planID string, results []model.PlanResult) error {
	tx, err := s.beginTx()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM plan_results WHERE plan_id = ?`, planID); err != nil {
		return fmt.Errorf("delete plan results: %w", err)
	}
	for _, r := range results {
		if _, err := tx.Exec(
			`INSERT OR REPLACE INTO plan_results (plan_id, variant_id, fold_scale, expectation, shots)
			 VALUES (?, ?, ?, ?, ?)`,
			r.PlanID, r.VariantID, r.FoldScale, r.Expectation, r.Shots); err != nil {
			return fmt.Errorf("insert plan result: %w", err)
		}
	}
	return tx.Commit()
}

// ListPlanResults 列出计划结果。
func (s *DB) ListPlanResults(planID string) ([]model.PlanResult, error) {
	rows, err := s.db.Query(
		`SELECT plan_id, variant_id, fold_scale, expectation, shots FROM plan_results WHERE plan_id = ?`,
		planID)
	if err != nil {
		return nil, fmt.Errorf("list plan results: %w", err)
	}
	defer rows.Close()
	var out []model.PlanResult
	for rows.Next() {
		var r model.PlanResult
		if err := rows.Scan(&r.PlanID, &r.VariantID, &r.FoldScale, &r.Expectation, &r.Shots); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// SaveEvidence 写入外推证据（按 plan 幂等）。
func (s *DB) SaveEvidence(ev *model.Evidence) error {
	pointsJSON, err := json.Marshal(ev.Points)
	if err != nil {
		return fmt.Errorf("marshal evidence points: %w", err)
	}
	_, err = s.db.Exec(
		`INSERT OR REPLACE INTO evidence (plan_id, method, points_json, extrapolated, r2, created_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		ev.PlanID, ev.Method, string(pointsJSON), ev.Extrapolated, ev.R2, ev.CreatedAt.Format(timeLayout))
	if err != nil {
		return fmt.Errorf("save evidence: %w", err)
	}
	return nil
}

// GetEvidence 按计划查询证据。
func (s *DB) GetEvidence(planID string) (*model.Evidence, error) {
	row := s.db.QueryRow(
		`SELECT plan_id, method, points_json, extrapolated, r2, created_at FROM evidence WHERE plan_id = ?`,
		planID)
	var ev model.Evidence
	var pointsJSON, createdAt string
	if err := row.Scan(&ev.PlanID, &ev.Method, &pointsJSON, &ev.Extrapolated, &ev.R2, &createdAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%w: evidence for plan %s", model.ErrNotFound, planID)
		}
		return nil, err
	}
	if err := json.Unmarshal([]byte(pointsJSON), &ev.Points); err != nil {
		return nil, fmt.Errorf("unmarshal evidence points: %w", err)
	}
	ev.CreatedAt = parseTime(createdAt)
	return &ev, nil
}

// PlanCount 统计计划数量。
func (s *DB) PlanCount() (int, error) { return s.count("plans") }

// FrozenPlanCount 统计冻结计划数量。
func (s *DB) FrozenPlanCount() (int, error) {
	return s.countWhere("plans", "status IN (?, ?)", model.PlanFrozen, model.PlanResultsAttached)
}

// EvidenceCount 统计证据数量。
func (s *DB) EvidenceCount() (int, error) { return s.count("evidence") }

func scanPlan(r rowScanner) (*model.Plan, error) {
	var p model.Plan
	var createdAt string
	var frozenAt sql.NullString
	if err := r.Scan(&p.ID, &p.StrategyID, &p.DeviceID, &p.CircuitID, &p.Status, &p.Snapshot, &createdAt, &frozenAt); err != nil {
		return nil, err
	}
	p.CreatedAt = parseTime(createdAt)
	if frozenAt.Valid {
		t := parseTime(frozenAt.String)
		p.FrozenAt = &t
	}
	return &p, nil
}
