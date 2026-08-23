// 设备 HTTP 处理器。
package httpapi

import (
	"net/http"

	"task180-quantnoise/internal/service"
)

func (s *Server) handleCreateDevice(w http.ResponseWriter, r *http.Request) {
	var in service.DeviceCreateInput
	if err := decodeBody(w, r, &in); err != nil {
		return
	}
	d, err := s.app.Devices.Create(r.Context(), in)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, d)
}

func (s *Server) handleListDevices(w http.ResponseWriter, r *http.Request) {
	list, err := s.app.Devices.List(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleGetDevice(w http.ResponseWriter, r *http.Request) {
	d, err := s.app.Devices.Get(r.Context(), pathParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

type statusReq struct {
	Status string `json:"status"`
}

func (s *Server) handleDeviceStatus(w http.ResponseWriter, r *http.Request) {
	var in statusReq
	if err := decodeBody(w, r, &in); err != nil {
		return
	}
	d, err := s.app.Devices.SetStatus(r.Context(), pathParam(r, "id"), in.Status)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

type gateReq struct {
	Gate    string `json:"gate"`
	Basis   string `json:"basis"`
	SingleQ *bool  `json:"single_q"`
	TwoQ    *bool  `json:"two_q"`
}

func (s *Server) handleAddGate(w http.ResponseWriter, r *http.Request) {
	var in gateReq
	if err := decodeBody(w, r, &in); err != nil {
		return
	}
	sq := false
	tq := false
	if in.SingleQ != nil {
		sq = *in.SingleQ
	}
	if in.TwoQ != nil {
		tq = *in.TwoQ
	}
	if !sq && !tq {
		tq = true // 未声明时默认双量子位门
	}
	g, err := s.app.Devices.AddGate(r.Context(), pathParam(r, "id"), in.Gate, in.Basis, sq, tq)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, g)
}

func (s *Server) handleListGates(w http.ResponseWriter, r *http.Request) {
	gates, err := s.app.Devices.ListGates(r.Context(), pathParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, gates)
}

type noiseReq struct {
	Rate float64 `json:"rate"`
}

func (s *Server) handleDeclareNoise(w http.ResponseWriter, r *http.Request) {
	var in noiseReq
	if err := decodeBody(w, r, &in); err != nil {
		return
	}
	d, err := s.app.Devices.DeclareNoise(r.Context(), pathParam(r, "id"), in.Rate)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}
