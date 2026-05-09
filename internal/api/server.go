// Package api exposes the Kompass REST API and HTML dashboard over a chi
// router. Handlers are thin: they read from the catalog and render JSON or
// HTML, keeping all domain logic in the catalog, graph and storage packages.
package api

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/uutingram/kompass/internal/catalog"
)

// Server wires the catalog into HTTP handlers.
type Server struct {
	catalog *catalog.Catalog
	log     *slog.Logger
}

// NewServer constructs a Server.
func NewServer(cat *catalog.Catalog, log *slog.Logger) *Server {
	if log == nil {
		log = slog.Default()
	}
	return &Server{catalog: cat, log: log}
}

// Routes returns the fully-configured HTTP handler.
func (s *Server) Routes() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	r.Use(s.requestLogger)

	r.Get("/health", s.handleHealth)
	r.Get("/services", s.handleListServices)
	r.Get("/services/{id}", s.handleGetService)
	r.Get("/graph", s.handleGraph)
	r.Get("/", s.handleDashboard)

	return r
}

// requestLogger logs each request with method, path, status and duration.
func (s *Server) requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		s.log.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", ww.Status(),
			"duration_ms", time.Since(start).Milliseconds(),
			"request_id", middleware.GetReqID(r.Context()),
		)
	})
}
