package service_test

import (
	"path/filepath"
	"sync"
	"testing"
	"time"

	"task180-quantnoise/internal/model"
	"task180-quantnoise/internal/service"
	"task180-quantnoise/internal/store"
)

func TestBug04_ConcurrentBuildMergesOnePlan(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "plans.db")); if err != nil { t.Fatal(err) }; defer db.Close()
	now := time.Now().UTC()
	if err := db.CreateDevice(&model.Device{ID: "dev-concurrent", Name: "qpu", QubitCount: 1, Status: model.DeviceAvailable, MaxShots: 100, CreatedAt: now, UpdatedAt: now}); err != nil { t.Fatal(err) }
	if err := db.CreateCircuit(&model.Circuit{ID: "circ-concurrent", Name: "c", Hash: "h-concurrent", Gates: []model.Gate{{Name: "H", Qubits: []int{0}}}, Depth: 1, Qubits: 1, Status: model.CircuitOrchestratable, CreatedAt: now}); err != nil { t.Fatal(err) }
	if err := db.CreateStrategy(&model.Strategy{ID: "strat-concurrent", DeviceID: "dev-concurrent", CircuitID: "circ-concurrent", FoldScales: []int{1, 3}, Basis: "Z", ShotBudget: 10, Status: model.StrategyUsable, CreatedAt: now}); err != nil { t.Fatal(err) }
	if err := db.SaveVariants("strat-concurrent", []model.Variant{{ID: "v1", StrategyID: "strat-concurrent", FoldScale: 1, Depth: 1, Feasible: true}, {ID: "v3", StrategyID: "strat-concurrent", FoldScale: 3, Depth: 3, Feasible: true}}); err != nil { t.Fatal(err) }
	app := service.New(db)
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ { wg.Add(1); go func(n int) { defer wg.Done(); _, _ = app.Plans.Build(t.Context(), service.BuildInput{StrategyID: "strat-concurrent", Actor: string(rune('a' + n))}) }(i) }
	wg.Wait()
	count, err := db.PlanCount(); if err != nil { t.Fatal(err) }; if count != 1 { t.Fatalf("plan count = %d, want 1", count) }
}
