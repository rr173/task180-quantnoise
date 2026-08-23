package device

import (
	"testing"

	"task180-quantnoise/internal/model"
)

func TestValidateDeviceInput(t *testing.T) {
	if err := ValidateDeviceInput("qpu", 4, 1000); err != nil {
		t.Fatalf("valid input rejected: %v", err)
	}
	if err := ValidateDeviceInput("", 4, 1000); err == nil {
		t.Fatal("empty name should fail")
	}
	if err := ValidateDeviceInput("qpu", 0, 1000); err == nil {
		t.Fatal("zero qubits should fail")
	}
	if err := ValidateDeviceInput("qpu", 4, 0); err == nil {
		t.Fatal("zero max shots should fail")
	}
}

func TestValidateGateInput(t *testing.T) {
	if err := ValidateGateInput("H", "Z", true, false); err != nil {
		t.Fatalf("valid gate rejected: %v", err)
	}
	if err := ValidateGateInput("", "", false, false); err == nil {
		t.Fatal("empty gate should fail")
	}
	if err := ValidateGateInput("H", "", false, false); err == nil {
		t.Fatal("gate with no qubit type should fail")
	}
	if err := ValidateGateInput("H", "W", true, false); err == nil {
		t.Fatal("bad basis should fail")
	}
}

func TestCheckBasisSupported(t *testing.T) {
	gates := []model.DeviceGate{
		{Gate: "MEASURE", Basis: "Z", SingleQ: true},
		{Gate: "MEASURE", Basis: "X", SingleQ: true},
	}
	if !CheckBasisSupported(gates, "Z") {
		t.Fatal("Z should be supported")
	}
	if CheckBasisSupported(gates, "Y") {
		t.Fatal("Y should not be supported")
	}
	if !CheckBasisSupported(gates, "") {
		t.Fatal("empty basis is trivially supported")
	}
}

func TestSupportedBases(t *testing.T) {
	gates := []model.DeviceGate{
		{Gate: "MEASURE", Basis: "X", SingleQ: true},
		{Gate: "MEASURE", Basis: "Z", SingleQ: true},
	}
	bases := SupportedBases(gates)
	if len(bases) != 2 || bases[0] != "X" || bases[1] != "Z" {
		t.Fatalf("bases = %v, want [X Z]", bases)
	}
}

func TestValidateNoiseRate(t *testing.T) {
	if err := ValidateNoiseRate(0.02); err != nil {
		t.Fatalf("valid rate rejected: %v", err)
	}
	if err := ValidateNoiseRate(1.0); err == nil {
		t.Fatal("rate >= 1 should fail")
	}
	if err := ValidateNoiseRate(-0.1); err == nil {
		t.Fatal("negative rate should fail")
	}
}

func TestExpectedSignal(t *testing.T) {
	m := DepolarizingModel{Rate: 0.1}
	// depth=1 → 信号 = 1-rate = 0.9
	sig := m.ExpectedSignal(1, 1)
	if sig < 0.89 || sig > 0.91 {
		t.Fatalf("signal = %v, want ~0.9", sig)
	}
	// 折叠 3 → 深度 3 → (0.9)^3 ≈ 0.729
	sig3 := m.ExpectedSignal(1, 3)
	if sig3 >= sig {
		t.Fatalf("deeper fold should degrade signal: %v >= %v", sig3, sig)
	}
	// 零噪声 → 信号恒 1
	m0 := DepolarizingModel{Rate: 0}
	if got := m0.ExpectedSignal(10, 5); got != 1.0 {
		t.Fatalf("zero noise signal = %v, want 1", got)
	}
}
