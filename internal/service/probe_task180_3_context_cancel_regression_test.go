package service_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"task180-quantnoise/internal/model"
	"task180-quantnoise/internal/service"
	"task180-quantnoise/internal/store"
)

func TestBug03_CanceledBuildDoesNotPersistPlan(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "cancel.db"))
	if err != nil { t.Fatal(err) }
	defer db.Close()
	now := time.Now().UTC()
	if err := db.CreateDevice(&model.Device{ID: "dev-cancel", Name: "qpu", QubitCount: 1, Status: model.DeviceAvailable, MaxShots: 100, CreatedAt: now, UpdatedAt: now}); err != nil { t.Fatal(err) }
	if err := db.CreateCircuit(&model.Circuit{ID: "circ-cancel", Name: "c", Hash: "h-cancel", Gates: []model.Gate{{Name: "H", Qubits: []int{0}}}, Depth: 1, Qubits: 1, Status: model.CircuitOrchestratable, CreatedAt: now}); err != nil { t.Fatal(err) }
	if err := db.CreateStrategy(&model.Strategy{ID: "strat-cancel", DeviceID: "dev-cancel", CircuitID: "circ-cancel", FoldScales: []int{1, 3}, Basis: "Z", ShotBudget: 10, Status: model.StrategyUsable, CreatedAt: now}); err != nil { t.Fatal(err) }
	if err := db.SaveVariants("strat-cancel", []model.Variant{{ID: "v1", StrategyID: "strat-cancel", FoldScale: 1, Depth: 1, Feasible: true}, {ID: "v3", StrategyID: "strat-cancel", FoldScale: 3, Depth: 3, Feasible: true}}); err != nil { t.Fatal(err) }
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = service.New(db).Plans.Build(ctx, service.BuildInput{StrategyID: "strat-cancel", Actor: "canceled"})
	if err != context.Canceled { t.Fatalf("Build error = %v, want context canceled", err) }
	count, err := db.PlanCount()
	if err != nil { t.Fatal(err) }
	if count != 0 { t.Fatalf("plan count = %d after canceled build", count) }
}
