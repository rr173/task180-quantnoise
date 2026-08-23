// 计划服务：构建（并发合并）、冻结、结果关联与外推证据。
package service

import (
	"context"
	"fmt"

	"task180-quantnoise/internal/device"
	"task180-quantnoise/internal/evidence"
	"task180-quantnoise/internal/model"
	"task180-quantnoise/internal/plan"
	"task180-quantnoise/internal/store"
)

// PlanService 提供实验计划域操作。
type PlanService struct {
	db  *store.DB
	app *App
}

// BuildInput 构建计划入参。
type BuildInput struct {
	StrategyID string `json:"strategy_id"`
	Actor      string `json:"actor,omitempty"`
}

// Build 构建实验计划。
//
// 取消语义：context 已取消时立即停止后续构建，且不创建或持久化计划。
// 入口与持久化前各设一处取消检查点，捕获请求开始前与构建中途的取消。
//
// 并发合并：对同一策略的并发构建，加进程内互斥锁后先查既有计划，
// 存在则直接复用返回，避免重复创建（需求：并发构建同一计划须合并为一个任务）。
func (s *PlanService) Build(ctx context.Context, in BuildInput) (*model.Plan, error) {
	// 入口取消检查：请求开始前 context 已取消则立即停止，不读取任何数据。
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	st, err := s.db.GetStrategy(in.StrategyID)
	if err != nil {
		return nil, err
	}
	s.db.Lock()
	defer s.db.Unlock()
	if existing, err := s.db.FindPlanByStrategy(in.StrategyID); err == nil {
		return existing, nil
	}
	dev, err := s.db.GetDevice(st.DeviceID)
	if err != nil {
		return nil, err
	}
	c, err := s.db.GetCircuit(st.CircuitID)
	if err != nil {
		return nil, err
	}
	variants, err := s.db.ListVariants(st.ID)
	if err != nil {
		return nil, err
	}
	feasible := 0
	for _, v := range variants {
		if v.Feasible {
			feasible++
		}
	}
	outcome := plan.DecideExecutable(st, feasible)
	// 持久化前取消检查：加载设备/电路/变体期间 context 可能被取消，
	// 此刻立即停止并返回，确保不创建或持久化计划。
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	p := &model.Plan{
		ID:         newID("plan"),
		StrategyID: st.ID,
		DeviceID:   st.DeviceID,
		CircuitID:  st.CircuitID,
		Status:     outcome.Status,
		CreatedAt:  store.NowUTC(),
	}
	// 计划以其最终状态单次原子写入，避免中途取消残留 building 行。
	if err := s.db.CreatePlan(p); err != nil {
		return nil, fmt.Errorf("create plan: %w", err)
	}
	if outcome.Status == model.PlanExecutable && p.Snapshot == "" {
		// 预置快照（冻结时覆盖为最终不可变快照）。
		snap := plan.Snapshot{
			PlanID: p.ID, StrategyID: st.ID, DeviceID: st.DeviceID, CircuitID: c.ID,
			CircuitHash: c.Hash, DeviceName: dev.Name, FoldScales: st.FoldScales,
			Basis: st.Basis, ShotBudget: st.ShotBudget, VariantCount: len(variants),
		}
		if raw, err := plan.SnapshotJSON(snap); err == nil {
			p.Snapshot = raw
		}
	}
	return p, nil
}

// Get 查询计划。
func (s *PlanService) Get(ctx context.Context, id string) (*model.Plan, error) {
	return s.db.GetPlan(id)
}

// List 列出计划。
func (s *PlanService) List(ctx context.Context) ([]*model.Plan, error) {
	return s.db.ListPlans()
}

// Freeze 冻结计划（不可变快照）。
//
// 冻结后计划保持原依据：设备噪声模型更新不影响已冻结计划。
func (s *PlanService) Freeze(ctx context.Context, id string) (*model.Plan, error) {
	p, err := s.db.GetPlan(id)
	if err != nil {
		return nil, err
	}
	st, err := s.db.GetStrategy(p.StrategyID)
	if err != nil {
		return nil, err
	}
	dev, err := s.db.GetDevice(st.DeviceID)
	if err != nil {
		return nil, err
	}
	c, err := s.db.GetCircuit(st.CircuitID)
	if err != nil {
		return nil, err
	}
	variants, err := s.db.ListVariants(st.ID)
	if err != nil {
		return nil, err
	}
	snap := plan.Snapshot{
		PlanID: p.ID, StrategyID: st.ID, DeviceID: st.DeviceID, CircuitID: c.ID,
		CircuitHash: c.Hash, DeviceName: dev.Name, FoldScales: st.FoldScales,
		Basis: st.Basis, ShotBudget: st.ShotBudget, VariantCount: len(variants),
		ExtrapolationOK: len(st.FoldScales) >= 2,
	}
	if err := plan.Freeze(p, snap); err != nil {
		return nil, err
	}
	if err := s.db.UpdatePlanSnapshot(p.ID, p.Snapshot, *p.FrozenAt); err != nil {
		return nil, err
	}
	return p, nil
}

// AttachResults 关联实验结果并生成外推证据。
func (s *PlanService) AttachResults(ctx context.Context, planID string, results []model.PlanResult) (*model.Plan, *model.Evidence, error) {
	p, err := s.db.GetPlan(planID)
	if err != nil {
		return nil, nil, err
	}
	points, err := plan.AttachResults(p, results)
	if err != nil {
		return nil, nil, err
	}
	if err := s.db.UpdatePlanStatus(planID, model.PlanResultsAttached); err != nil {
		return nil, nil, err
	}
	p.Status = model.PlanResultsAttached
	ev, err := evidence.AssembleEvidence(planID, points, evidence.MethodLinear)
	if err != nil {
		return nil, nil, err
	}
	if err := s.db.SaveEvidence(ev); err != nil {
		return nil, nil, err
	}
	return p, ev, nil
}

// Evidence 查询计划外推证据。
func (s *PlanService) Evidence(ctx context.Context, planID string) (*model.Evidence, error) {
	return s.db.GetEvidence(planID)
}

// Results 查询计划结果。
func (s *PlanService) Results(ctx context.Context, planID string) ([]model.PlanResult, error) {
	return s.db.ListPlanResults(planID)
}

// CapabilityOf 返回策略关联设备的噪声模型（供模拟期望值）。
func (s *PlanService) CapabilityOf(ctx context.Context, strategyID string) (device.DepolarizingModel, int, error) {
	st, err := s.db.GetStrategy(strategyID)
	if err != nil {
		return device.DepolarizingModel{}, 0, err
	}
	dev, err := s.db.GetDevice(st.DeviceID)
	if err != nil {
		return device.DepolarizingModel{}, 0, err
	}
	c, err := s.db.GetCircuit(st.CircuitID)
	if err != nil {
		return device.DepolarizingModel{}, 0, err
	}
	return device.DepolarizingModel{DeviceID: dev.ID, Rate: dev.NoiseRate}, c.Depth, nil
}
