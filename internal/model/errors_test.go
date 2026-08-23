package model

import "testing"

func TestDeviceTransitions(t *testing.T) {
	cases := []struct {
		from, to string
		ok       bool
	}{
		{DeviceDraft, DeviceAvailable, true},
		{DeviceDraft, DeviceRetired, true},
		{DeviceAvailable, DeviceRestricted, true},
		{DeviceAvailable, DeviceRetired, true},
		{DeviceRestricted, DeviceAvailable, true},
		{DeviceRestricted, DeviceRetired, true},
		{DeviceRetired, DeviceAvailable, false},
		{DeviceRetired, DeviceDraft, false},
		{DeviceDraft, "bogus", false},
	}
	for _, c := range cases {
		err := ValidateDeviceTransition(c.from, c.to)
		if (err == nil) != c.ok {
			t.Fatalf("%s -> %s: err=%v, want ok=%v", c.from, c.to, err, c.ok)
		}
	}
}

func TestCircuitTransitions(t *testing.T) {
	cases := []struct {
		from, to string
		ok       bool
	}{
		{CircuitPending, CircuitOrchestratable, true},
		{CircuitPending, CircuitGateConflict, true},
		{CircuitOrchestratable, CircuitArchived, true},
		{CircuitGateConflict, CircuitOrchestratable, true},
		{CircuitArchived, CircuitOrchestratable, false},
		{CircuitArchived, CircuitGateConflict, false},
	}
	for _, c := range cases {
		err := ValidateCircuitTransition(c.from, c.to)
		if (err == nil) != c.ok {
			t.Fatalf("%s -> %s: err=%v, want ok=%v", c.from, c.to, err, c.ok)
		}
	}
}

func TestStrategyTransitions(t *testing.T) {
	cases := []struct {
		from, to string
		ok       bool
	}{
		{StrategyPending, StrategyUsable, true},
		{StrategyPending, StrategyBudgetExceeded, true},
		{StrategyPending, StrategyNotExtrapolatable, true},
		{StrategyUsable, StrategyNotExtrapolatable, true},
		{StrategyBudgetExceeded, StrategyUsable, true},
		{StrategyNotExtrapolatable, StrategyUsable, true},
		{StrategyUsable, StrategyPending, false},
	}
	for _, c := range cases {
		err := ValidateStrategyTransition(c.from, c.to)
		if (err == nil) != c.ok {
			t.Fatalf("%s -> %s: err=%v, want ok=%v", c.from, c.to, err, c.ok)
		}
	}
}

func TestPlanTransitions(t *testing.T) {
	cases := []struct {
		from, to string
		ok       bool
	}{
		{PlanBuilding, PlanExecutable, true},
		{PlanBuilding, PlanNeedsAdjust, true},
		{PlanExecutable, PlanFrozen, true},
		{PlanExecutable, PlanNeedsAdjust, true},
		{PlanNeedsAdjust, PlanExecutable, true},
		{PlanFrozen, PlanResultsAttached, true},
		{PlanResultsAttached, PlanFrozen, false},
		{PlanResultsAttached, PlanBuilding, false},
	}
	for _, c := range cases {
		err := ValidatePlanTransition(c.from, c.to)
		if (err == nil) != c.ok {
			t.Fatalf("%s -> %s: err=%v, want ok=%v", c.from, c.to, err, c.ok)
		}
	}
}

func TestIsOddFoldScale(t *testing.T) {
	for _, ok := range []int{1, 3, 5, 7} {
		if !IsOddFoldScale(ok) {
			t.Fatalf("%d should be odd fold scale", ok)
		}
	}
	for _, bad := range []int{0, 2, 4, -1, -3} {
		if IsOddFoldScale(bad) {
			t.Fatalf("%d should not be odd fold scale", bad)
		}
	}
}
