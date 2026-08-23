package strategy

import (
	"testing"

	"task180-quantnoise/internal/device"
	"task180-quantnoise/internal/model"
)

func TestValidateOK(t *testing.T) {
	err := Validate(Input{
		DeviceID: "d", CircuitID: "c", FoldScales: []int{1, 3}, Basis: "Z", ShotBudget: 100,
	})
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
}

func TestValidateRequiresDevice(t *testing.T) {
	if err := Validate(Input{CircuitID: "c", FoldScales: []int{1}, ShotBudget: 100}); err == nil {
		t.Fatal("missing device should fail")
	}
}

func TestValidateRequiresScales(t *testing.T) {
	if err := Validate(Input{DeviceID: "d", CircuitID: "c", ShotBudget: 100}); err == nil {
		t.Fatal("missing fold scales should fail")
	}
}

func TestValidateRejectsEvenScale(t *testing.T) {
	if err := Validate(Input{DeviceID: "d", CircuitID: "c", FoldScales: []int{2}, ShotBudget: 100}); err == nil {
		t.Fatal("even scale should fail")
	}
}

func TestValidateRejectsBadBasis(t *testing.T) {
	if err := Validate(Input{DeviceID: "d", CircuitID: "c", FoldScales: []int{1}, Basis: "W", ShotBudget: 100}); err == nil {
		t.Fatal("bad basis should fail")
	}
}

func TestValidateRejectsNonPositiveBudget(t *testing.T) {
	if err := Validate(Input{DeviceID: "d", CircuitID: "c", FoldScales: []int{1}, ShotBudget: 0}); err == nil {
		t.Fatal("zero budget should fail")
	}
}

func TestCheckDuplicateScales(t *testing.T) {
	if err := CheckDuplicateScales([]int{1, 1}); err == nil {
		t.Fatal("duplicate scales should fail")
	}
	if err := CheckDuplicateScales([]int{1, 3}); err != nil {
		t.Fatalf("unique scales should pass: %v", err)
	}
}

func TestExpandVariants(t *testing.T) {
	st := &model.Strategy{
		ID: "strat-1", FoldScales: []int{1, 3, 5}, Basis: "Z",
	}
	variants, err := ExpandVariants(st, 10)
	if err != nil {
		t.Fatalf("expand: %v", err)
	}
	if len(variants) != 3 {
		t.Fatalf("variants = %d, want 3", len(variants))
	}
	if variants[0].Depth != 10 || variants[1].Depth != 30 || variants[2].Depth != 50 {
		t.Fatalf("depths = %d,%d,%d, want 10,30,50", variants[0].Depth, variants[1].Depth, variants[2].Depth)
	}
	if !variants[0].Feasible {
		t.Fatal("fresh variants should be feasible")
	}
}

func TestExpandVariantsRejectsDuplicate(t *testing.T) {
	st := &model.Strategy{ID: "s", FoldScales: []int{1, 1}}
	if _, err := ExpandVariants(st, 10); err == nil {
		t.Fatal("duplicate scales should fail")
	}
}

func TestValidateAgainstAllGood(t *testing.T) {
	st := &model.Strategy{DeviceID: "d", FoldScales: []int{1, 3}, Basis: "Z", ShotBudget: 100}
	caps := device.Capability{
		Gates: []model.DeviceGate{
			{Gate: "H", SingleQ: true},
			{Gate: "MEASURE", Basis: "Z", SingleQ: true},
		},
		NoiseDeclared: true,
		MaxShots:      500,
	}
	gates := []model.Gate{
		{Name: "H", Qubits: []int{0}},
		{Name: "MEASURE", Qubits: []int{0}, Basis: "Z"},
	}
	res := ValidateAgainst(st, caps, gates)
	if !res.OK {
		t.Fatalf("should pass: %+v", res)
	}
}

func TestValidateAgainstGateConflict(t *testing.T) {
	st := &model.Strategy{DeviceID: "d", FoldScales: []int{1, 3}, Basis: "Z", ShotBudget: 100}
	caps := device.Capability{
		Gates:         []model.DeviceGate{{Gate: "MEASURE", Basis: "Z", SingleQ: true}},
		NoiseDeclared: true,
		MaxShots:      500,
	}
	gates := []model.Gate{
		{Name: "H", Qubits: []int{0}},
		{Name: "MEASURE", Qubits: []int{0}, Basis: "Z"},
	}
	res := ValidateAgainst(st, caps, gates)
	if res.OK || len(res.GateConflicts) != 1 {
		t.Fatalf("should fail with gate conflict: %+v", res)
	}
}

func TestValidateAgainstBasisUnreachable(t *testing.T) {
	st := &model.Strategy{DeviceID: "d", FoldScales: []int{1, 3}, Basis: "Y", ShotBudget: 100}
	caps := device.Capability{
		Gates: []model.DeviceGate{
			{Gate: "H", SingleQ: true},
			{Gate: "MEASURE", Basis: "Z", SingleQ: true},
		},
		NoiseDeclared: true,
		MaxShots:      500,
	}
	gates := []model.Gate{
		{Name: "H", Qubits: []int{0}},
		{Name: "MEASURE", Qubits: []int{0}, Basis: "Y"},
	}
	res := ValidateAgainst(st, caps, gates)
	if res.OK || res.BasisOK {
		t.Fatalf("basis Y should be unreachable: %+v", res)
	}
}

func TestValidateAgainstBudgetExceeded(t *testing.T) {
	st := &model.Strategy{DeviceID: "d", FoldScales: []int{1, 3}, Basis: "Z", ShotBudget: 900}
	caps := device.Capability{
		Gates: []model.DeviceGate{
			{Gate: "H", SingleQ: true},
			{Gate: "MEASURE", Basis: "Z", SingleQ: true},
		},
		NoiseDeclared: true,
		MaxShots:      500,
	}
	gates := []model.Gate{
		{Name: "H", Qubits: []int{0}},
		{Name: "MEASURE", Qubits: []int{0}, Basis: "Z"},
	}
	res := ValidateAgainst(st, caps, gates)
	if res.OK || res.BudgetOK {
		t.Fatalf("budget over max should fail: %+v", res)
	}
}
