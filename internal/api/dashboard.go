package api

import (
	_ "embed"
	"html/template"
	"net/http"
	"time"

	"github.com/uutingram/kompass/internal/model"
)

//go:embed templates/dashboard.html
var dashboardHTML string

var dashboardTmpl = template.Must(template.New("dashboard").Funcs(template.FuncMap{
	"join": func(items []string) string {
		out := ""
		for i, s := range items {
			if i > 0 {
				out += ", "
			}
			out += s
		}
		return out
	},
	"ago": func(t time.Time) string {
		if t.IsZero() {
			return "never"
		}
		return t.UTC().Format("15:04:05 MST")
	},
}).Parse(dashboardHTML))

// dashboardData is the view model rendered by the dashboard template.
type dashboardData struct {
	Services  []dashboardRow
	Impacted  []impactRow
	Generated string
}

type dashboardRow struct {
	model.ServiceView
	StatusClass string
}

type impactRow struct {
	Service  string
	Affected []string
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	views, err := s.catalog.Views(r.Context())
	if err != nil {
		s.serverError(w, "dashboard", err)
		return
	}
	g := s.catalog.Graph()

	data := dashboardData{Generated: time.Now().UTC().Format(time.RFC1123)}
	for _, v := range views {
		data.Services = append(data.Services, dashboardRow{
			ServiceView: v,
			StatusClass: statusClass(v.Status),
		})
		if v.Status == model.StatusDown {
			if affected := g.ImpactedBy(v.Name); len(affected) > 0 {
				data.Impacted = append(data.Impacted, impactRow{Service: v.Name, Affected: affected})
			}
		}
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := dashboardTmpl.Execute(w, data); err != nil {
		s.log.Error("render dashboard", "error", err)
	}
}

func statusClass(st model.Status) string {
	switch st {
	case model.StatusUp:
		return "up"
	case model.StatusDown:
		return "down"
	default:
		return "unknown"
	}
}
