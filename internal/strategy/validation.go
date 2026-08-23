// 策略资格校验：门集冲突、测量基底可达性、预算与噪声模型。
package strategy

import (
	"fmt"

	"task180-quantnoise/internal/circuit"
	"task180-quantnoise/internal/device"
	"task180-quantnoise/internal/model"
)

// ValidationResult 记录策略校验结论。
type ValidationResult struct {
	OK            bool     `json:"ok"`
	GateConflicts []string `json:"gate_conflicts,omitempty"`
	BasisOK       bool     `json:"basis_ok"`
	BudgetOK      bool     `json:"budget_ok"`
	NoiseOK       bool     `json:"noise_ok"`
	Extrapolation bool     `json:"extrapolation_ok"`
	Reasons       []string `json:"reasons,omitempty"`
}

// ValidateAgainst 对策略做完整资格校验。
//
// 判定口径（与需求一致）：
//   - 电路全部门与测量基底必须被设备支持；
//   - 策略测量基底必须可达（设备声明了该基底）；
//   - 总 shot 预算不得超过设备最大 shot；
//   - 需要噪声尺度时设备必须已声明噪声模型；
//   - 外推点（折叠尺度数量）必须 ≥2 才可零噪声外推。
func ValidateAgainst(strategy *model.Strategy, caps device.Capability, circuitGates []model.Gate) ValidationResult {
	res := ValidationResult{OK: true}
	res.GateConflicts = circuit.CheckGateConflict(circuitGates, caps.Gates)
	if len(res.GateConflicts) > 0 {
		res.OK = false
		res.Reasons = append(res.Reasons, "gate set conflict")
	}
	res.BasisOK = device.CheckBasisSupported(caps.Gates, strategy.Basis)
	if !res.BasisOK {
		res.OK = false
		res.Reasons = append(res.Reasons, fmt.Sprintf("measurement basis %s unreachable", strategy.Basis))
	}
	res.BudgetOK = strategy.ShotBudget <= caps.MaxShots
	if !res.BudgetOK {
		res.OK = false
		res.Reasons = append(res.Reasons, "shot budget exceeds device max")
	}
	res.NoiseOK = caps.NoiseDeclared
	if !res.NoiseOK {
		res.OK = false
		res.Reasons = append(res.Reasons, "device noise model not declared")
	}
	res.Extrapolation = len(strategy.FoldScales) >= 2
	if !res.Extrapolation {
		res.OK = false
		res.Reasons = append(res.Reasons, "extrapolation points < 2")
	}
	return res
}
