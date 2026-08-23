package plan

import (
	"testing"
	"time"

	"task180-quantnoise/internal/model"
)

func TestDecideExecutable(t *testing.T) {
	st := &model.Strategy{ID: "s", Status: model.StrategyUsable}
	out := DecideExecutable(st, 2)
	if !out.Executable || out.Status != model.PlanExecutable {
		t.Fatalf("should be executable: %+v", out)
	}
}

func TestDecideNeedsAdjustOnStatus(t *testing.T) {
	st := &model.Strategy{ID: "s", Status: model.StrategyBudgetExceeded}
	out := DecideExecutable(st, 2)
	if out.Executable || out.Status != model.PlanNeedsAdjust {
		t.Fatalf("should need adjustment: %+v", out)
	}
}

func TestDecideNeedsAdjustOnNoVariants(t *testing.T) {
	st := &model.Strategy{ID: "s", Status: model.StrategyUsable}
	out := DecideExecutable(st, 0)
	if out.Executable {
		t.Fatalf("no variants should block: %+v", out)
	}
}

func TestSnapshotRoundTrip(t *testing.T) {
	snap := Snapshot{
		PlanID: "p1", StrategyID: "s1", CircuitHash: "abc",
		FoldScales: []int{1, 3}, Basis: "Z", ShotBudget: 100,
		NoiseRate: 0.02, FrozenAt: time.Now().UTC(),
	}
	raw, err := SnapshotJSON(snap)
	if err != nil {
		t.Fatalf("snapshot json: %v", err)
	}
	parsed, err := ParseSnapshot(raw)
	if err != nil {
		t.Fatalf("parse snapshot: %v", err)
	}
	if parsed.PlanID != "p1" || parsed.CircuitHash != "abc" || len(parsed.FoldScales) != 2 {
		t.Fatalf("round trip mismatch: %+v", parsed)
	}
	if parsed.NoiseRate != 0.02 {
		t.Fatalf("noise rate lost in round trip: got %v, want 0.02", parsed.NoiseRate)
	}
}

func TestSnapshotPersistsNoiseRate(t *testing.T) {
	snap := Snapshot{
		PlanID: "p1", StrategyID: "s1", CircuitHash: "abc",
		FoldScales: []int{1, 3}, Basis: "Z", ShotBudget: 100,
		NoiseRate: 0.02, FrozenAt: time.Now().UTC(),
	}
	raw, err := SnapshotJSON(snap)
	if err != nil {
		t.Fatalf("snapshot json: %v", err)
	}
	parsed, err := ParseSnapshot(raw)
	if err != nil {
		t.Fatalf("parse snapshot: %v", err)
	}
	if parsed.NoiseRate != 0.02 {
		t.Fatalf("noise rate not persisted: got %v", parsed.NoiseRate)
	}
}

func TestFreeze(t *testing.T) {
	p := &model.Plan{ID: "p", Status: model.PlanExecutable}
	snap := Snapshot{PlanID: "p", FoldScales: []int{1, 3}, NoiseRate: 0.02}
	if err := Freeze(p, snap); err != nil {
		t.Fatalf("freeze: %v", err)
	}
	if p.Status != model.PlanFrozen || p.FrozenAt == nil || p.Snapshot == "" {
		t.Fatalf("plan not frozen: %+v", p)
	}
	// 冻结快照须保留噪声率依据。
	parsed, err := ParseSnapshot(p.Snapshot)
	if err != nil {
		t.Fatalf("parse frozen snapshot: %v", err)
	}
	if parsed.NoiseRate != 0.02 {
		t.Fatalf("frozen snapshot lost noise rate: got %v", parsed.NoiseRate)
	}
	// 重复冻结被拒绝
	if err := Freeze(p, snap); err == nil {
		t.Fatal("double freeze should fail")
	}
}

func TestFreezeRejectsNonExecutable(t *testing.T) {
	p := &model.Plan{ID: "p", Status: model.PlanBuilding}
	if err := Freeze(p, Snapshot{}); err == nil {
		t.Fatal("freezing building plan should fail")
	}
}

func TestAttachResults(t *testing.T) {
	p := &model.Plan{ID: "p", Status: model.PlanFrozen}
	results := []model.PlanResult{
		{PlanID: "p", VariantID: "v1", FoldScale: 1, Expectation: 0.7},
		{PlanID: "p", VariantID: "v2", FoldScale: 3, Expectation: 0.5},
	}
	pts, err := AttachResults(p, results)
	if err != nil {
		t.Fatalf("attach: %v", err)
	}
	if p.Status != model.PlanResultsAttached {
		t.Fatalf("status = %s, want results_attached", p.Status)
	}
	if len(pts) != 2 {
		t.Fatalf("points = %d, want 2", len(pts))
	}
}

func TestAttachResultsRequiresFrozen(t *testing.T) {
	p := &model.Plan{ID: "p", Status: model.PlanBuilding}
	_, err := AttachResults(p, []model.PlanResult{
		{PlanID: "p", VariantID: "v1", FoldScale: 1, Expectation: 0.7},
		{PlanID: "p", VariantID: "v2", FoldScale: 3, Expectation: 0.5},
	})
	if err == nil {
		t.Fatal("attaching to building plan should fail")
	}
}

func TestAttachResultsRequiresTwoScales(t *testing.T) {
	p := &model.Plan{ID: "p", Status: model.PlanFrozen}
	_, err := AttachResults(p, []model.PlanResult{
		{PlanID: "p", VariantID: "v1", FoldScale: 1, Expectation: 0.7},
	})
	if err == nil {
		t.Fatal("single scale should fail")
	}
}
