// 计划冻结与结果关联：冻结后计划不可变，结果附着外推证据。
package plan

import (
	"fmt"
	"sort"
	"time"

	"task180-quantnoise/internal/circuit"
	"task180-quantnoise/internal/model"
)

// Freeze 冻结计划：生成不可变快照。
//
// 前置条件：计划状态为 executable；冻结后状态 frozen，
// 快照写入计划记录，后续任何设备/电路更新不改变快照内容。
//
// 快照中的 fold_scales 在此处规范化为升序去重合法值，使冻结产物
// 不依赖上游传入顺序；冻结后重启读取仍保持一致。
func Freeze(p *model.Plan, snap Snapshot) error {
	if p.Status != model.PlanExecutable {
		return fmt.Errorf("%w: plan %s is %s, need executable", model.ErrInvalidState, p.ID, p.Status)
	}
	if p.FrozenAt != nil {
		return fmt.Errorf("%w: plan %s already frozen", model.ErrPlanFrozen, p.ID)
	}
	snap = normalizeSnapshotScales(snap)
	raw, err := SnapshotJSON(snap)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	p.Snapshot = raw
	p.Status = model.PlanFrozen
	p.FrozenAt = &now
	return nil
}

// normalizeSnapshotScales 把快照的 fold_scales 规范为升序去重合法值。
func normalizeSnapshotScales(snap Snapshot) Snapshot {
	snap.FoldScales = circuit.FoldScalesOf(snap.FoldScales)
	return snap
}

// AttachResults 关联实验结果并生成外推证据。
//
// 前置条件：计划已冻结；每个结果对应一个变体；折叠尺度去重后 ≥2
// 才可生成证据。证据附着到计划记录（evidence 由 service 层落库）。
func AttachResults(p *model.Plan, results []model.PlanResult) ([]model.ExtrapolationPoint, error) {
	if p.Status != model.PlanFrozen && p.Status != model.PlanResultsAttached {
		return nil, fmt.Errorf("%w: plan %s is %s, need frozen", model.ErrInvalidState, p.ID, p.Status)
	}
	if len(results) == 0 {
		return nil, fmt.Errorf("%w: no results to attach", model.ErrInvalidInput)
	}
	// 尺度去重统计。
	scales := map[int]bool{}
	for _, r := range results {
		if r.FoldScale <= 0 {
			return nil, fmt.Errorf("%w: invalid fold scale %d in result", model.ErrInvalidInput, r.FoldScale)
		}
		scales[r.FoldScale] = true
	}
	if len(scales) < 2 {
		return nil, fmt.Errorf("%w: results must cover >= 2 distinct fold scales", model.ErrExtrapolation)
	}
	p.Status = model.PlanResultsAttached
	return pointsFromResults(results), nil
}

func pointsFromResults(results []model.PlanResult) []model.ExtrapolationPoint {
	sum := map[int]float64{}
	cnt := map[int]int{}
	for _, r := range results {
		sum[r.FoldScale] += r.Expectation
		cnt[r.FoldScale]++
	}
	var pts []model.ExtrapolationPoint
	for s, v := range sum {
		pts = append(pts, model.ExtrapolationPoint{FoldScale: s, Expectation: v / float64(cnt[s])})
	}
	// 外推点按 fold scale 升序稳定输出；该顺序随证据落库，
	// 冻结后重启读取仍保持一致。
	sort.Slice(pts, func(i, j int) bool { return pts[i].FoldScale < pts[j].FoldScale })
	return pts
}
