package service

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"task180-quantnoise/internal/model"
	"task180-quantnoise/internal/store"
)

// setupForBuild 准备一台可用设备、一条可编排电路与一份可用策略（含变体），
// 返回策略 ID 与 service.App，供构建计划测试复用。
func setupForBuild(t *testing.T) (*App, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "build.db")
	db, err := store.Open(path)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	app := New(db)

	ctx := context.Background()
	dev, err := app.Devices.Create(ctx, DeviceCreateInput{Name: "qpu", QubitCount: 2, MaxShots: 100_000})
	if err != nil {
		t.Fatalf("create device: %v", err)
	}
	for _, g := range []struct {
		gate, basis string
		sq, tq      bool
	}{
		{"H", "", true, false}, {"CNOT", "", false, true},
		{"MEASURE", "Z", true, false},
	} {
		if _, err := app.Devices.AddGate(ctx, dev.ID, g.gate, g.basis, g.sq, g.tq); err != nil {
			t.Fatalf("add gate %s: %v", g.gate, err)
		}
	}
	if _, err := app.Devices.DeclareNoise(ctx, dev.ID, 0.02); err != nil {
		t.Fatalf("declare noise: %v", err)
	}
	if _, err := app.Devices.SetStatus(ctx, dev.ID, model.DeviceAvailable); err != nil {
		t.Fatalf("activate device: %v", err)
	}
	c, err := app.Circuits.Upload(ctx, CircuitCreateInput{
		Name:   "c", Source: "H 0\nCNOT 0 1\nMEASURE 0 Z\nMEASURE 1 Z",
	})
	if err != nil {
		t.Fatalf("upload circuit: %v", err)
	}
	if _, _, err := app.Circuits.ValidateAgainstDevice(ctx, c.ID, dev.ID); err != nil {
		t.Fatalf("validate circuit: %v", err)
	}
	st, err := app.Strategies.Create(ctx, ValidateInput{
		DeviceID: dev.ID, CircuitID: c.ID, FoldScales: []int{1, 3},
		Basis: model.BasisZ, ShotBudget: 60_000,
	})
	if err != nil {
		t.Fatalf("create strategy: %v", err)
	}
	if st.Status != model.StrategyUsable {
		t.Fatalf("strategy not usable: %s", st.Status)
	}
	return app, st.ID
}

func TestBuildCanceledContextCreatesNoPlan(t *testing.T) {
	app, stratID := setupForBuild(t)

	// 入口 context 已取消：必须立即停止，不创建或持久化计划。
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := app.Plans.Build(ctx, BuildInput{StrategyID: stratID}); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled ctx: err = %v, want context.Canceled", err)
	}
	// 取消后数据库中不应存在任何计划。
	plans, err := app.db.ListPlans()
	if err != nil {
		t.Fatalf("list plans: %v", err)
	}
	if len(plans) != 0 {
		t.Fatalf("canceled build must not persist a plan, got %d", len(plans))
	}
}

func TestBuildPersistsPlanWhenContextLive(t *testing.T) {
	app, stratID := setupForBuild(t)
	ctx := context.Background()

	p, err := app.Plans.Build(ctx, BuildInput{StrategyID: stratID, Actor: "test"})
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if p.Status != model.PlanExecutable {
		t.Fatalf("plan status = %s, want executable", p.Status)
	}
	// 计划已持久化，且按最终状态单次写入（无残留 building 行）。
	got, err := app.db.GetPlan(p.ID)
	if err != nil {
		t.Fatalf("get plan: %v", err)
	}
	if got.Status != model.PlanExecutable {
		t.Fatalf("persisted status = %s, want executable", got.Status)
	}
	// 并发合并：重复构建同一策略返回同一计划。
	p2, err := app.Plans.Build(ctx, BuildInput{StrategyID: stratID, Actor: "dup"})
	if err != nil {
		t.Fatalf("rebuild: %v", err)
	}
	if p2.ID != p.ID {
		t.Fatalf("concurrent build should merge, %s != %s", p2.ID, p.ID)
	}
}

func TestBuildDeadlineExceededCreatesNoPlan(t *testing.T) {
	app, stratID := setupForBuild(t)

	// 超时 context（已过期）应同样停止且不持久化。
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	if _, err := app.Plans.Build(ctx, BuildInput{StrategyID: stratID}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expired deadline ctx: err = %v, want DeadlineExceeded", err)
	}
	plans, _ := app.db.ListPlans()
	if len(plans) != 0 {
		t.Fatalf("expired deadline build must not persist a plan, got %d", len(plans))
	}
}
