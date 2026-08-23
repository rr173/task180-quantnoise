package evidence_test

import (
	"testing"
	"task180-quantnoise/internal/evidence"
)

func TestBug06_EmptyExtrapolationReturnsDomainError(t *testing.T) {
	_, err := evidence.Extrapolate(nil, evidence.MethodLinear)
	if err == nil { t.Fatal("empty extrapolation should return a domain error") }
}
