package circuit

import (
	"strings"
	"testing"

	"task180-quantnoise/internal/model"
)

func TestParseBasic(t *testing.T) {
	src := "H 0\nCNOT 0 1\nRX 0 0.3\nMEASURE 0 Z\nMEASURE 1 Z"
	res, err := Parse(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(res.Gates) != 5 {
		t.Fatalf("gates = %d, want 5", len(res.Gates))
	}
	if res.Qubits != 2 {
		t.Fatalf("qubits = %d, want 2", res.Qubits)
	}
	// 深度：H=1, CNOT=2, RX=1, MEASURE=1, MEASURE=1 → 6
	if res.Depth != 6 {
		t.Fatalf("depth = %d, want 6", res.Depth)
	}
}

func TestParseIgnoresBlankAndComments(t *testing.T) {
	src := "# comment\n\nH 0\n\n# another\nX 1"
	res, err := Parse(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(res.Gates) != 2 {
		t.Fatalf("gates = %d, want 2", len(res.Gates))
	}
}

func TestParseRejectsUnknownGate(t *testing.T) {
	_, err := Parse("FOO 0")
	if err == nil {
		t.Fatal("unknown gate should fail")
	}
	if !strings.Contains(err.Error(), "unsupported") {
		t.Fatalf("error = %v", err)
	}
}

func TestParseRejectsBadBasis(t *testing.T) {
	_, err := Parse("MEASURE 0 W")
	if err == nil {
		t.Fatal("bad basis should fail")
	}
}

func TestParseEmptyCircuit(t *testing.T) {
	if _, err := Parse(""); err == nil {
		t.Fatal("empty circuit should fail")
	}
}

func TestFingerprintStable(t *testing.T) {
	a := []model.Gate{
		{Name: "H", Qubits: []int{0}},
		{Name: "CNOT", Qubits: []int{0, 1}},
	}
	b := []model.Gate{
		{Name: "H", Qubits: []int{0}},
		{Name: "CNOT", Qubits: []int{0, 1}},
	}
	if Fingerprint(a) != Fingerprint(b) {
		t.Fatal("identical circuits should share fingerprint")
	}
}

func TestFingerprintDiffers(t *testing.T) {
	a := []model.Gate{{Name: "H", Qubits: []int{0}}}
	b := []model.Gate{{Name: "X", Qubits: []int{0}}}
	if Fingerprint(a) == Fingerprint(b) {
		t.Fatal("different circuits should differ")
	}
}

func TestFoldScaleOneIsIdentity(t *testing.T) {
	gates := []model.Gate{{Name: "H", Qubits: []int{0}}}
	out, err := Fold(gates, 1)
	if err != nil {
		t.Fatalf("fold: %v", err)
	}
	if len(out) != 1 {
		t.Fatalf("scale=1 should keep gates, got %d", len(out))
	}
}

// 回归测试：scale=1 必须深拷贝 Gate.Qubits，修改变体不得污染源电路。
// 旧实现用 copy(out, gates) 浅拷贝 []model.Gate，仅复制结构体值；
// Gate.Qubits 切片头仍指向源电路的底层数组 → 改变体量子位会污染原始电路。
func TestFoldScaleOneQubitsIndependent(t *testing.T) {
	gates := []model.Gate{
		{Name: "H", Qubits: []int{0}},
		{Name: "CNOT", Qubits: []int{0, 1}},
		{Name: "MEASURE", Qubits: []int{0}, Basis: "Z"},
	}
	out, err := Fold(gates, 1)
	if err != nil {
		t.Fatalf("fold: %v", err)
	}
	if len(out) != len(gates) {
		t.Fatalf("scale=1 len = %d, want %d", len(out), len(gates))
	}
	// 改写变体每个门的量子位底层数组。
	for i := range out {
		for j := range out[i].Qubits {
			out[i].Qubits[j] = 999
		}
	}
	// 源电路量子位必须保持原值，未被变体污染。
	wantQ := [][]int{{0}, {0, 1}, {0}}
	for i, w := range wantQ {
		if len(gates[i].Qubits) != len(w) {
			t.Fatalf("source gate %d qubits = %v, want %v", i, gates[i].Qubits, w)
		}
		for j, q := range w {
			if gates[i].Qubits[j] != q {
				t.Fatalf("scale=1 aliasing: source gate %d qubit %d = %d, want %d (variant polluted original circuit)",
					i, j, gates[i].Qubits[j], q)
			}
		}
	}
	// 断言底层数组已独立：切片头虽可复用容量，但数据指针不同。
	for i := range out {
		if len(out[i].Qubits) > 0 && len(gates[i].Qubits) > 0 &&
			&out[i].Qubits[0] == &gates[i].Qubits[0] {
			t.Fatalf("scale=1: variant gate %d Qubits shares backing array with source", i)
		}
	}
}

// 回归测试：scale>1 折叠同样不得共享 Qubits 底层数组。
func TestFoldScaleThreeQubitsIndependent(t *testing.T) {
	gates := []model.Gate{{Name: "CNOT", Qubits: []int{0, 1}}}
	out, err := Fold(gates, 3)
	if err != nil {
		t.Fatalf("fold: %v", err)
	}
	if len(out) != 3 {
		t.Fatalf("scale=3 len = %d, want 3", len(out))
	}
	for _, g := range out {
		if len(g.Qubits) != 2 || g.Qubits[0] != 0 || g.Qubits[1] != 1 {
			t.Fatalf("folded gate qubits = %v, want [0 1]", g.Qubits)
		}
		// 改写每个变体门量子位，源电路不得受影响。
		g.Qubits[0] = 777
		g.Qubits[1] = 888
	}
	if gates[0].Qubits[0] != 0 || gates[0].Qubits[1] != 1 {
		t.Fatalf("scale=3 aliasing: source qubits = %v, want [0 1] (variant polluted original circuit)", gates[0].Qubits)
	}
}

func TestFoldScaleThree(t *testing.T) {
	gates := []model.Gate{{Name: "H", Qubits: []int{0}}}
	out, err := Fold(gates, 3)
	if err != nil {
		t.Fatalf("fold: %v", err)
	}
	// H 自逆 → H H H
	if len(out) != 3 {
		t.Fatalf("fold scale 3 should triple gates, got %d", len(out))
	}
	for _, g := range out {
		if g.Name != "H" {
			t.Fatalf("gate = %s, want H", g.Name)
		}
	}
}

func TestFoldRXUsesInverseAngle(t *testing.T) {
	gates := []model.Gate{{Name: "RX", Qubits: []int{0}, Angle: 0.3}}
	out, err := Fold(gates, 3)
	if err != nil {
		t.Fatalf("fold: %v", err)
	}
	if len(out) != 3 {
		t.Fatalf("want 3 gates, got %d", len(out))
	}
	// 0.3, -0.3, 0.3
	if out[0].Angle != 0.3 || out[1].Angle != -0.3 || out[2].Angle != 0.3 {
		t.Fatalf("angles = %v, want [0.3 -0.3 0.3]", []float64{out[0].Angle, out[1].Angle, out[2].Angle})
	}
}

func TestFoldRejectsEvenScale(t *testing.T) {
	_, err := Fold([]model.Gate{{Name: "H", Qubits: []int{0}}}, 2)
	if err == nil {
		t.Fatal("even scale should be rejected")
	}
}

func TestFoldScalesOfDedup(t *testing.T) {
	out := FoldScalesOf([]int{1, 1, 3, 2, 5})
	if len(out) != 3 || out[0] != 1 || out[1] != 3 || out[2] != 5 {
		t.Fatalf("FoldScalesOf = %v, want [1 3 5]", out)
	}
}

func TestGateSetOfAndBasesOf(t *testing.T) {
	gates := []model.Gate{
		{Name: "H", Qubits: []int{0}},
		{Name: "CNOT", Qubits: []int{0, 1}},
		{Name: "MEASURE", Qubits: []int{0}, Basis: "Z"},
		{Name: "MEASURE", Qubits: []int{1}, Basis: "X"},
	}
	set := GateSetOf(gates)
	if len(set) != 3 {
		t.Fatalf("gate set = %v", set)
	}
	bases := BasesOf(gates)
	if len(bases) != 2 || bases[0] != "X" || bases[1] != "Z" {
		t.Fatalf("bases = %v, want [X Z]", bases)
	}
}

func TestCheckGateConflict(t *testing.T) {
	gates := []model.Gate{
		{Name: "H", Qubits: []int{0}},
		{Name: "MEASURE", Qubits: []int{0}, Basis: "Z"},
	}
	deviceGates := []model.DeviceGate{
		{Gate: "H", SingleQ: true},
		{Gate: "MEASURE", Basis: "Z", SingleQ: true},
	}
	if c := CheckGateConflict(gates, deviceGates); len(c) != 0 {
		t.Fatalf("conflicts = %v, want none", c)
	}
	// 去掉 H 支持 → 冲突
	if c := CheckGateConflict(gates, []model.DeviceGate{{Gate: "MEASURE", Basis: "Z", SingleQ: true}}); len(c) != 1 {
		t.Fatalf("conflicts = %v, want 1", c)
	}
}
