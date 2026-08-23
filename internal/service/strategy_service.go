// 策略服务：创建、资格校验、变体展开与预算分配。
package service

import (
	"context"
	"fmt"

	"task180-quantnoise/internal/budget"
	"task180-quantnoise/internal/circuit"
	"task180-quantnoise/internal/device"
	"task180-quantnoise/internal/evidence"
	"task180-quantnoise/internal/model"
	"task180-quantnoise/internal/store"
	"task180-quantnoise/internal/strategy"
)

// StrategyService 提供策略域操作。
type StrategyService struct {
	db  *store.DB
	app *App
}

// ValidateInput 创建策略入参。
type ValidateInput struct {
	DeviceID   string `json:"device_id"`
	CircuitID  string `json:"circuit_id"`
	FoldScales []int  `json:"fold_scales"`
	Basis      string `json:"basis"`
	ShotBudget int64  `json:"shot_budget"`
}

// Create 创建策略（初始状态 pending）并展开变体。
func (s *StrategyService) Create(ctx context.Context, in ValidateInput) (*model.Strategy, error) {
	if err := strategy.Validate(strategy.Input{
		DeviceID: in.DeviceID, CircuitID: in.CircuitID,
		FoldScales: in.FoldScales, Basis: in.Basis, ShotBudget: in.ShotBudget,
	}); err != nil {
		return nil, err
	}
	if _, err := s.db.GetDevice(in.DeviceID); err != nil {
		return nil, fmt.Errorf("%w: device %s", model.ErrNotFound, in.DeviceID)
	}
	c, err := s.db.GetCircuit(in.CircuitID)
	if err != nil {
		return nil, err
	}
	st := &model.Strategy{
		ID:         newID("strat"),
		DeviceID:   in.DeviceID,
		CircuitID:  in.CircuitID,
		FoldScales: circuit.FoldScalesOf(in.FoldScales),
		Basis:      in.Basis,
		ShotBudget: in.ShotBudget,
		Status:     model.StrategyPending,
		CreatedAt:  store.NowUTC(),
	}
	if err := s.db.CreateStrategy(st); err != nil {
		return nil, fmt.Errorf("create strategy: %w", err)
	}
	// 展开变体并落库。
	variants, err := strategy.ExpandVariants(st, c.Depth)
	if err != nil {
		return nil, err
	}
	if err := s.db.SaveVariants(st.ID, variants); err != nil {
		return nil, err
	}
	// 同步执行资格校验。
	if _, err := s.validate(ctx, st.ID); err != nil {
		return nil, err
	}
	return s.db.GetStrategy(st.ID)
}

// Get 查询策略。
func (s *StrategyService) Get(ctx context.Context, id string) (*model.Strategy, error) {
	return s.db.GetStrategy(id)
}

// List 列出策略。
func (s *StrategyService) List(ctx context.Context) ([]*model.Strategy, error) {
	return s.db.ListStrategies()
}

// Variants 列出策略变体。
func (s *StrategyService) Variants(ctx context.Context, id string) ([]model.Variant, error) {
	if _, err := s.db.GetStrategy(id); err != nil {
		return nil, err
	}
	return s.db.ListVariants(id)
}

// validate 对策略执行资格校验并回写状态。
func (s *StrategyService) validate(ctx context.Context, id string) (strategy.ValidationResult, error) {
	st, err := s.db.GetStrategy(id)
	if err != nil {
		return strategy.ValidationResult{}, err
	}
	dev, err := s.db.GetDevice(st.DeviceID)
	if err != nil {
		return strategy.ValidationResult{}, err
	}
	gates, err := s.db.ListDeviceGates(st.DeviceID)
	if err != nil {
		return strategy.ValidationResult{}, err
	}
	c, err := s.db.GetCircuit(st.CircuitID)
	if err != nil {
		return strategy.ValidationResult{}, err
	}
	caps := device.Capability{
		DeviceID:      dev.ID,
		Gates:         gates,
		NoiseRate:     dev.NoiseRate,
		NoiseDeclared: dev.NoiseDeclared,
		MaxShots:      dev.MaxShots,
		QubitCount:    dev.QubitCount,
	}
	res := strategy.ValidateAgainst(st, caps, c.Gates)
	var to string
	switch {
	case !res.BudgetOK:
		// 预算超限优先独立判定；其余资格问题归为不可外推。
		to = model.StrategyBudgetExceeded
	case !res.OK:
		to = model.StrategyNotExtrapolatable
	case !res.NoiseOK:
		to = model.StrategyNotExtrapolatable
	case !res.Extrapolation:
		to = model.StrategyNotExtrapolatable
	default:
		to = model.StrategyUsable
	}
	if err := model.ValidateStrategyTransition(st.Status, to); err != nil {
		return res, err
	}
	if err := s.db.UpdateStrategyStatus(id, to); err != nil {
		return res, err
	}
	return res, nil
}

// Validate 触发策略资格校验（幂等，供 API 显式调用）。
func (s *StrategyService) Validate(ctx context.Context, id string) (*model.Strategy, strategy.ValidationResult, error) {
	res, err := s.validate(ctx, id)
	if err != nil {
		return nil, res, err
	}
	st, err := s.db.GetStrategy(id)
	return st, res, err
}

// AllocateShots 为策略变体分配 shot 预算。
func (s *StrategyService) AllocateShots(ctx context.Context, id string, policy budget.Policy) ([]model.BudgetAllocation, error) {
	st, err := s.db.GetStrategy(id)
	if err != nil {
		return nil, err
	}
	dev, err := s.db.GetDevice(st.DeviceID)
	if err != nil {
		return nil, err
	}
	variants, err := s.db.ListVariants(id)
	if err != nil {
		return nil, err
	}
	alloc, err := budget.Allocate(budget.Allocation{
		Policy: policy, Budget: st.ShotBudget, Variants: variants, MaxShots: dev.MaxShots,
	})
	if err != nil {
		return nil, err
	}
	for _, a := range alloc {
		if err := s.db.UpdateVariantShots(a.VariantID, a.Shots); err != nil {
			return nil, err
		}
	}
	return alloc, nil
}

// BudgetFeasibility 返回预算可行性结论。
func (s *StrategyService) BudgetFeasibility(ctx context.Context, id string) (budget.Feasibility, error) {
	st, err := s.db.GetStrategy(id)
	if err != nil {
		return budget.Feasibility{}, err
	}
	dev, err := s.db.GetDevice(st.DeviceID)
	if err != nil {
		return budget.Feasibility{}, err
	}
	variants, err := s.db.ListVariants(id)
	if err != nil {
		return budget.Feasibility{}, err
	}
	return budget.CheckFeasible(st.ShotBudget, dev.MaxShots, len(variants)), nil
}

// ExtrapolationApplicability 返回 ZNE 外推适用性。
func (s *StrategyService) ExtrapolationApplicability(ctx context.Context, id string) (evidence.Applicability, error) {
	st, err := s.db.GetStrategy(id)
	if err != nil {
		return evidence.Applicability{}, err
	}
	dev, err := s.db.GetDevice(st.DeviceID)
	if err != nil {
		return evidence.Applicability{}, err
	}
	gates, err := s.db.ListDeviceGates(st.DeviceID)
	if err != nil {
		return evidence.Applicability{}, err
	}
	appl := evidence.CheckApplicability(st.FoldScales, dev.NoiseDeclared, device.CheckBasisSupported(gates, st.Basis))
	return appl, nil
}
