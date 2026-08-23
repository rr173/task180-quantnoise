package service

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"task180-quantnoise/internal/model"
	"task180-quantnoise/internal/store"
)

// TestBug07_FreezePersistsTimestamp 复现并锁定计划冻结时间持久化缺陷。
//
// 原始缺陷：plan.Freeze 只写快照与状态，未给 p.FrozenAt 打戳，
// 随后 (*PlanService).Freeze 解引用 *p.FrozenAt 触发
// panic: runtime error: invalid memory address or nil pointer dereference。
// 修复后冻结须写入有效冻结时间并持久化，重读后仍非空。
func TestBug07_FreezePersistsTimestamp(t *testing.T) {
	db := newServiceTestDB(t)
	defer db.Close()

	app := New(db)

	// 设备：声明噪声，可用，足以承载预算。
	dev := &model.Device{
		ID: "dev-1", Name: "qpu", QubitCount: 2, Status: model.DeviceAvailable,
		MaxShots: 10000, NoiseDeclared: true, NoiseRate: 0.01,
		CreatedAt: store.NowUTC(), UpdatedAt: store.NowUTC(),
	}
	if err := db.CreateDevice(dev); err != nil {
		t.Fatalf("create device: %v", err)
	}
	for _, g := range []model.DeviceGate{
		{DeviceID: "dev-1", Gate: "H", Basis: "Z", SingleQ: true},
		{DeviceID: "dev-1", Gate: "CNOT", Basis: "Z", TwoQ: true},
	} {
		if err := db.AddDeviceGate(g); err != nil {
			t.Fatalf("add gate: %v", err)
		}
	}

	// 电路：可编排，深度 > 0。
	c := &model.Circuit{
		ID: "cir-1", Name: "bell", Hash: "hash-1",
		Gates:  []model.Gate{{Name: "H", Qubits: []int{0}}, {Name: "CNOT", Qubits: []int{0, 1}}},
		Depth:  2, Qubits: 2, Status: model.CircuitOrchestratable, CreatedAt: store.NowUTC(),
	}
	if err := db.CreateCircuit(c); err != nil {
		t.Fatalf("create circuit: %v", err)
	}

	// 策略：两折叠尺度可外推，创建后应判为 usable。
	st, err := app.Strategies.Create(context.Background(), ValidateInput{
		DeviceID: "dev-1", CircuitID: "cir-1",
		FoldScales: []int{1, 3}, Basis: "Z", ShotBudget: 1000,
	})
	if err != nil {
		t.Fatalf("create strategy: %v", err)
	}
	if st.Status != model.StrategyUsable {
		t.Fatalf("strategy status = %s, want usable", st.Status)
	}

	// 构建计划：两折叠尺度可行，应判为 executable 可冻结。
	p, err := app.Plans.Build(context.Background(), BuildInput{StrategyID: st.ID})
	if err != nil {
		t.Fatalf("build plan: %v", err)
	}
	if p.Status != model.PlanExecutable {
		t.Fatalf("plan status = %s, want executable", p.Status)
	}

	// 冻结：此处曾因 *p.FrozenAt 为 nil 而 panic。
	frozen, err := app.Plans.Freeze(context.Background(), p.ID)
	if err != nil {
		t.Fatalf("freeze: %v", err)
	}
	if frozen.Status != model.PlanFrozen {
		t.Fatalf("status = %s, want frozen", frozen.Status)
	}
	if frozen.FrozenAt == nil || frozen.FrozenAt.IsZero() {
		t.Fatalf("frozen at nil/zero, plan = %+v", frozen)
	}
	if frozen.Snapshot == "" {
		t.Fatalf("snapshot empty, plan = %+v", frozen)
	}

	// 冻结时间应落在合理窗口内（非零时间），并随记录持久化。
	before := time.Now().UTC().Add(-time.Minute)
	if frozen.FrozenAt.Before(before) || frozen.FrozenAt.After(time.Now().UTC().Add(time.Minute)) {
		t.Fatalf("frozen at out of range: %v", frozen.FrozenAt)
	}

	// 重读：冻结时间必须被持久化（非空），即 bug07 的核心断言。
	reloaded, err := app.Plans.Get(context.Background(), p.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if reloaded.FrozenAt == nil || reloaded.FrozenAt.IsZero() {
		t.Fatalf("frozen at not persisted, plan = %+v", reloaded)
	}
	if !reloaded.FrozenAt.Equal(*frozen.FrozenAt) {
		t.Fatalf("frozen at changed: got %v want %v", reloaded.FrozenAt, frozen.FrozenAt)
	}
	if reloaded.Status != model.PlanFrozen || reloaded.Snapshot == "" {
		t.Fatalf("reloaded plan not frozen: %+v", reloaded)
	}

	// 重复冻结被拒绝（已冻结）。
	if _, err := app.Plans.Freeze(context.Background(), p.ID); err == nil {
		t.Fatal("double freeze should fail")
	}
}

// newServiceTestDB 构造临时数据库（迁移后可用）。
func newServiceTestDB(t *testing.T) *store.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := store.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() {
		db.Close()
		os.RemoveAll(filepath.Dir(path))
	})
	return db
}
