// Package device 维护设备能力目录：允许门集、测量基底与噪声模型声明。
package device

import (
	"fmt"
	"sort"
	"strings"

	"task180-quantnoise/internal/model"
)

// Capability 表示设备能力快照。
type Capability struct {
	DeviceID     string
	Gates        []model.DeviceGate
	NoiseRate    float64
	NoiseDeclared bool
	MaxShots     int64
	QubitCount   int
}

// SupportedBases 返回设备声明的全部测量基底。
func SupportedBases(gates []model.DeviceGate) []string {
	set := map[string]bool{}
	for _, dg := range gates {
		if dg.Basis != "" {
			set[dg.Basis] = true
		}
	}
	out := make([]string, 0, len(set))
	for b := range set {
		out = append(out, b)
	}
	sort.Strings(out)
	return out
}

// CheckBasisSupported 检查设备是否支持指定测量基底。
func CheckBasisSupported(gates []model.DeviceGate, basis string) bool {
	if basis == "" {
		return true // 空基底视为无需特定基底
	}
	for _, dg := range gates {
		if strings.EqualFold(dg.Basis, basis) {
			return true
		}
	}
	return false
}

// ValidateDeviceInput 校验设备登记输入。
func ValidateDeviceInput(name string, qubits int, maxShots int64) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("%w: device name required", model.ErrInvalidInput)
	}
	if qubits < 1 {
		return fmt.Errorf("%w: qubit count must be positive", model.ErrInvalidInput)
	}
	if maxShots < 1 {
		return fmt.Errorf("%w: max shots must be positive", model.ErrInvalidInput)
	}
	return nil
}

// ValidateGateInput 校验设备门集登记输入。
func ValidateGateInput(gate string, basis string, singleQ, twoQ bool) error {
	if strings.TrimSpace(gate) == "" {
		return fmt.Errorf("%w: gate name required", model.ErrInvalidInput)
	}
	if !singleQ && !twoQ {
		return fmt.Errorf("%w: gate must be single or two qubit", model.ErrInvalidInput)
	}
	if basis != "" && basis != model.BasisZ && basis != model.BasisX && basis != model.BasisY {
		return fmt.Errorf("%w: basis must be Z/X/Y", model.ErrInvalidInput)
	}
	return nil
}
