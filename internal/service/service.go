// Package service 编排各业务域，向 HTTP 层提供统一调用面。
package service

import (
	"context"
	"fmt"

	"task180-quantnoise/internal/model"
	"task180-quantnoise/internal/store"
)

// App 聚合所有领域服务。
type App struct {
	Devices    *DeviceService
	Circuits   *CircuitService
	Strategies *StrategyService
	Plans      *PlanService
	db         *store.DB
}

// New 构造服务聚合。
func New(db *store.DB) *App {
	app := &App{db: db}
	app.Devices = &DeviceService{db: db}
	app.Circuits = &CircuitService{db: db}
	app.Strategies = &StrategyService{db: db, app: app}
	app.Plans = &PlanService{db: db, app: app}
	return app
}

// Stats 汇总全局统计。
func (a *App) Stats(ctx context.Context) (*model.Stats, error) {
	s := &model.Stats{}
	var err error
	if s.DeviceCount, err = a.db.DeviceCount(); err != nil {
		return nil, err
	}
	if s.CircuitCount, err = a.db.CircuitCount(); err != nil {
		return nil, err
	}
	if s.StrategyCount, err = a.db.StrategyCount(); err != nil {
		return nil, err
	}
	if s.PlanCount, err = a.db.PlanCount(); err != nil {
		return nil, err
	}
	if s.FrozenPlanCount, err = a.db.FrozenPlanCount(); err != nil {
		return nil, err
	}
	if s.VariantCount, err = a.db.VariantCount(); err != nil {
		return nil, err
	}
	if s.EvidenceCount, err = a.db.EvidenceCount(); err != nil {
		return nil, err
	}
	if s.ExecutableStrategy, err = a.db.ExecutableStrategyCount(); err != nil {
		return nil, err
	}
	return s, nil
}

// wrap 统一错误包装。
func wrap(err error, op string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", op, err)
}
