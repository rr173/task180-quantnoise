package evidence

import (
	"math"
	"testing"

	"task180-quantnoise/internal/device"
	"task180-quantnoise/internal/model"
)

func TestCheckApplicabilityOK(t *testing.T) {
	a := CheckApplicability([]int{1, 3}, true, true)
	if !a.Applicable {
		t.Fatalf("should be applicable: %+v", a)
	}
}

func TestCheckApplicabilityTooFewPoints(t *testing.T) {
	a := CheckApplicability([]int{1}, true, true)
	if a.Applicable {
		t.Fatal("single point should not be applicable")
	}
}

func TestCheckApplicabilityDuplicateScales(t *testing.T) {
	a := CheckApplicability([]int{1, 1}, true, true)
	if a.Applicable {
		t.Fatal("duplicate scales are one point")
	}
}

func TestCheckApplicabilityNoNoise(t *testing.T) {
	a := CheckApplicability([]int{1, 3}, false, true)
	if a.Applicable {
		t.Fatal("missing noise model should block")
	}
}

func TestCheckApplicabilityBasisUnsupported(t *testing.T) {
	a := CheckApplicability([]int{1, 3}, true, false)
	if a.Applicable {
		t.Fatal("unsupported basis should block")
	}
}

func TestLinearExtrapolation(t *testing.T) {
	// 构造 y = 0.8 - 0.1x → E(0) = 0.8
	points := []model.ExtrapolationPoint{
		{FoldScale: 1, Expectation: 0.7},
		{FoldScale: 3, Expectation: 0.5},
	}
	res, err := Extrapolate(points, MethodLinear)
	if err != nil {
		t.Fatalf("extrapolate: %v", err)
	}
	if math.Abs(res.Extrapolated-0.8) > 1e-9 {
		t.Fatalf("extrapolated = %v, want 0.8", res.Extrapolated)
	}
	if math.Abs(res.Slope+0.1) > 1e-9 {
		t.Fatalf("slope = %v, want -0.1", res.Slope)
	}
	if res.R2 < 0.999 {
		t.Fatalf("perfect fit should have R2≈1, got %v", res.R2)
	}
}

func TestExtrapolateTooFewPoints(t *testing.T) {
	_, err := Extrapolate([]model.ExtrapolationPoint{{FoldScale: 1, Expectation: 0.7}}, MethodLinear)
	if err == nil {
		t.Fatal("single point should fail")
	}
}

func TestExponentialExtrapolation(t *testing.T) {
	// y = exp(-0.1λ) → E(0) = 1
	points := []model.ExtrapolationPoint{
		{FoldScale: 1, Expectation: math.Exp(-0.1)},
		{FoldScale: 2, Expectation: math.Exp(-0.2)},
	}
	res, err := Extrapolate(points, MethodExponential)
	if err != nil {
		t.Fatalf("extrapolate: %v", err)
	}
	if math.Abs(res.Extrapolated-1.0) > 1e-6 {
		t.Fatalf("extrapolated = %v, want 1.0", res.Extrapolated)
	}
}

func TestExponentialRejectsNonPositive(t *testing.T) {
	_, err := Extrapolate([]model.ExtrapolationPoint{
		{FoldScale: 1, Expectation: 0.5},
		{FoldScale: 3, Expectation: -0.1},
	}, MethodExponential)
	if err == nil {
		t.Fatal("non-positive expectation should fail exponential fit")
	}
}

func TestSimulateExpectationNoNoise(t *testing.T) {
	m := device.DepolarizingModel{Rate: 0}
	// rate=0 → 信号=1 → 期望不变
	got := SimulateExpectation(0.8, m, 10, 1)
	if math.Abs(got-0.8) > 1e-9 {
		t.Fatalf("got %v, want 0.8", got)
	}
}

func TestSimulateExpectationDegrades(t *testing.T) {
	m := device.DepolarizingModel{Rate: 0.05}
	base := SimulateExpectation(0.8, m, 10, 1)
	folded := SimulateExpectation(0.8, m, 10, 3)
	if folded >= base {
		t.Fatalf("更深折叠应更接近 0.5 无偏（期望更低），base=%v folded=%v", base, folded)
	}
	if !(folded > 0.5 && folded < 0.8) {
		t.Fatalf("折叠期望应在 [0.5, 0.8] 内，got %v", folded)
	}
}

func TestBuildPointsFromResults(t *testing.T) {
	results := []model.PlanResult{
		{PlanID: "p", VariantID: "v1", FoldScale: 1, Expectation: 0.7},
		{PlanID: "p", VariantID: "v2", FoldScale: 3, Expectation: 0.5},
	}
	pts, err := BuildPointsFromResults(results)
	if err != nil {
		t.Fatalf("build points: %v", err)
	}
	if len(pts) != 2 {
		t.Fatalf("points = %d, want 2", len(pts))
	}
}

func TestBuildPointsFromResultsAscendingOrder(t *testing.T) {
	// 乱序、重复尺度输入下，外推点仍须按 fold scale 升序稳定输出。
	results := []model.PlanResult{
		{PlanID: "p", VariantID: "v5", FoldScale: 5, Expectation: 0.3},
		{PlanID: "p", VariantID: "v1a", FoldScale: 1, Expectation: 0.7},
		{PlanID: "p", VariantID: "v1b", FoldScale: 1, Expectation: 0.5},
		{PlanID: "p", VariantID: "v3", FoldScale: 3, Expectation: 0.5},
	}
	pts, err := BuildPointsFromResults(results)
	if err != nil {
		t.Fatalf("build points: %v", err)
	}
	want := []int{1, 3, 5}
	if len(pts) != len(want) {
		t.Fatalf("points = %v, want %v", pts, want)
	}
	for i, p := range pts {
		if p.FoldScale != want[i] {
			t.Fatalf("points[%d].FoldScale = %d, want %d (pts=%v)", i, p.FoldScale, want[i], pts)
		}
	}
	// 尺度 1 两次测量取平均：(0.7+0.5)/2 = 0.6
	if math.Abs(pts[0].Expectation-0.6) > 1e-9 {
		t.Fatalf("expectation = %v, want 0.6", pts[0].Expectation)
	}
}

func TestBuildPointsFromResultsTooFew(t *testing.T) {
	_, err := BuildPointsFromResults([]model.PlanResult{
		{PlanID: "p", VariantID: "v1", FoldScale: 1, Expectation: 0.7},
	})
	if err == nil {
		t.Fatal("single scale should fail")
	}
}

func TestAssembleEvidence(t *testing.T) {
	points := []model.ExtrapolationPoint{
		{FoldScale: 1, Expectation: 0.7},
		{FoldScale: 3, Expectation: 0.5},
	}
	ev, err := AssembleEvidence("plan-1", points, MethodLinear)
	if err != nil {
		t.Fatalf("assemble: %v", err)
	}
	if ev.PlanID != "plan-1" || ev.Method != "linear" {
		t.Fatalf("evidence = %+v", ev)
	}
}
