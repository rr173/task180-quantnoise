package plan_test

import (
	"strings"
	"testing"
	"task180-quantnoise/internal/plan"
)

func TestBug10_FrozenSnapshotContainsNoiseRate(t *testing.T) {
	raw, err := plan.SnapshotJSON(plan.Snapshot{PlanID: "p", StrategyID: "s", DeviceID: "d", CircuitID: "c", DeviceName: "qpu", FoldScales: []int{1, 3}, Basis: "Z", ShotBudget: 100, ExtrapolationOK: true})
	if err != nil { t.Fatal(err) }
	if !strings.Contains(raw, "noise_rate") { t.Fatalf("frozen snapshot omitted device noise rate: %s", raw) }
}
