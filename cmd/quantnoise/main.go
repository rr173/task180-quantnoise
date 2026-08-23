// task180-quantnoise 量子电路噪声缓解实验编排验证服务入口。
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"task180-quantnoise/internal/budget"
	"task180-quantnoise/internal/device"
	"task180-quantnoise/internal/evidence"
	"task180-quantnoise/internal/httpapi"
	"task180-quantnoise/internal/model"
	"task180-quantnoise/internal/plan"
	"task180-quantnoise/internal/service"
	"task180-quantnoise/internal/store"
)

var (
	addr   = flag.String("addr", ":8080", "HTTP listen address")
	dbPath = flag.String("db", "task180-quantnoise.db", "SQLite database path")
	smoke  = flag.Bool("smoke-test", false, "run offline smoke test and exit")
)

func main() {
	flag.Parse()

	if *smoke {
		tmp := *dbPath + ".smoke"
		_ = os.Remove(tmp)
		_ = os.Remove(tmp + "-shm")
		_ = os.Remove(tmp + "-wal")
		db, err := store.Open(tmp)
		if err != nil {
			log.Fatalf("open smoke db: %v", err)
		}
		if err := runSmoke(db); err != nil {
			_ = db.Close()
			log.Fatalf("smoke-test failed: %v", err)
		}
		_ = db.Close()
		_ = os.Remove(tmp)
		_ = os.Remove(tmp + "-shm")
		_ = os.Remove(tmp + "-wal")
		fmt.Println("smoke-test passed")
		return
	}

	db, err := store.Open(*dbPath)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer db.Close()

	app := service.New(db)
	srv := httpapi.NewServer(app)
	log.Printf("task180-quantnoise listening on %s (db=%s)", *addr, *dbPath)
	if err := http.ListenAndServe(*addr, srv.Handler()); err != nil {
		log.Fatalf("listen: %v", err)
	}
}

// runSmoke 端到端自检：
//  1. 登记设备（噪声模型 + 门集 + 基底）；
//  2. 上传并解析电路；
//  3. 创建策略（两种折叠尺度），展开变体并校验资格；
//  4. 预算分配与外推适用性；
//  5. 构建计划、冻结为不可变快照；
//  6. 关联结果并生成 ZNE 外推证据；
//  7. 关闭并重开数据库验证重启恢复与冻结计划不变性；
//  8. 负向用例：不支持的测量基底与预算超限被拒绝。
func runSmoke(db *store.DB) error {
	ctx := context.Background()
	app := service.New(db)

	// 1. 登记设备并声明能力。
	dev, err := app.Devices.Create(ctx, service.DeviceCreateInput{
		Name: "smoke-qpu", QubitCount: 4, MaxShots: 100_000,
	})
	if err != nil {
		return fmt.Errorf("create device: %w", err)
	}
	if dev.Status != model.DeviceDraft {
		return fmt.Errorf("新设备应为 draft，实际 %s", dev.Status)
	}
	for _, g := range []struct {
		gate  string
		basis string
		sq    bool
		tq    bool
	}{
		{"H", "", true, false}, {"X", "", true, false}, {"RX", "", true, false},
		{"RZ", "", true, false}, {"CNOT", "", false, true}, {"MEASURE", "Z", true, false},
		{"MEASURE", "X", true, false},
	} {
		if _, err := app.Devices.AddGate(ctx, dev.ID, g.gate, g.basis, g.sq, g.tq); err != nil {
			return fmt.Errorf("add gate %s: %w", g.gate, err)
		}
	}
	if _, err := app.Devices.DeclareNoise(ctx, dev.ID, 0.02); err != nil {
		return fmt.Errorf("declare noise: %w", err)
	}
	dev, err = app.Devices.SetStatus(ctx, dev.ID, model.DeviceAvailable)
	if err != nil {
		return fmt.Errorf("activate device: %w", err)
	}
	if dev.Status != model.DeviceAvailable {
		return fmt.Errorf("设备应为 available，实际 %s", dev.Status)
	}

	// 2. 上传电路并校验门集。
	c, err := app.Circuits.Upload(ctx, service.CircuitCreateInput{
		Name: "smoke-circuit",
		Source: "H 0\nCNOT 0 1\nRX 0 0.3\nMEASURE 0 Z\nMEASURE 1 Z",
	})
	if err != nil {
		return fmt.Errorf("upload circuit: %w", err)
	}
	validated, conflicts, err := app.Circuits.ValidateAgainstDevice(ctx, c.ID, dev.ID)
	if err != nil {
		return fmt.Errorf("validate circuit: %w", err)
	}
	if len(conflicts) > 0 || validated.Status != model.CircuitOrchestratable {
		return fmt.Errorf("电路应可编排，冲突=%v", conflicts)
	}

	// 3. 创建策略（折叠尺度 1、3 → 两个外推点）。
	st, err := app.Strategies.Create(ctx, service.ValidateInput{
		DeviceID: dev.ID, CircuitID: c.ID, FoldScales: []int{1, 3}, Basis: model.BasisZ, ShotBudget: 60_000,
	})
	if err != nil {
		return fmt.Errorf("create strategy: %w", err)
	}
	if st.Status != model.StrategyUsable {
		return fmt.Errorf("策略应为 usable，实际 %s", st.Status)
	}
	variants, err := app.Strategies.Variants(ctx, st.ID)
	if err != nil {
		return fmt.Errorf("list variants: %w", err)
	}
	if len(variants) != 2 {
		return fmt.Errorf("应展开 2 个变体，实际 %d", len(variants))
	}

	// 4. 预算分配（等分）与外推适用性。
	alloc, err := app.Strategies.AllocateShots(ctx, st.ID, budget.PolicyEqual)
	if err != nil {
		return fmt.Errorf("allocate shots: %w", err)
	}
	var total int64
	for _, a := range alloc {
		total += a.Shots
	}
	if total != 60_000 {
		return fmt.Errorf("shot 分配总和应为 60000，实际 %d", total)
	}
	appl, err := app.Strategies.ExtrapolationApplicability(ctx, st.ID)
	if err != nil {
		return fmt.Errorf("extrapolation applicability: %w", err)
	}
	if !appl.Applicable {
		return fmt.Errorf("策略应可外推，%v", appl.Reasons)
	}

	// 5. 构建计划并冻结。
	p, err := app.Plans.Build(ctx, service.BuildInput{StrategyID: st.ID, Actor: "smoke"})
	if err != nil {
		return fmt.Errorf("build plan: %w", err)
	}
	if p.Status != model.PlanExecutable {
		return fmt.Errorf("计划应可执行，实际 %s", p.Status)
	}
	// 并发合并：重复构建同一策略返回同一计划。
	p2, err := app.Plans.Build(ctx, service.BuildInput{StrategyID: st.ID, Actor: "smoke-dup"})
	if err != nil {
		return fmt.Errorf("rebuild plan: %w", err)
	}
	if p2.ID != p.ID {
		return fmt.Errorf("并发构建同一策略应合并为同一计划，%s != %s", p2.ID, p.ID)
	}
	frozen, err := app.Plans.Freeze(ctx, p.ID)
	if err != nil {
		return fmt.Errorf("freeze plan: %w", err)
	}
	if frozen.Status != model.PlanFrozen {
		return fmt.Errorf("计划应已冻结，实际 %s", frozen.Status)
	}

	// 6. 关联结果并生成外推证据（模拟带噪声测量）。
	m := device.DepolarizingModel{DeviceID: dev.ID, Rate: 0.02}
	results := []model.PlanResult{
		{PlanID: p.ID, VariantID: variants[0].ID, FoldScale: 1, Expectation: evidence.SimulateExpectation(0.8, m, c.Depth, 1), Shots: 30_000},
		{PlanID: p.ID, VariantID: variants[1].ID, FoldScale: 3, Expectation: evidence.SimulateExpectation(0.8, m, c.Depth, 3), Shots: 30_000},
	}
	pAttached, ev, err := app.Plans.AttachResults(ctx, p.ID, results)
	if err != nil {
		return fmt.Errorf("attach results: %w", err)
	}
	if pAttached.Status != model.PlanResultsAttached {
		return fmt.Errorf("计划应已关联结果，实际 %s", pAttached.Status)
	}
	if ev == nil || len(ev.Points) != 2 || ev.Extrapolated <= 0 {
		return fmt.Errorf("外推证据异常: %+v", ev)
	}

	// 7. 关闭并重开数据库验证重启恢复。
	if err := db.Close(); err != nil {
		return fmt.Errorf("close db: %w", err)
	}
	db2, err := store.Open(db.Path())
	if err != nil {
		return fmt.Errorf("reopen db: %w", err)
	}
	app2 := service.New(db2)
	frozen2, err := app2.Plans.Get(ctx, p.ID)
	if err != nil {
		return fmt.Errorf("重启后读取计划失败: %w", err)
	}
	if frozen2.Status != model.PlanResultsAttached || frozen2.Snapshot == "" {
		return fmt.Errorf("重启后计划状态/快照不一致")
	}
	// 重启后冻结快照须保留构建时设备的噪声率（噪声依据不丢失）。
	snap2, err := plan.ParseSnapshot(frozen2.Snapshot)
	if err != nil {
		return fmt.Errorf("重启后解析快照失败: %w", err)
	}
	if snap2.NoiseRate != 0.02 {
		return fmt.Errorf("重启后快照噪声率丢失: got %v, want 0.02", snap2.NoiseRate)
	}
	ev2, err := app2.Plans.Evidence(ctx, p.ID)
	if err != nil {
		return fmt.Errorf("重启后读取证据失败: %w", err)
	}
	if ev2.Extrapolated != ev.Extrapolated {
		return fmt.Errorf("重启后证据不一致")
	}

	// 设备噪声模型更新：旧计划保持原快照依据（噪声率不随设备更新改变）。
	if _, err := app2.Devices.DeclareNoise(ctx, dev.ID, 0.05); err != nil {
		return fmt.Errorf("update noise: %w", err)
	}
	frozen3, err := app2.Plans.Get(ctx, p.ID)
	if err != nil {
		return fmt.Errorf("读回计划失败: %w", err)
	}
	if frozen3.Snapshot != frozen2.Snapshot {
		return fmt.Errorf("设备更新不应改变冻结计划快照")
	}
	snap3, err := plan.ParseSnapshot(frozen3.Snapshot)
	if err != nil {
		return fmt.Errorf("设备更新后解析快照失败: %w", err)
	}
	if snap3.NoiseRate != 0.02 {
		return fmt.Errorf("冻结快照噪声率被设备更新污染: got %v, want 0.02", snap3.NoiseRate)
	}

	// 8. 负向用例。
	// 8a. 不支持的测量基底 → 策略不可外推/基底不可达。
	badCircuit, err := app2.Circuits.Upload(ctx, service.CircuitCreateInput{
		Name: "bad-basis", Source: "H 0\nMEASURE 0 Y",
	})
	if err != nil {
		return fmt.Errorf("upload bad circuit: %w", err)
	}
	badSt, err := app2.Strategies.Create(ctx, service.ValidateInput{
		DeviceID: dev.ID, CircuitID: badCircuit.ID, FoldScales: []int{1, 3}, Basis: model.BasisY, ShotBudget: 10_000,
	})
	if err != nil {
		return fmt.Errorf("create bad strategy: %w", err)
	}
	if badSt.Status == model.StrategyUsable {
		return fmt.Errorf("不支持的基底不应使策略可用")
	}
	// 8b. 预算超限。
	overSt, err := app2.Strategies.Create(ctx, service.ValidateInput{
		DeviceID: dev.ID, CircuitID: c.ID, FoldScales: []int{1, 3, 5}, Basis: model.BasisZ, ShotBudget: 999_999,
	})
	if err != nil {
		return fmt.Errorf("create over-budget strategy: %w", err)
	}
	if overSt.Status != model.StrategyBudgetExceeded {
		return fmt.Errorf("超预算策略应为 budget_exceeded，实际 %s", overSt.Status)
	}
	// 8c. 重复折叠尺度被拒绝。
	if _, err := app2.Strategies.Create(ctx, service.ValidateInput{
		DeviceID: dev.ID, CircuitID: c.ID, FoldScales: []int{1, 1}, Basis: model.BasisZ, ShotBudget: 10_000,
	}); err == nil {
		return fmt.Errorf("重复折叠尺度应被拒绝")
	}
	// 8d. 非奇数折叠因子被拒绝。
	if _, err := app2.Strategies.Create(ctx, service.ValidateInput{
		DeviceID: dev.ID, CircuitID: c.ID, FoldScales: []int{2}, Basis: model.BasisZ, ShotBudget: 10_000,
	}); err == nil {
		return fmt.Errorf("非奇数折叠尺度应被拒绝")
	}

	// 9. 统计断言。
	stats, err := app2.Stats(ctx)
	if err != nil {
		return fmt.Errorf("stats: %w", err)
	}
	if stats.DeviceCount != 1 || stats.CircuitCount < 2 || stats.PlanCount != 1 ||
		stats.FrozenPlanCount != 1 || stats.EvidenceCount != 1 || stats.ExecutableStrategy < 1 {
		return fmt.Errorf("统计异常: %+v", stats)
	}
	_ = db2.Close()
	return nil
}
