package evidence_test

import (
	"testing"

	"task180-quantnoise/internal/evidence"
	"task180-quantnoise/internal/model"
)

func TestBug02_BuildPointsReturnsAscendingFoldScales(t *testing.T) {
	points, err := evidence.BuildPointsFromResults([]model.PlanResult{
		{FoldScale: 1, Expectation: 0.8},
		{FoldScale: 5, Expectation: 0.4},
		{FoldScale: 3, Expectation: 0.6},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(points) != 3 || points[0].FoldScale != 1 || points[1].FoldScale != 3 || points[2].FoldScale != 5 {
		t.Fatalf("points are not in persisted scale order: %+v", points)
	}
}
