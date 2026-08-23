// 策略 HTTP 处理器。
package httpapi

import (
	"net/http"

	"task180-quantnoise/internal/budget"
	"task180-quantnoise/internal/service"
)

func (s *Server) handleCreateStrategy(w http.ResponseWriter, r *http.Request) {
	var in service.ValidateInput
	if err := decodeBody(w, r, &in); err != nil {
		return
	}
	st, err := s.app.Strategies.Create(r.Context(), in)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, st)
}

func (s *Server) handleListStrategies(w http.ResponseWriter, r *http.Request) {
	list, err := s.app.Strategies.List(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleGetStrategy(w http.ResponseWriter, r *http.Request) {
	st, err := s.app.Strategies.Get(r.Context(), pathParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (s *Server) handleStrategyVariants(w http.ResponseWriter, r *http.Request) {
	variants, err := s.app.Strategies.Variants(r.Context(), pathParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, variants)
}

func (s *Server) handleStrategyValidate(w http.ResponseWriter, r *http.Request) {
	st, res, err := s.app.Strategies.Validate(r.Context(), pathParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"strategy": st,
		"result":   res,
	})
}

type allocateReq struct {
	Policy budget.Policy `json:"policy"`
}

func (s *Server) handleAllocateShots(w http.ResponseWriter, r *http.Request) {
	var in allocateReq
	if !isBodyEmpty(r) {
		if err := decodeBody(w, r, &in); err != nil {
			return
		}
	}
	if in.Policy == "" {
		in.Policy = budget.PolicyEqual
	}
	alloc, err := s.app.Strategies.AllocateShots(r.Context(), pathParam(r, "id"), in.Policy)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, alloc)
}

func (s *Server) handleBudgetFeasibility(w http.ResponseWriter, r *http.Request) {
	f, err := s.app.Strategies.BudgetFeasibility(r.Context(), pathParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, f)
}

func (s *Server) handleExtrapolation(w http.ResponseWriter, r *http.Request) {
	a, err := s.app.Strategies.ExtrapolationApplicability(r.Context(), pathParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}
