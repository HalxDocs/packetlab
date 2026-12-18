package api

import (
	"net/http"

	"github.com/HalxDocs/packetlab/internal/engine"
	"github.com/HalxDocs/packetlab/internal/trace"
)

func (s *Server) handleSimulate(w http.ResponseWriter, r *http.Request) {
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

	engineInstance, err := engine.New(topo, opts)
	if err != nil {
		writeError(w, err)
		return
	}
	if err := engineInstance.RunToCompletion(); err != nil {
		writeError(w, &httpError{
			status:  http.StatusInternalServerError,
			message: "simulation failed: " + err.Error(),
		})
		return
	}

	bundle := trace.Build(decoded, topo, engineInstance.Records(), engineInstance.Result())
	writeJSON(w, http.StatusOK, bundle)
}
