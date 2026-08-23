// Package budget 负责 shot 预算的分配策略与可行性判定。
package budget

import (
	"fmt"
	"math"

	"task180-quantnoise/internal/model"
)

// Policy 定义预算分配策略。
type Policy string

const (
	// PolicyEqual 等分：总预算均匀分给每个变体。
	PolicyEqual Policy = "equal"
	// PolicyDepthWeighted 按深度加权：浅电路（低噪声）分得更多 shot，
	// 因为浅层变体信噪比更高，是 ZNE 实践中的常见选择。
	PolicyDepthWeighted Policy = "depth_weighted"
)

// Allocation 是一次分配运算的输入与输出。
type Allocation struct {
	Policy    Policy
	Budget    int64
	Variants  []model.Variant
	MaxShots  int64
	Allocated []model.BudgetAllocation
}

// ValidatePolicy 校验策略名合法。
func ValidatePolicy(p Policy) error {
	switch p {
	case PolicyEqual, PolicyDepthWeighted:
		return nil
	}
	return fmt.Errorf("%w: unknown budget policy %q", model.ErrInvalidInput, p)
}

// Allocate 执行 shot 分配。
//
// 规则：
//   - 总预算必须 ≤ 设备 MaxShots，否则返回 ErrBudgetExceeded；
//   - 每个变体至少分配 1 shot（数量不足时按可分配上限处理并报预算超限）；
//   - equal 策略按余数顺序把零头分给前几个变体；
//   - depth_weighted 策略按 1/depth 权重分配，避免浮点误差用整数向下取整后补零头。
func Allocate(in Allocation) ([]model.BudgetAllocation, error) {
	if err := ValidatePolicy(in.Policy); err != nil {
		return nil, err
	}
	if len(in.Variants) == 0 {
		return nil, fmt.Errorf("%w: no variants to allocate", model.ErrInvalidInput)
	}
	if in.Budget > in.MaxShots {
		return nil, fmt.Errorf("%w: budget %d > device max %d", model.ErrBudgetExceeded, in.Budget, in.MaxShots)
	}
	if in.Budget < int64(len(in.Variants)) {
		return nil, fmt.Errorf("%w: budget %d too small for %d variants", model.ErrBudgetExceeded, in.Budget, len(in.Variants))
	}
	out := make([]model.BudgetAllocation, 0, len(in.Variants))
	switch in.Policy {
	case PolicyEqual:
		out = allocateEqual(in.Budget, in.Variants)
	case PolicyDepthWeighted:
		out = allocateDepthWeighted(in.Budget, in.Variants)
	}
	return out, nil
}

func allocateEqual(budget int64, variants []model.Variant) []model.BudgetAllocation {
	base := budget / int64(len(variants))
	rem := int(budget % int64(len(variants)))
	out := make([]model.BudgetAllocation, 0, len(variants))
	for i, v := range variants {
		shots := base
		if i < rem {
			shots++
		}
		out = append(out, model.BudgetAllocation{VariantID: v.ID, Shots: shots, Weight: float64(shots) / float64(budget)})
	}
	return out
}

func allocateDepthWeighted(budget int64, variants []model.Variant) []model.BudgetAllocation {
	// 权重 = 1/depth；depth 最小为 1，避免除零。
	weights := make([]float64, len(variants))
	var sum float64
	for i, v := range variants {
		d := math.Max(1, float64(v.Depth))
		weights[i] = 1 / d
		sum += weights[i]
	}
	out := make([]model.BudgetAllocation, 0, len(variants))
	var used int64
	for i, v := range variants {
		f := float64(budget) * weights[i] / sum
		shots := int64(math.Floor(f))
		out = append(out, model.BudgetAllocation{VariantID: v.ID, Shots: shots, Weight: weights[i] / sum})
		used += shots
	}
	// 把零头补给前几个变体，保证总和 = budget。
	for i := range out {
		if used >= budget {
			break
		}
		out[i].Shots++
		used++
	}
	return out
}
