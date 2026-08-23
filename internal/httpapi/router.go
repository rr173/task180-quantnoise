// Package httpapi 提供 HTTP 路由与 JSON 错误映射。
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"

	"task180-quantnoise/internal/model"
	"task180-quantnoise/internal/service"
)

// Server 持有 service.App 并构建路由。
type Server struct {
	app *service.App
	mux *http.ServeMux
}

// NewServer 构造 HTTP 服务。
func NewServer(app *service.App) *Server {
	s := &Server{app: app, mux: http.NewServeMux()}
	s.routes()
	return s
}

// Handler 返回根路由处理器。
func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) routes() {
	// 设备
	s.mux.HandleFunc("POST /api/devices", s.handleCreateDevice)
	s.mux.HandleFunc("GET /api/devices", s.handleListDevices)
	s.mux.HandleFunc("GET /api/devices/{id}", s.handleGetDevice)
	s.mux.HandleFunc("PATCH /api/devices/{id}/status", s.handleDeviceStatus)
	s.mux.HandleFunc("POST /api/devices/{id}/gates", s.handleAddGate)
	s.mux.HandleFunc("GET /api/devices/{id}/gates", s.handleListGates)
	s.mux.HandleFunc("POST /api/devices/{id}/noise", s.handleDeclareNoise)
	// 电路
	s.mux.HandleFunc("POST /api/circuits", s.handleCreateCircuit)
	s.mux.HandleFunc("GET /api/circuits", s.handleListCircuits)
	s.mux.HandleFunc("GET /api/circuits/{id}", s.handleGetCircuit)
	s.mux.HandleFunc("POST /api/circuits/{id}/validate", s.handleValidateCircuit)
	s.mux.HandleFunc("POST /api/circuits/{id}/archive", s.handleArchiveCircuit)
	// 策略
	s.mux.HandleFunc("POST /api/strategies", s.handleCreateStrategy)
	s.mux.HandleFunc("GET /api/strategies", s.handleListStrategies)
	s.mux.HandleFunc("GET /api/strategies/{id}", s.handleGetStrategy)
	s.mux.HandleFunc("GET /api/strategies/{id}/variants", s.handleStrategyVariants)
	s.mux.HandleFunc("POST /api/strategies/{id}/validate", s.handleStrategyValidate)
	s.mux.HandleFunc("POST /api/strategies/{id}/allocate", s.handleAllocateShots)
	s.mux.HandleFunc("GET /api/strategies/{id}/budget", s.handleBudgetFeasibility)
	s.mux.HandleFunc("GET /api/strategies/{id}/extrapolation", s.handleExtrapolation)
	// 计划
	s.mux.HandleFunc("POST /api/plans/build", s.handleBuildPlan)
	s.mux.HandleFunc("GET /api/plans", s.handleListPlans)
	s.mux.HandleFunc("GET /api/plans/{id}", s.handleGetPlan)
	s.mux.HandleFunc("POST /api/plans/{id}/freeze", s.handleFreezePlan)
	s.mux.HandleFunc("POST /api/plans/{id}/results", s.handleAttachResults)
	s.mux.HandleFunc("GET /api/plans/{id}/evidence", s.handlePlanEvidence)
	// 系统
	s.mux.HandleFunc("GET /api/health", s.handleHealth)
	s.mux.HandleFunc("GET /api/stats", s.handleStats)
}

// ---------- 通用工具 ----------

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write json: %v", err)
	}
}

func writeErr(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	msg := err.Error()
	switch {
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		// 客户端取消或超时：不写入响应体（连接多已断开），仅映射状态码避免误报 500。
		w.WriteHeader(http.StatusGatewayTimeout)
		return
	case errors.Is(err, model.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, model.ErrInvalidInput),
		errors.Is(err, model.ErrVariantDuplicate),
		errors.Is(err, model.ErrInvalidState),
		errors.Is(err, model.ErrBasisUnreachable),
		errors.Is(err, model.ErrBudgetExceeded),
		errors.Is(err, model.ErrGateConflict),
		errors.Is(err, model.ErrNoiseNotDeclared),
		errors.Is(err, model.ErrExtrapolation),
		errors.Is(err, model.ErrPlanFrozen),
		errors.Is(err, model.ErrConflict):
		status = http.StatusConflict
	}
	writeJSON(w, status, map[string]string{"error": msg})
}

func decodeBody(w http.ResponseWriter, r *http.Request, v any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		writeErr(w, fmt.Errorf("%w: %v", model.ErrInvalidInput, err))
		return err
	}
	return nil
}

func pathParam(r *http.Request, name string) string {
	return strings.TrimPrefix(r.PathValue(name), "")
}

func isBodyEmpty(r *http.Request) bool {
	if r.Body == nil {
		return true
	}
	buf := make([]byte, 1)
	n, err := r.Body.Read(buf)
	return err != nil || n == 0
}
