// Package strategy 负责缓解策略的校验与电路变体展开。
package strategy

import (
	"fmt"
	"strings"

	"task180-quantnoise/internal/circuit"
	"task180-quantnoise/internal/model"
)

// Input 是创建策略的入参。
type Input struct {
	DeviceID   string `json:"device_id"`
	CircuitID  string `json:"circuit_id"`
	FoldScales []int  `json:"fold_scales"`
	Basis      string `json:"basis"`
	ShotBudget int64  `json:"shot_budget"`
}

// Validate 校验策略输入的基本合法性（实体存在性由 service 层校验）。
func Validate(in Input) error {
	if strings.TrimSpace(in.DeviceID) == "" {
		return fmt.Errorf("%w: device_id required", model.ErrInvalidInput)
	}
	if strings.TrimSpace(in.CircuitID) == "" {
		return fmt.Errorf("%w: circuit_id required", model.ErrInvalidInput)
	}
	if len(in.FoldScales) == 0 {
		return fmt.Errorf("%w: fold_scales required", model.ErrInvalidInput)
	}
	for _, s := range in.FoldScales {
		if !model.IsOddFoldScale(s) {
			return fmt.Errorf("%w: fold scale %d must be positive odd (1,3,5...)", model.ErrInvalidInput, s)
		}
	}
	if err := CheckDuplicateScales(in.FoldScales); err != nil {
		return err
	}
	if in.Basis != "" && in.Basis != model.BasisZ && in.Basis != model.BasisX && in.Basis != model.BasisY {
		return fmt.Errorf("%w: basis must be Z/X/Y", model.ErrInvalidInput)
	}
	if in.ShotBudget < 1 {
		return fmt.Errorf("%w: shot_budget must be positive", model.ErrInvalidInput)
	}
	return nil
}

// CheckDuplicateScales 检测重复折叠尺度（变体重复 ID 的第一道防线）。
func CheckDuplicateScales(scales []int) error {
	seen := map[int]bool{}
	for _, s := range scales {
		if seen[s] {
			return fmt.Errorf("%w: fold scale %d repeated", model.ErrVariantDuplicate, s)
		}
		seen[s] = true
	}
	return nil
}

// ExpandVariants 依据策略与电路展开变体列表。
//
// 每个折叠尺度生成一个变体；变体深度 = 折叠后深度；测量基底沿用策略基底。
// 变体 ID 由策略 ID + 折叠尺度稳定拼接生成，保证幂等与可寻址。
func ExpandVariants(strategy *model.Strategy, baseDepth int) ([]model.Variant, error) {
	if err := CheckDuplicateScales(strategy.FoldScales); err != nil {
		return nil, err
	}
	variants := make([]model.Variant, 0, len(strategy.FoldScales))
	for _, scale := range circuit.FoldScalesOf(strategy.FoldScales) {
		variants = append(variants, model.Variant{
			ID:         variantID(strategy.ID, scale),
			StrategyID: strategy.ID,
			FoldScale:  scale,
			Depth:      circuit.FoldedDepth(baseDepth, scale),
			Basis:      strategy.Basis,
			Shots:      0,
			Feasible:   true,
		})
	}
	return variants, nil
}

// variantID 稳定生成变体 ID：<strategy>-fold<scale>。
func variantID(strategyID string, scale int) string {
	return fmt.Sprintf("%s-fold%d", strategyID, scale)
}
