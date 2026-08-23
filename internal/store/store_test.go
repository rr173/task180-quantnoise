package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"task180-quantnoise/internal/model"
)

func TestDeviceStoreRoundTrip(t *testing.T) {
	db := newTestDB(t)
	defer db.Close()

	d := &model.Device{
		ID: "dev-1", Name: "qpu", QubitCount: 4, Status: model.DeviceDraft,
		MaxShots: 1000, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
	if err := db.CreateDevice(d); err != nil {
		t.Fatalf("create: %v", err)
	}
	got, err := db.GetDevice("dev-1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Name != "qpu" || got.Status != model.DeviceDraft || got.MaxShots != 1000 {
		t.Fatalf("round trip mismatch: %+v", got)
	}
	if err := db.UpdateDeviceStatus("dev-1", model.DeviceAvailable); err != nil {
		t.Fatalf("update status: %v", err)
	}
	got2, _ := db.GetDevice("dev-1")
	if got2.Status != model.DeviceAvailable {
		t.Fatalf("status not updated: %+v", got2)
	}
	// 不存在 → ErrNotFound
	if _, err := db.GetDevice("missing"); err == nil {
		t.Fatal("missing device should error")
	}
}

func TestDeviceGates(t *testing.T) {
	db := newTestDB(t)
	defer db.Close()
	if err := db.AddDeviceGate(model.DeviceGate{DeviceID: "d", Gate: "H", SingleQ: true}); err != nil {
		t.Fatalf("add gate: %v", err)
	}
	// 幂等
	if err := db.AddDeviceGate(model.DeviceGate{DeviceID: "d", Gate: "H", SingleQ: true}); err != nil {
		t.Fatalf("add dup gate: %v", err)
	}
	gates, err := db.ListDeviceGates("d")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(gates) != 1 || gates[0].Gate != "H" {
		t.Fatalf("gates = %+v", gates)
	}
}

func TestCircuitHashUnique(t *testing.T) {
	db := newTestDB(t)
	defer db.Close()
	c := &model.Circuit{
		ID: "c1", Name: "c", Hash: "h1",
		Gates: []model.Gate{{Name: "H", Qubits: []int{0}}},
		Depth: 1, Qubits: 1, Status: model.CircuitPending, CreatedAt: time.Now().UTC(),
	}
	if err := db.CreateCircuit(c); err != nil {
		t.Fatalf("create: %v", err)
	}
	// 相同 hash 拒绝
	c2 := *c
	c2.ID = "c2"
	if err := db.CreateCircuit(&c2); err == nil {
		t.Fatal("duplicate hash should fail")
	}
	got, err := db.GetCircuitByHash("h1")
	if err != nil {
		t.Fatalf("get by hash: %v", err)
	}
	if got.ID != "c1" || len(got.Gates) != 1 {
		t.Fatalf("circuit = %+v", got)
	}
}

func TestStrategyVariantsRoundTrip(t *testing.T) {
	db := newTestDB(t)
	defer db.Close()
	st := &model.Strategy{
		ID: "s1", DeviceID: "d", CircuitID: "c",
		FoldScales: []int{1, 3}, Basis: "Z", ShotBudget: 100,
		Status: model.StrategyPending, CreatedAt: time.Now().UTC(),
	}
	if err := db.CreateStrategy(st); err != nil {
		t.Fatalf("create: %v", err)
	}
	variants := []model.Variant{
		{ID: "s1-fold1", StrategyID: "s1", FoldScale: 1, Depth: 10, Basis: "Z", Feasible: true},
		{ID: "s1-fold3", StrategyID: "s1", FoldScale: 3, Depth: 30, Basis: "Z", Feasible: true},
	}
	if err := db.SaveVariants("s1", variants); err != nil {
		t.Fatalf("save variants: %v", err)
	}
	got, err := db.GetStrategy("s1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(got.FoldScales) != 2 || got.ShotBudget != 100 {
		t.Fatalf("strategy = %+v", got)
	}
	vs, err := db.ListVariants("s1")
	if err != nil {
		t.Fatalf("list variants: %v", err)
	}
	if len(vs) != 2 {
		t.Fatalf("variants = %d, want 2", len(vs))
	}
	if err := db.UpdateVariantShots("s1-fold1", 60); err != nil {
		t.Fatalf("update shots: %v", err)
	}
}

func TestPlanResultsEvidence(t *testing.T) {
	db := newTestDB(t)
	defer db.Close()
	p := &model.Plan{
		ID: "p1", StrategyID: "s1", DeviceID: "d", CircuitID: "c",
		Status: model.PlanExecutable, CreatedAt: time.Now().UTC(),
	}
	if err := db.CreatePlan(p); err != nil {
		t.Fatalf("create plan: %v", err)
	}
	results := []model.PlanResult{
		{PlanID: "p1", VariantID: "v1", FoldScale: 1, Expectation: 0.7, Shots: 50},
		{PlanID: "p1", VariantID: "v2", FoldScale: 3, Expectation: 0.5, Shots: 50},
	}
	if err := db.SavePlanResults("p1", results); err != nil {
		t.Fatalf("save results: %v", err)
	}
	gotResults, err := db.ListPlanResults("p1")
	if err != nil {
		t.Fatalf("list results: %v", err)
	}
	if len(gotResults) != 2 {
		t.Fatalf("results = %d, want 2", len(gotResults))
	}
	ev := &model.Evidence{
		PlanID: "p1", Method: "linear",
		Points:       []model.ExtrapolationPoint{{FoldScale: 1, Expectation: 0.7}, {FoldScale: 3, Expectation: 0.5}},
		Extrapolated: 0.8, R2: 1.0, CreatedAt: time.Now().UTC(),
	}
	if err := db.SaveEvidence(ev); err != nil {
		t.Fatalf("save evidence: %v", err)
	}
	got, err := db.GetEvidence("p1")
	if err != nil {
		t.Fatalf("get evidence: %v", err)
	}
	if got.Extrapolated != 0.8 || len(got.Points) != 2 {
		t.Fatalf("evidence = %+v", got)
	}
}

func TestPlanSnapshotUpdate(t *testing.T) {
	db := newTestDB(t)
	defer db.Close()
	p := &model.Plan{ID: "p1", StrategyID: "s1", Status: model.PlanExecutable, CreatedAt: time.Now().UTC()}
	if err := db.CreatePlan(p); err != nil {
		t.Fatalf("create: %v", err)
	}
	now := time.Now().UTC()
	if err := db.UpdatePlanSnapshot("p1", `{"plan_id":"p1"}`, now); err != nil {
		t.Fatalf("update snapshot: %v", err)
	}
	got, err := db.GetPlan("p1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Status != model.PlanFrozen || got.Snapshot == "" || got.FrozenAt == nil {
		t.Fatalf("plan = %+v", got)
	}
	// 并发合并查找
	found, err := db.FindPlanByStrategy("s1")
	if err != nil || found.ID != "p1" {
		t.Fatalf("find by strategy: %v %+v", err, found)
	}
}

func TestEvidencePointsRoundTripAscending(t *testing.T) {
	// 重启读取边界：生产者（pointsFromResults）按 fold scale 升序产出证据点，
	// 持久化层须忠实保序读回，保证冻结后重启读取外推点顺序一致。
	db := newTestDB(t)
	defer db.Close()
	ev := &model.Evidence{
		PlanID: "p1", Method: "linear",
		Points: []model.ExtrapolationPoint{
			{FoldScale: 1, Expectation: 0.7},
			{FoldScale: 3, Expectation: 0.5},
			{FoldScale: 5, Expectation: 0.3},
		},
		Extrapolated: 0.8, R2: 1.0, CreatedAt: time.Now().UTC(),
	}
	if err := db.SaveEvidence(ev); err != nil {
		t.Fatalf("save evidence: %v", err)
	}
	got, err := db.GetEvidence("p1")
	if err != nil {
		t.Fatalf("get evidence: %v", err)
	}
	want := []int{1, 3, 5}
	if len(got.Points) != len(want) {
		t.Fatalf("points = %v, want len %d", got.Points, len(want))
	}
	for i, p := range got.Points {
		if p.FoldScale != want[i] {
			t.Fatalf("points[%d].FoldScale = %d, want %d (points=%v)", i, p.FoldScale, want[i], got.Points)
		}
	}
}

func TestStatsCounts(t *testing.T) {
	db := newTestDB(t)
	defer db.Close()
	if n, _ := db.DeviceCount(); n != 0 {
		t.Fatalf("device count = %d, want 0", n)
	}
}

// newTestDB 创建临时数据库。
func newTestDB(t *testing.T) *DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() {
		db.Close()
		os.RemoveAll(filepath.Dir(path))
	})
	return db
}
