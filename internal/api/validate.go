package api

import "net/http"

type validateResponse struct {
	OK       bool   `json:"ok"`
	Scenario string `json:"scenario"`
	Nodes    int    `json:"nodes"`
	Links    int    `json:"links"`
	Actions  int    `json:"actions"`
}

func (s *Server) handleValidate(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}

	decoded, err := s.readScenario(w, r)
	if err != nil {
		writeError(w, err)
		return
	}
	topo, opts, err := decoded.Build()
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, validateResponse{
		OK:       true,
		Scenario: decoded.Summary(),
		Nodes:    topo.NodeCount(),
		Links:    topo.LinkCount(),
		Actions:  len(opts.Actions),
	})
}
