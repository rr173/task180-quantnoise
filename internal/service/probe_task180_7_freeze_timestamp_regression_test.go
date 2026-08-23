package service_test

import (
	"path/filepath"
	"testing"
	"time"

	"task180-quantnoise/internal/model"
	"task180-quantnoise/internal/service"
	"task180-quantnoise/internal/store"
)

func TestBug07_FreezePersistsTimestamp(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "freeze.db")); if err != nil { t.Fatal(err) }; defer db.Close()
	now := time.Now().UTC()
	if err := db.CreateDevice(&model.Device{ID: "dev-freeze", Name: "qpu", QubitCount: 1, Status: model.DeviceAvailable, MaxShots: 100, CreatedAt: now, UpdatedAt: now}); err != nil { t.Fatal(err) }
	if err := db.CreateCircuit(&model.Circuit{ID: "circ-freeze", Name: "c", Hash: "h-freeze", Gates: []model.Gate{{Name: "H", Qubits: []int{0}}}, Depth: 1, Qubits: 1, Status: model.CircuitOrchestratable, CreatedAt: now}); err != nil { t.Fatal(err) }
	if err := db.CreateStrategy(&model.Strategy{ID: "strat-freeze", DeviceID: "dev-freeze", CircuitID: "circ-freeze", FoldScales: []int{1, 3}, Basis: "Z", ShotBudget: 10, Status: model.StrategyUsable, CreatedAt: now}); err != nil { t.Fatal(err) }
	if err := db.SaveVariants("strat-freeze", []model.Variant{{ID: "v1", StrategyID: "strat-freeze", FoldScale: 1, Depth: 1, Feasible: true}, {ID: "v3", StrategyID: "strat-freeze", FoldScale: 3, Depth: 3, Feasible: true}}); err != nil { t.Fatal(err) }
	if err := db.CreatePlan(&model.Plan{ID: "plan-freeze", StrategyID: "strat-freeze", DeviceID: "dev-freeze", CircuitID: "circ-freeze", Status: model.PlanExecutable, CreatedAt: now}); err != nil { t.Fatal(err) }
	got, err := service.New(db).Plans.Freeze(t.Context(), "plan-freeze")
	if err != nil { t.Fatal(err) }
	if got.FrozenAt == nil { t.Fatal("frozen plan has no freeze timestamp") }
}
