package api

import (
	"errors"
	"net/http"

	"github.com/HalxDocs/packetlab/internal/scenario"
	"github.com/HalxDocs/packetlab/internal/topology"
)

type errorResponse struct {
	Error    string   `json:"error"`
	Problems []string `json:"problems,omitempty"`
}

type httpError struct {
	status  int
	message string
}

func (e *httpError) Error() string { return e.message }

func writeError(w http.ResponseWriter, err error) {
	var he *httpError
	if errors.As(err, &he) {
		writeJSON(w, he.status, errorResponse{Error: he.message})
		return
	}
	var se *scenario.ValidationError
	if errors.As(err, &se) {
		writeJSON(w, http.StatusUnprocessableEntity, errorResponse{
			Error:    "scenario validation failed",
			Problems: se.Problems,
		})
		return
	}
	var te *topology.ValidationError
	if errors.As(err, &te) {
		problems := make([]string, 0, len(te.Problems))
		for _, problem := range te.Problems {
			problems = append(problems, problem.Path+": "+problem.Message)
		}
		writeJSON(w, http.StatusUnprocessableEntity, errorResponse{
			Error:    "topology validation failed",
			Problems: problems,
		})
		return
	}
	writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
}
