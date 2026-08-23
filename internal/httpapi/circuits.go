// 电路 HTTP 处理器。
package httpapi

import (
	"net/http"

	"task180-quantnoise/internal/service"
)

func (s *Server) handleCreateCircuit(w http.ResponseWriter, r *http.Request) {
	var in service.CircuitCreateInput
	if err := decodeBody(w, r, &in); err != nil {
		return
	}
	c, err := s.app.Circuits.Upload(r.Context(), in)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

func (s *Server) handleListCircuits(w http.ResponseWriter, r *http.Request) {
	list, err := s.app.Circuits.List(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleGetCircuit(w http.ResponseWriter, r *http.Request) {
	c, err := s.app.Circuits.Get(r.Context(), pathParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

type validateCircuitReq struct {
	DeviceID string `json:"device_id"`
}

func (s *Server) handleValidateCircuit(w http.ResponseWriter, r *http.Request) {
	var in validateCircuitReq
	if err := decodeBody(w, r, &in); err != nil {
		return
	}
	c, conflicts, err := s.app.Circuits.ValidateAgainstDevice(r.Context(), pathParam(r, "id"), in.DeviceID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"circuit":  c,
		"conflicts": conflicts,
	})
}

func (s *Server) handleArchiveCircuit(w http.ResponseWriter, r *http.Request) {
	c, err := s.app.Circuits.Archive(r.Context(), pathParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}
