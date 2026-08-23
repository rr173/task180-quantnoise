package service_test

import (
	"path/filepath"
	"testing"

	"task180-quantnoise/internal/budget"
	"task180-quantnoise/internal/model"
	"task180-quantnoise/internal/service"
	"task180-quantnoise/internal/store"
)

func TestBug01_BudgetAllocationPreservesMinimumAndTotal(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "budget.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	app := service.New(db)
	dev, err := app.Devices.Create(t.Context(), service.DeviceCreateInput{Name: "budget-qpu", QubitCount: 2, MaxShots: 3})
	if err != nil {
		t.Fatal(err)
	}
	for _, gate := range []struct{ name, basis string }{{"H", ""}, {"MEASURE", "Z"}} {
		if _, err := app.Devices.AddGate(t.Context(), dev.ID, gate.name, gate.basis, true, false); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := app.Devices.DeclareNoise(t.Context(), dev.ID, 0.02); err != nil {
		t.Fatal(err)
	}
	if _, err := app.Devices.SetStatus(t.Context(), dev.ID, model.DeviceAvailable); err != nil {
		t.Fatal(err)
	}
	c, err := app.Circuits.Upload(t.Context(), service.CircuitCreateInput{Name: "budget-circuit", Source: "H 0\nMEASURE 0 Z"})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := app.Circuits.ValidateAgainstDevice(t.Context(), c.ID, dev.ID); err != nil {
		t.Fatal(err)
	}
	st, err := app.Strategies.Create(t.Context(), service.ValidateInput{
		DeviceID: dev.ID, CircuitID: c.ID, FoldScales: []int{1, 101, 201}, Basis: "Z", ShotBudget: 3,
	})
	if err != nil {
		t.Fatal(err)
	}
	alloc, err := app.Strategies.AllocateShots(t.Context(), st.ID, budget.PolicyDepthWeighted)
	if err != nil {
		t.Fatal(err)
	}
	var total int64
	for _, item := range alloc {
		if item.Shots < 1 {
			t.Fatalf("variant %s received %d shots", item.VariantID, item.Shots)
		}
		total += item.Shots
	}
	if total != 3 {
		t.Fatalf("allocated total = %d, want 3", total)
	}
	feasible, err := app.Strategies.BudgetFeasibility(t.Context(), st.ID)
	if err != nil || !feasible.Feasible {
		t.Fatalf("budget feasibility = %+v, err=%v", feasible, err)
	}
}
