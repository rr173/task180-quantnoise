// 计划编排：把策略与变体组装为可执行计划，并给出可执行/需调整结论。
package plan

import (
	"fmt"

	"task180-quantnoise/internal/model"
)

// BuildInput 是构建计划的入参。
type BuildInput struct {
	StrategyID string `json:"strategy_id"`
	// Actor 记录构建者，供并发合并审计。
	Actor string `json:"actor,omitempty"`
}

// BuildOutcome 是构建计划的结论。
type BuildOutcome struct {
	PlanID       string   `json:"plan_id"`
	StrategyID   string   `json:"strategy_id"`
	Status       string   `json:"status"`
	VariantCount int      `json:"variant_count"`
	Executable   bool     `json:"executable"`
	Reasons      []string `json:"reasons,omitempty"`
}

// DecideExecutable 依据策略资格与变体数判定计划是否可执行。
//
// 可执行 = 策略状态 usable 且存在至少 1 个可行变体；
// 否则为 needs_adjustment，原因按序归并。
func DecideExecutable(strategy *model.Strategy, feasibleVariants int) BuildOutcome {
	out := BuildOutcome{
		StrategyID:   strategy.ID,
		VariantCount: feasibleVariants,
	}
	if strategy.Status != model.StrategyUsable {
		out.Reasons = append(out.Reasons, fmt.Sprintf("strategy status %s != usable", strategy.Status))
	}
	if feasibleVariants < 1 {
		out.Reasons = append(out.Reasons, "no feasible variants")
	}
	if len(out.Reasons) == 0 {
		out.Status = model.PlanExecutable
		out.Executable = true
	} else {
		out.Status = model.PlanNeedsAdjust
		out.Executable = false
	}
	return out
}
