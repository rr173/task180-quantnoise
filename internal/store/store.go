// Package store 提供 SQLite 持久化与建表迁移。
package store

import (
	"database/sql"
	"fmt"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

// DB 包装 sql.DB，提供统一打开与迁移入口。
type DB struct {
	db   *sql.DB
	path string
	mu   sync.Mutex
}

// Open 打开（必要时创建）SQLite 数据库并执行迁移。
func Open(path string) (*DB, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)", path)
	raw, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite %s: %w", path, err)
	}
	raw.SetMaxOpenConns(1) // SQLite 单写者，避免并发写锁冲突
	s := &DB{db: raw, path: path}
	if err := s.migrate(); err != nil {
		_ = raw.Close()
		return nil, fmt.Errorf("migrate %s: %w", path, err)
	}
	return s, nil
}

// Path 返回数据库文件路径。
func (s *DB) Path() string { return s.path }

// Close 关闭数据库。
func (s *DB) Close() error { return s.db.Close() }

// DBHandle 暴露底层句柄供各 store 使用。
func (s *DB) DBHandle() *sql.DB { return s.db }

// Lock 提供进程内互斥，用于并发构建同一计划的合并。
//
// Build 在“查既有计划—不存在则创建”之间持锁，串行化该临界区，
// 避免并发请求同时通过存在性检查后各自 CreatePlan 产生重复计划。
// SQLite 自身亦设为单写者（SetMaxOpenConns(1)），但单写者只能阻止
// 第二次插入冲突，无法避免两路都查不到、各自生成不同 ID 的重复计划，
// 故仍需进程内互斥保证“检查与创建”作为原子动作。
func (s *DB) Lock()   { s.mu.Lock() }
func (s *DB) Unlock() { s.mu.Unlock() }

// NowUTC 统一时间源。
func NowUTC() time.Time { return time.Now().UTC() }

func (s *DB) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS devices (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			qubit_count INTEGER NOT NULL,
			status TEXT NOT NULL,
			max_shots INTEGER NOT NULL,
			noise_declared INTEGER NOT NULL DEFAULT 0,
			noise_rate REAL NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS device_gates (
			device_id TEXT NOT NULL,
			gate TEXT NOT NULL,
			basis TEXT NOT NULL DEFAULT '',
			single_q INTEGER NOT NULL,
			two_q INTEGER NOT NULL,
			PRIMARY KEY (device_id, gate, basis)
		)`,
		`CREATE TABLE IF NOT EXISTS circuits (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			hash TEXT NOT NULL UNIQUE,
			gates_json TEXT NOT NULL,
			depth INTEGER NOT NULL,
			qubits INTEGER NOT NULL,
			status TEXT NOT NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS strategies (
			id TEXT PRIMARY KEY,
			device_id TEXT NOT NULL,
			circuit_id TEXT NOT NULL,
			fold_scales_json TEXT NOT NULL,
			basis TEXT NOT NULL,
			shot_budget INTEGER NOT NULL,
			status TEXT NOT NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_strategies_dc ON strategies(device_id, circuit_id)`,
		`CREATE TABLE IF NOT EXISTS variants (
			id TEXT PRIMARY KEY,
			strategy_id TEXT NOT NULL,
			fold_scale INTEGER NOT NULL,
			depth INTEGER NOT NULL,
			basis TEXT NOT NULL,
			shots INTEGER NOT NULL,
			feasible INTEGER NOT NULL,
			reason TEXT NOT NULL DEFAULT '',
			UNIQUE (strategy_id, fold_scale)
		)`,
		`CREATE TABLE IF NOT EXISTS plans (
			id TEXT PRIMARY KEY,
			strategy_id TEXT NOT NULL,
			device_id TEXT NOT NULL,
			circuit_id TEXT NOT NULL,
			status TEXT NOT NULL,
			snapshot TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			frozen_at TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS plan_results (
			plan_id TEXT NOT NULL,
			variant_id TEXT NOT NULL,
			fold_scale INTEGER NOT NULL,
			expectation REAL NOT NULL,
			shots INTEGER NOT NULL,
			PRIMARY KEY (plan_id, variant_id)
		)`,
		`CREATE TABLE IF NOT EXISTS evidence (
			plan_id TEXT PRIMARY KEY,
			method TEXT NOT NULL,
			points_json TEXT NOT NULL,
			extrapolated REAL NOT NULL,
			r2 REAL NOT NULL,
			created_at TEXT NOT NULL
		)`,
	}
	for _, st := range stmts {
		if _, err := s.db.Exec(st); err != nil {
			return fmt.Errorf("migrate stmt: %w", err)
		}
	}
	return nil
}
