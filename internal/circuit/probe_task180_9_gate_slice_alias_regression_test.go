package circuit_test

import (
	"testing"
	"task180-quantnoise/internal/circuit"
	"task180-quantnoise/internal/model"
)

func TestBug09_FoldDoesNotAliasGateQubits(t *testing.T) {
	original := []model.Gate{{Name: "H", Qubits: []int{0}}}
	folded, err := circuit.Fold(original, 1); if err != nil { t.Fatal(err) }
	folded[0].Qubits[0] = 7
	if original[0].Qubits[0] != 0 { t.Fatalf("original gate mutated through folded slice: %+v", original) }
}
