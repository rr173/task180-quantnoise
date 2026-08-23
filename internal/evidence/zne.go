// Package evidence 负责零噪声外推（ZNE）的适用性验证与外推计算。
//
// ZNE 原理：在多个折叠尺度 λ=1,3,5... 下测量期望值 E(λ)，
// 噪声随 λ 增大而增大，把 E(λ) 外推到 λ→0（零噪声极限）得到
// 无偏估计。外推依据 = 至少 2 个不同尺度下的测量点。
package evidence

import (
	"fmt"
	"math"

	"task180-quantnoise/internal/model"
)

// ExtrapolationMethod 外推方法。
type ExtrapolationMethod string

const (
	// MethodLinear 线性外推：E(λ) = a·λ + b，零噪声极限 E(0)=b。
	MethodLinear ExtrapolationMethod = "linear"
	// MethodExponential 指数外推：E(λ) = a·exp(b·λ) + c，退化为对数线性拟合。
	MethodExponential ExtrapolationMethod = "exponential"
)

// Applicability 记录 ZNE 外推适用性判定。
type Applicability struct {
	Applicable       bool     `json:"applicable"`
	PointCount       int      `json:"point_count"`
	RequiredPoints   int      `json:"required_points"`
	NoiseDeclared    bool     `json:"noise_declared"`
	BasisSupported   bool     `json:"basis_supported"`
	Reasons          []string `json:"reasons,omitempty"`
	DistinctScales   int      `json:"distinct_scales"`
}

// CheckApplicability 判定给定条件下 ZNE 是否可用。
//
// 条件：
//   - 外推点（不同折叠尺度数）≥ 2；
//   - 设备已声明噪声模型（需要噪声尺度）；
//   - 测量基底被设备支持。
func CheckApplicability(scales []int, noiseDeclared, basisSupported bool) Applicability {
	a := Applicability{
		RequiredPoints: 2,
		PointCount:     len(scales),
		NoiseDeclared:  noiseDeclared,
		BasisSupported: basisSupported,
	}
	distinct := map[int]bool{}
	for _, s := range scales {
		distinct[s] = true
	}
	a.DistinctScales = len(distinct)
	if a.DistinctScales < a.RequiredPoints {
		a.Reasons = append(a.Reasons, fmt.Sprintf("extrapolation needs >= %d distinct fold scales, got %d", a.RequiredPoints, a.DistinctScales))
	}
	if !noiseDeclared {
		a.Reasons = append(a.Reasons, "device noise model not declared")
	}
	if !basisSupported {
		a.Reasons = append(a.Reasons, "measurement basis unsupported")
	}
	a.Applicable = len(a.Reasons) == 0
	return a
}

// ExtrapolateResult 是一次外推计算的输出。
type ExtrapolateResult struct {
	Method       ExtrapolationMethod `json:"method"`
	Points       []model.ExtrapolationPoint `json:"points"`
	Extrapolated float64             `json:"extrapolated"`
	R2           float64             `json:"r2"`
	Slope        float64             `json:"slope,omitempty"`
	Intercept    float64             `json:"intercept,omitempty"`
}

// Extrapolate 依据测量点执行外推。
//
// linear：最小二乘直线 E(λ)=aλ+b，E(0)=b。
// exponential：对 E>0 的点做 ln 线性化后线性外推（返回的 Extrapolated 为 exp(b')）。
func Extrapolate(points []model.ExtrapolationPoint, method ExtrapolationMethod) (*ExtrapolateResult, error) {
	if len(points) < 2 {
		return nil, fmt.Errorf("%w: need >= 2 points, got %d", model.ErrExtrapolation, len(points))
	}
	switch method {
	case MethodLinear:
		return linearFit(points)
	case MethodExponential:
		return exponentialFit(points)
	}
	return nil, fmt.Errorf("%w: unknown method %q", model.ErrExtrapolation, method)
}

func linearFit(points []model.ExtrapolationPoint) (*ExtrapolateResult, error) {
	n := float64(len(points))
	var sx, sy, sxx, sxy float64
	for _, p := range points {
		x := float64(p.FoldScale)
		y := p.Expectation
		sx += x
		sy += y
		sxx += x * x
		sxy += x * y
	}
	denom := n*sxx - sx*sx
	if math.Abs(denom) < 1e-12 {
		return nil, fmt.Errorf("%w: degenerate points (all same scale)", model.ErrExtrapolation)
	}
	slope := (n*sxy - sx*sy) / denom
	intercept := (sy - slope*sx) / n
	r2 := rSquared(points, slope, intercept)
	return &ExtrapolateResult{
		Method:       MethodLinear,
		Points:       points,
		Extrapolated: intercept,
		R2:           r2,
		Slope:        slope,
		Intercept:    intercept,
	}, nil
}

func exponentialFit(points []model.ExtrapolationPoint) (*ExtrapolateResult, error) {
	logPoints := make([]model.ExtrapolationPoint, 0, len(points))
	for _, p := range points {
		if p.Expectation <= 0 {
			return nil, fmt.Errorf("%w: exponential fit needs positive expectations", model.ErrExtrapolation)
		}
		logPoints = append(logPoints, model.ExtrapolationPoint{
			FoldScale:   p.FoldScale,
			Expectation: math.Log(p.Expectation),
		})
	}
	lin, err := linearFit(logPoints)
	if err != nil {
		return nil, err
	}
	extrapolated := math.Exp(lin.Intercept)
	return &ExtrapolateResult{
		Method:       MethodExponential,
		Points:       points,
		Extrapolated: extrapolated,
		R2:           lin.R2,
		Slope:        lin.Slope,
		Intercept:    extrapolated,
	}, nil
}

func rSquared(points []model.ExtrapolationPoint, slope, intercept float64) float64 {
	var mean float64
	for _, p := range points {
		mean += p.Expectation
	}
	mean /= float64(len(points))
	var ssTot, ssRes float64
	for _, p := range points {
		ssTot += (p.Expectation - mean) * (p.Expectation - mean)
		pred := slope*float64(p.FoldScale) + intercept
		ssRes += (p.Expectation - pred) * (p.Expectation - pred)
	}
	if ssTot < 1e-15 {
		return 1
	}
	return 1 - ssRes/ssTot
}
