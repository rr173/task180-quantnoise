package budget

import (
	"testing"

	"task180-quantnoise/internal/model"
)

func variantsWithDepth(depths []int) []model.Variant {
	out := make([]model.Variant, 0, len(depths))
	for i, d := range depths {
		out = append(out, model.Variant{
			ID:        string(rune('a' + i)) + "-v",
			FoldScale: 1 + 2*i,
			Depth:     d,
		})
	}
	return out
}

func TestAllocateEqual(t *testing.T) {
	alloc, err := Allocate(Allocation{
		Policy: PolicyEqual, Budget: 100, Variants: variantsWithDepth([]int{10, 30}), MaxShots: 500,
	})
	if err != nil {
		t.Fatalf("allocate: %v", err)
	}
	if len(alloc) != 2 || alloc[0].Shots != 50 || alloc[1].Shots != 50 {
		t.Fatalf("alloc = %+v, want [50 50]", alloc)
	}
	var total int64
	for _, a := range alloc {
		total += a.Shots
	}
	if total != 100 {
		t.Fatalf("total = %d, want 100", total)
	}
}

func TestAllocateEqualRemainder(t *testing.T) {
	alloc, err := Allocate(Allocation{
		Policy: PolicyEqual, Budget: 101, Variants: variantsWithDepth([]int{10, 30}), MaxShots: 500,
	})
	if err != nil {
		t.Fatalf("allocate: %v", err)
	}
	// 101/2 = 50 余 1 → [51 50]
	if alloc[0].Shots != 51 || alloc[1].Shots != 50 {
		t.Fatalf("alloc = %+v, want [51 50]", alloc)
	}
}

func TestAllocateDepthWeighted(t *testing.T) {
	// 深度 1:3 → 权重 1:1/3 → 150:50
	alloc, err := Allocate(Allocation{
		Policy: PolicyDepthWeighted, Budget: 200, Variants: variantsWithDepth([]int{10, 30}), MaxShots: 1000,
	})
	if err != nil {
		t.Fatalf("allocate: %v", err)
	}
	var total int64
	for _, a := range alloc {
		total += a.Shots
	}
	if total != 200 {
		t.Fatalf("total = %d, want 200", total)
	}
	if alloc[0].Shots <= alloc[1].Shots {
		t.Fatalf("浅变体应分得更多 shot: %+v", alloc)
	}
}

func TestAllocateBudgetExceeded(t *testing.T) {
	_, err := Allocate(Allocation{
		Policy: PolicyEqual, Budget: 600, Variants: variantsWithDepth([]int{10, 30}), MaxShots: 500,
	})
	if err == nil {
		t.Fatal("budget > max should fail")
	}
}

func TestAllocateBudgetTooSmall(t *testing.T) {
	_, err := Allocate(Allocation{
		Policy: PolicyEqual, Budget: 1, Variants: variantsWithDepth([]int{10, 30}), MaxShots: 500,
	})
	if err == nil {
		t.Fatal("budget < variant count should fail")
	}
}

func TestAllocateNoVariants(t *testing.T) {
	_, err := Allocate(Allocation{
		Policy: PolicyEqual, Budget: 100, Variants: nil, MaxShots: 500,
	})
	if err == nil {
		t.Fatal("no variants should fail")
	}
}

func TestAllocateBadPolicy(t *testing.T) {
	_, err := Allocate(Allocation{
		Policy: Policy("bogus"), Budget: 100, Variants: variantsWithDepth([]int{10}), MaxShots: 500,
	})
	if err == nil {
		t.Fatal("bad policy should fail")
	}
}

func TestCheckFeasible(t *testing.T) {
	if f := CheckFeasible(100, 200, 2); !f.Feasible {
		t.Fatalf("should be feasible: %+v", f)
	}
	if f := CheckFeasible(300, 200, 2); f.Feasible {
		t.Fatalf("budget > max should be infeasible")
	}
	if f := CheckFeasible(1, 200, 2); f.Feasible {
		t.Fatalf("budget too small should be infeasible")
	}
	if f := CheckFeasible(100, 200, 0); f.Feasible {
		t.Fatal("no variants should be infeasible")
	}
}

func TestIsBudgetSufficient(t *testing.T) {
	if !IsBudgetSufficient(100, 200, 2) {
		t.Fatal("100 within [2,200] should be sufficient")
	}
	if IsBudgetSufficient(1, 200, 2) {
		t.Fatal("1 < 2 variants should be insufficient")
	}
}
