package api

import (
	"net/http"

	"github.com/HalxDocs/packetlab/internal/scenario"
)

// Options configures an API server.
type Options struct {
	WebDir  string
	Version string
	MaxBody int64
}

// Server is an HTTP transport over the simulation packages.
type Server struct {
	opts Options
	mux  *http.ServeMux
}

// New creates a server. Call Handler to obtain the http.Handler.
func New(opts Options) *Server {
	if opts.MaxBody <= 0 {
		opts.MaxBody = int64(scenario.MaxBytes)
	}
	s := &Server{opts: opts, mux: http.NewServeMux()}
	s.routes()
	return s
}

// Handler returns the fully wrapped HTTP handler.
func (s *Server) Handler() http.Handler {
	return recoverMiddleware(s.mux)
}
