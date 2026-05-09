package api

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/uutingram/kompass/internal/graph"
	"github.com/uutingram/kompass/internal/model"
)

// serviceResponse is a single service augmented with the services it would
// impact if it went down.
type serviceResponse struct {
	model.ServiceView
	Impacts []string `json:"impacts"`
}

// graphResponse is the dependency-graph read model. Impacted maps each service
// that is currently DOWN to the downstream services affected by it.
type graphResponse struct {
	Nodes     []string            `json:"nodes"`
	Edges     []graph.Edge        `json:"edges"`
	Impacted  map[string][]string `json:"impacted"`
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": string(model.StatusUp)})
}

func (s *Server) handleListServices(w http.ResponseWriter, r *http.Request) {
	views, err := s.catalog.Views(r.Context())
	if err != nil {
		s.serverError(w, "list services", err)
		return
	}
	g := s.catalog.Graph()
	out := make([]serviceResponse, 0, len(views))
	for _, v := range views {
		out = append(out, serviceResponse{ServiceView: v, Impacts: g.ImpactedBy(v.Name)})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleGetService(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	view, err := s.catalog.View(r.Context(), id)
	if err != nil {
		s.serverError(w, "get service", err)
		return
	}
	if view == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "service not found"})
		return
	}
	writeJSON(w, http.StatusOK, serviceResponse{
		ServiceView: *view,
		Impacts:     s.catalog.Graph().ImpactedBy(view.Name),
	})
}

func (s *Server) handleGraph(w http.ResponseWriter, r *http.Request) {
	g := s.catalog.Graph()

	views, err := s.catalog.Views(r.Context())
	if err != nil {
		s.serverError(w, "graph", err)
		return
	}

	impacted := make(map[string][]string)
	for _, v := range views {
		if v.Status == model.StatusDown {
			if affected := g.ImpactedBy(v.Name); len(affected) > 0 {
				impacted[v.Name] = affected
			}
		}
	}

	writeJSON(w, http.StatusOK, graphResponse{
		Nodes:    g.Nodes(),
		Edges:    g.Edges(),
		Impacted: impacted,
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) serverError(w http.ResponseWriter, op string, err error) {
	s.log.Error(op, "error", err)
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
}
