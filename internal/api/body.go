package api

import (
	"mime"
	"net/http"
	"strings"

	"github.com/HalxDocs/packetlab/internal/scenario"
)

func (s *Server) readScenario(w http.ResponseWriter, r *http.Request) (*scenario.Scenario, error) {
	if contentType := r.Header.Get("Content-Type"); contentType != "" {
		media, _, err := mime.ParseMediaType(contentType)
		if err != nil || media != "application/json" {
			return nil, &httpError{
				status:  http.StatusUnsupportedMediaType,
				message: "content type must be application/json",
			}
		}
	}

	body := http.MaxBytesReader(w, r.Body, s.opts.MaxBody)
	decoded, err := scenario.Decode(body)
	if err != nil {
		if isBodyTooLarge(err) {
			return nil, &httpError{
				status:  http.StatusRequestEntityTooLarge,
				message: "scenario body is too large",
			}
		}
		return nil, err
	}
	return decoded, nil
}

func isBodyTooLarge(err error) bool {
	message := err.Error()
	return strings.Contains(message, "request body too large") ||
		strings.Contains(message, "exceeds")
}
