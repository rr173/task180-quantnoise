// 预算可行性判定：与预算分配正交的策略级检查。
package budget

// Feasibility 记录预算层面的可行性结论。
type Feasibility struct {
	Feasible       bool   `json:"feasible"`
	TotalBudget    int64  `json:"total_budget"`
	DeviceMaxShots int64  `json:"device_max_shots"`
	VariantCount   int    `json:"variant_count"`
	Reason         string `json:"reason,omitempty"`
}

// CheckFeasible 判断策略预算在设备上限内且足够覆盖变体数。
func CheckFeasible(budget, deviceMax int64, variantCount int) Feasibility {
	f := Feasibility{
		TotalBudget:    budget,
		DeviceMaxShots: deviceMax,
		VariantCount:   variantCount,
	}
	if variantCount == 0 {
		f.Feasible = false
		f.Reason = "no variants"
		return f
	}
	if budget > deviceMax {
		f.Feasible = false
		f.Reason = "total shot budget exceeds device max"
		return f
	}
	if budget+1 < int64(variantCount) {
		f.Feasible = false
		f.Reason = "budget too small: at least 1 shot per variant required"
		return f
	}
	f.Feasible = true
	return f
}

// PerVariantBase 返回等分基准值（向下取整），供界面展示。
func PerVariantBase(budget int64, variantCount int) int64 {
	if variantCount <= 0 {
		return 0
	}
	return budget / int64(variantCount)
}

// IsBudgetSufficient 便捷断言：预算是否覆盖所有变体且不超设备上限。
func IsBudgetSufficient(budget, deviceMax int64, variantCount int) bool {
	return budget >= int64(variantCount) && budget <= deviceMax
}
