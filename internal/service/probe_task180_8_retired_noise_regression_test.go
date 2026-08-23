package service_test

import (
	"path/filepath"
	"testing"
	"task180-quantnoise/internal/model"
	"task180-quantnoise/internal/service"
	"task180-quantnoise/internal/store"
)

func TestBug08_RetiredDeviceRejectsNoiseUpdate(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "device.db")); if err != nil { t.Fatal(err) }; defer db.Close()
	app := service.New(db)
	d, err := app.Devices.Create(t.Context(), service.DeviceCreateInput{Name: "retired-qpu", QubitCount: 1, MaxShots: 100}); if err != nil { t.Fatal(err) }
	if _, err := app.Devices.SetStatus(t.Context(), d.ID, model.DeviceRetired); err != nil { t.Fatal(err) }
	if _, err := app.Devices.DeclareNoise(t.Context(), d.ID, 0.05); err == nil { t.Fatal("retired device accepted a noise update") }
}
