// Package model 错误定义与状态机流转合法性校验。
package model

import (
	"errors"
	"fmt"
)

// 领域错误。
var (
	ErrNotFound         = errors.New("entity not found")
	ErrConflict         = errors.New("entity conflict")
	ErrInvalidState     = errors.New("invalid state transition")
	ErrInvalidInput     = errors.New("invalid input")
	ErrBudgetExceeded   = errors.New("shot budget exceeded")
	ErrGateConflict     = errors.New("gate not supported by device")
	ErrBasisUnreachable = errors.New("measurement basis unreachable")
	ErrNoiseNotDeclared = errors.New("device noise model not declared")
	ErrExtrapolation    = errors.New("extrapolation insufficient")
	ErrVariantDuplicate = errors.New("duplicate variant")
	ErrPlanFrozen       = errors.New("plan already frozen")
)

// DeviceStatusValid 判断设备状态是否属于合法集合。
func DeviceStatusValid(s string) bool {
	switch s {
	case DeviceDraft, DeviceAvailable, DeviceRestricted, DeviceRetired:
		return true
	}
	return false
}

// CircuitStatusValid 判断电路状态是否合法。
func CircuitStatusValid(s string) bool {
	switch s {
	case CircuitPending, CircuitOrchestratable, CircuitGateConflict, CircuitArchived:
		return true
	}
	return false
}

// StrategyStatusValid 判断策略状态是否合法。
func StrategyStatusValid(s string) bool {
	switch s {
	case StrategyPending, StrategyUsable, StrategyBudgetExceeded, StrategyNotExtrapolatable:
		return true
	}
	return false
}

// PlanStatusValid 判断计划状态是否合法。
func PlanStatusValid(s string) bool {
	switch s {
	case PlanBuilding, PlanExecutable, PlanNeedsAdjust, PlanFrozen, PlanResultsAttached:
		return true
	}
	return false
}

// ValidateDeviceTransition 校验设备状态迁移是否合法。
func ValidateDeviceTransition(from, to string) error {
	if !DeviceStatusValid(from) || !DeviceStatusValid(to) {
		return fmt.Errorf("%w: device %q -> %q", ErrInvalidState, from, to)
	}
	if from == to {
		return nil
	}
	switch from {
	case DeviceDraft:
		if to == DeviceAvailable || to == DeviceRetired {
			return nil
		}
	case DeviceAvailable:
		if to == DeviceRestricted || to == DeviceRetired {
			return nil
		}
	case DeviceRestricted:
		if to == DeviceAvailable || to == DeviceRetired {
			return nil
		}
	case DeviceRetired:
		return fmt.Errorf("%w: retired device cannot change", ErrInvalidState)
	}
	return fmt.Errorf("%w: device %q -> %q", ErrInvalidState, from, to)
}

// ValidateCircuitTransition 校验电路状态迁移。
func ValidateCircuitTransition(from, to string) error {
	if !CircuitStatusValid(from) || !CircuitStatusValid(to) {
		return fmt.Errorf("%w: circuit %q -> %q", ErrInvalidState, from, to)
	}
	if from == to {
		return nil
	}
	switch from {
	case CircuitPending:
		if to == CircuitOrchestratable || to == CircuitGateConflict || to == CircuitArchived {
			return nil
		}
	case CircuitOrchestratable:
		if to == CircuitArchived || to == CircuitGateConflict {
			return nil
		}
	case CircuitGateConflict:
		if to == CircuitOrchestratable {
			return nil
		}
	case CircuitArchived:
		return fmt.Errorf("%w: archived circuit is immutable", ErrInvalidState)
	}
	return fmt.Errorf("%w: circuit %q -> %q", ErrInvalidState, from, to)
}

// ValidateStrategyTransition 校验策略状态迁移。
func ValidateStrategyTransition(from, to string) error {
	if !StrategyStatusValid(from) || !StrategyStatusValid(to) {
		return fmt.Errorf("%w: strategy %q -> %q", ErrInvalidState, from, to)
	}
	if from == to {
		return nil
	}
	switch from {
	case StrategyPending:
		if to == StrategyUsable || to == StrategyBudgetExceeded || to == StrategyNotExtrapolatable {
			return nil
		}
	case StrategyUsable:
		if to == StrategyBudgetExceeded || to == StrategyNotExtrapolatable {
			return nil
		}
	case StrategyBudgetExceeded:
		if to == StrategyUsable || to == StrategyNotExtrapolatable {
			return nil
		}
	case StrategyNotExtrapolatable:
		if to == StrategyUsable {
			return nil
		}
	}
	return fmt.Errorf("%w: strategy %q -> %q", ErrInvalidState, from, to)
}

// ValidatePlanTransition 校验计划状态迁移。
func ValidatePlanTransition(from, to string) error {
	if !PlanStatusValid(from) || !PlanStatusValid(to) {
		return fmt.Errorf("%w: plan %q -> %q", ErrInvalidState, from, to)
	}
	if from == to {
		return nil
	}
	switch from {
	case PlanBuilding:
		if to == PlanExecutable || to == PlanNeedsAdjust {
			return nil
		}
	case PlanExecutable:
		if to == PlanFrozen || to == PlanNeedsAdjust {
			return nil
		}
	case PlanNeedsAdjust:
		if to == PlanExecutable {
			return nil
		}
	case PlanFrozen:
		if to == PlanResultsAttached {
			return nil
		}
	case PlanResultsAttached:
		return fmt.Errorf("%w: results-attached plan is terminal", ErrInvalidState)
	}
	return fmt.Errorf("%w: plan %q -> %q", ErrInvalidState, from, to)
}

// IsOddFoldScale 折叠尺度必须为正奇数（1、3、5……），ZNE 要求 λ=1+2k。
func IsOddFoldScale(scale int) bool {
	return scale >= 1 && scale%2 == 1
}
