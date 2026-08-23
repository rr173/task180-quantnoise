package service

import (
	"context"
	"sync"
	"testing"
	"time"

	"task180-quantnoise/internal/model"
	"task180-quantnoise/internal/store"
)

// newTestAppDB 构造带最小前置数据的 App：设备、电路、策略、可执行变体。
func newTestAppDB(t *testing.T) (*App, string) {
	t.Helper()
	path := t.TempDir() + "/svc.db"
	db, err := store.Open(path)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	now := time.Now().UTC()
	// 设备（声明噪声，避免资格校验缺噪声）。
	if err := db.CreateDevice(&model.Device{
		ID: "dev-1", Name: "qpu", QubitCount: 4, Status: model.DeviceAvailable,
		MaxShots: 1000, NoiseDeclared: true, NoiseRate: 0.01,
		CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatalf("create device: %v", err)
	}
	// 电路（Gates 为空，Build 不依赖具体门序列）。
	if err := db.CreateCircuit(&model.Circuit{
		ID: "cir-1", Name: "ghz", Hash: "h1",
		Depth: 4, Qubits: 4, Status: model.CircuitOrchestratable, CreatedAt: now,
	}); err != nil {
		t.Fatalf("create circuit: %v", err)
	}
	// 策略 + 两个可行变体（外推点 ≥2）。
	if err := db.CreateStrategy(&model.Strategy{
		ID: "strat-1", DeviceID: "dev-1", CircuitID: "cir-1",
		FoldScales: []int{1, 3}, Basis: model.BasisZ, ShotBudget: 100,
		Status: model.StrategyUsable, CreatedAt: now,
	}); err != nil {
		t.Fatalf("create strategy: %v", err)
	}
	if err := db.SaveVariants("strat-1", []model.Variant{
		{ID: "v1", StrategyID: "strat-1", FoldScale: 1, Depth: 4, Basis: model.BasisZ, Feasible: true},
		{ID: "v3", StrategyID: "strat-1", FoldScale: 3, Depth: 12, Basis: model.BasisZ, Feasible: true},
	}); err != nil {
		t.Fatalf("save variants: %v", err)
	}
	return New(db), "strat-1"
}

// TestPlanBuildConcurrentDedup 验证并发构建同一策略时只产生一份计划。
//
// 回归：store.DB.Lock/Unlock 曾为空实现，Build 的“查既有—不存在则创建”
// 临界区未串行化，并发请求各自查不到、各自 CreatePlan，产生多份等价计划。
// 修复后进程内互斥使该临界区原子，最终只保留一份计划。
func TestPlanBuildConcurrentDedup(t *testing.T) {
	app, strategyID := newTestAppDB(t)
	ctx := context.Background()

	const n = 32
	var (
		wg      sync.WaitGroup
		mu      sync.Mutex
		ids     = make(map[string]int, n)
		errs    []error
		barrier = make(chan struct{})
	)
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			// 屏障：尽量让各 goroutine 同时进入 Build 的临界区，
			// 放大“检查与创建之间”的竞争窗口。
			<-barrier
			p, err := app.Plans.Build(ctx, BuildInput{StrategyID: strategyID, Actor: "concurrent"})
			mu.Lock()
			if err != nil {
				errs = append(errs, err)
			} else if p != nil {
				ids[p.ID]++
			}
			mu.Unlock()
		}()
	}
	close(barrier)
	wg.Wait()

	if len(errs) > 0 {
		t.Fatalf("build errors: %v", errs[0])
	}
	if len(ids) == 0 {
		t.Fatal("未生成任何计划")
	}
	if len(ids) > 1 {
		// 修复前会命中此分支：多份不同 ID 的等价计划。
		got := make([]string, 0, len(ids))
		for id := range ids {
			got = append(got, id)
		}
		t.Fatalf("并发构建同一策略应合并为唯一计划，实际得到 %d 份：%v", len(ids), got)
	}
	// 落库计划总数应为 1。
	cnt, err := app.db.PlanCount()
	if err != nil {
		t.Fatalf("plan count: %v", err)
	}
	if cnt != 1 {
		t.Fatalf("plans 落库数 = %d，期望 1", cnt)
	}
}
