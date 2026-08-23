// 外推证据的生成辅助：把变体测量结果组装为外推点，并模拟 ZNE 证据。
package evidence

import (
	"fmt"
	"sort"

	"task180-quantnoise/internal/device"
	"task180-quantnoise/internal/model"
)

// BuildPointsFromResults 把计划结果按折叠尺度组装为外推点。
//
// 每个结果对应一个变体；同一尺度多次测量取平均。
func BuildPointsFromResults(results []model.PlanResult) ([]model.ExtrapolationPoint, error) {
	sum := map[int]float64{}
	cnt := map[int]int{}
	for _, r := range results {
		sum[r.FoldScale] += r.Expectation
		cnt[r.FoldScale]++
	}
	var points []model.ExtrapolationPoint
	for scale, s := range sum {
		points = append(points, model.ExtrapolationPoint{
			FoldScale:   scale,
			Expectation: s / float64(cnt[scale]),
		})
	}
	// 外推点按 fold scale 升序稳定输出，与 plan.pointsFromResults 保持一致。
	sort.Slice(points, func(i, j int) bool { return points[i].FoldScale < points[j].FoldScale })
	if len(points) < 2 {
		return nil, fmt.Errorf("%w: need results from >= 2 distinct fold scales", model.ErrExtrapolation)
	}
	return points, nil
}

// SimulateExpectation 按设备噪声模型模拟某变体的一次测量期望值。
//
// 理想期望 expIdeal 由测量结果直接提供；噪声下测得值 =
// expIdeal × ExpectedSignal(depth, scale) + 0.5 × (1 - ExpectedSignal)，
// 即随折叠深度增加向无偏期望 0.5 漂移（标准 ZNE 噪声模型）。
// 该模拟仅用于 smoke-test 与演示，真实测量由外部实验设备回填。
func SimulateExpectation(expIdeal float64, m device.DepolarizingModel, baseDepth, foldScale int) float64 {
	signal := m.ExpectedSignal(baseDepth, foldScale)
	return expIdeal*signal + 0.5*(1-signal)
}

// AssembleEvidence 生成一份 ZNE 外推证据并落库。
func AssembleEvidence(planID string, points []model.ExtrapolationPoint, method ExtrapolationMethod) (*model.Evidence, error) {
	res, err := Extrapolate(points, method)
	if err != nil {
		return nil, err
	}
	return &model.Evidence{
		PlanID:       planID,
		Method:       string(res.Method),
		Points:       res.Points,
		Extrapolated: res.Extrapolated,
		R2:           res.R2,
	}, nil
}
