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
		FrozenAt: time.Now().UTC(),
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
}

func TestFreeze(t *testing.T) {
	p := &model.Plan{ID: "p", Status: model.PlanExecutable}
	snap := Snapshot{PlanID: "p", FoldScales: []int{1, 3}}
	if err := Freeze(p, snap); err != nil {
		t.Fatalf("freeze: %v", err)
	}
	if p.Status != model.PlanFrozen || p.FrozenAt == nil || p.Snapshot == "" {
		t.Fatalf("plan not frozen: %+v", p)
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

func TestAttachResultsPointsAscendingOrder(t *testing.T) {
	// 乱序、重复尺度输入下，外推点须按 fold scale 升序稳定输出；
	// 该顺序随证据落库并在重启读取后保持一致。
	p := &model.Plan{ID: "p", Status: model.PlanFrozen}
	results := []model.PlanResult{
		{PlanID: "p", VariantID: "v5", FoldScale: 5, Expectation: 0.3},
		{PlanID: "p", VariantID: "v1a", FoldScale: 1, Expectation: 0.7},
		{PlanID: "p", VariantID: "v1b", FoldScale: 1, Expectation: 0.5},
		{PlanID: "p", VariantID: "v3", FoldScale: 3, Expectation: 0.5},
	}
	pts, err := AttachResults(p, results)
	if err != nil {
		t.Fatalf("attach: %v", err)
	}
	want := []int{1, 3, 5}
	if len(pts) != len(want) {
		t.Fatalf("points = %v, want len %d", pts, len(want))
	}
	for i, pt := range pts {
		if pt.FoldScale != want[i] {
			t.Fatalf("pts[%d].FoldScale = %d, want %d (pts=%v)", i, pt.FoldScale, want[i], pts)
		}
	}
}

func TestSnapshotFreezeFoldScalesAscending(t *testing.T) {
	// 冻结快照固化的 fold_scales 须为升序规范表示，
	// 重启后 ParseSnapshot 读取仍保持升序与一致。
	p := &model.Plan{ID: "p", Status: model.PlanExecutable}
	snap := Snapshot{PlanID: "p", FoldScales: []int{5, 3, 1}}
	if err := Freeze(p, snap); err != nil {
		t.Fatalf("freeze: %v", err)
	}
	parsed, err := ParseSnapshot(p.Snapshot)
	if err != nil {
		t.Fatalf("parse snapshot: %v", err)
	}
	want := []int{1, 3, 5}
	if len(parsed.FoldScales) != len(want) {
		t.Fatalf("fold scales = %v, want %v", parsed.FoldScales, want)
	}
	for i, s := range parsed.FoldScales {
		if s != want[i] {
			t.Fatalf("parsed.FoldScales = %v, want %v", parsed.FoldScales, want)
		}
	}
}
