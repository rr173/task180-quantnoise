// 噪声模型：设备声明的退极化噪声率，ZNE 外推需要其作为噪声尺度。
package device

import (
	"fmt"
	"math"

	"task180-quantnoise/internal/model"
)

// DepolarizingModel 表示单参数退极化噪声模型。
//
// NoiseRate ∈ [0,1) 表示每次门操作的平均错误概率；
// 折叠尺度越大，累积噪声越大，期望值向无偏方向偏移，
// 外推依据即不同尺度下期望值的变化曲线。
type DepolarizingModel struct {
	DeviceID string
	Rate     float64
}

// ValidateNoiseRate 校验噪声率在合法范围。
func ValidateNoiseRate(rate float64) error {
	if math.IsNaN(rate) || rate < 0 || rate >= 1 {
		return fmt.Errorf("%w: noise rate must be in [0,1)", model.ErrInvalidInput)
	}
	return nil
}

// ExpectedNoise 返回折叠尺度 λ 下按深度线性累积的噪声强度。
//
// 简化模型：单层噪声 = 1 - (1-rate)^depth_per_layer，总噪声随折叠深度
// 指数累积，期望值按 1 - noise 比例衰减。
func (m DepolarizingModel) ExpectedNoise(baseDepth, foldScale int) float64 {
	depth := baseDepth * foldScale
	p := 1 - math.Pow(1-m.Rate, float64(depth))
	return p
}

// ExpectedSignal 返回折叠尺度 λ 下的理想信号衰减因子（0~1）。
func (m DepolarizingModel) ExpectedSignal(baseDepth, foldScale int) float64 {
	return 1 - m.ExpectedNoise(baseDepth, foldScale)
}
