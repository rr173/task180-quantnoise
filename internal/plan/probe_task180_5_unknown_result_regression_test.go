package plan_test

import (
	"testing"

	"task180-quantnoise/internal/model"
	"task180-quantnoise/internal/plan"
)

func TestBug05_AttachResultsRejectsUnknownVariant(t *testing.T) {
	p := &model.Plan{ID: "p", Status: model.PlanFrozen}
	_, err := plan.AttachResults(p, []model.PlanResult{{PlanID: "p", VariantID: "", FoldScale: 1, Expectation: 0.7}, {PlanID: "p", VariantID: "known", FoldScale: 3, Expectation: 0.5}})
	if err == nil { t.Fatal("unknown or empty variant was accepted") }
	if p.Status != model.PlanFrozen { t.Fatalf("plan status = %s after rejected results", p.Status) }
}
