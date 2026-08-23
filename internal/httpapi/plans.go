// 计划 HTTP 处理器。
package httpapi

import (
	"net/http"

	"task180-quantnoise/internal/model"
	"task180-quantnoise/internal/service"
)

func (s *Server) handleBuildPlan(w http.ResponseWriter, r *http.Request) {
	var in service.BuildInput
	if err := decodeBody(w, r, &in); err != nil {
		return
	}
	p, err := s.app.Plans.Build(r.Context(), in)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

func (s *Server) handleListPlans(w http.ResponseWriter, r *http.Request) {
	list, err := s.app.Plans.List(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleGetPlan(w http.ResponseWriter, r *http.Request) {
	p, err := s.app.Plans.Get(r.Context(), pathParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) handleFreezePlan(w http.ResponseWriter, r *http.Request) {
	p, err := s.app.Plans.Freeze(r.Context(), pathParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

type attachResultsReq struct {
	Results []model.PlanResult `json:"results"`
}

func (s *Server) handleAttachResults(w http.ResponseWriter, r *http.Request) {
	var in attachResultsReq
	if err := decodeBody(w, r, &in); err != nil {
		return
	}
	for i := range in.Results {
		in.Results[i].PlanID = pathParam(r, "id")
	}
	p, ev, err := s.app.Plans.AttachResults(r.Context(), pathParam(r, "id"), in.Results)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"plan": p, "evidence": ev})
}

func (s *Server) handlePlanEvidence(w http.ResponseWriter, r *http.Request) {
	ev, err := s.app.Plans.Evidence(r.Context(), pathParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ev)
}
