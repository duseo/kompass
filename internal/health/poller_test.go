package health

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/uutingram/kompass/internal/model"
)

func newPoller(services ServicesFunc, record RecordFunc) *Poller {
	return New(Options{
		Interval: time.Hour, // irrelevant; tests call PollOnce/Check directly.
		Timeout:  time.Second,
		Services: services,
		Record:   record,
	})
}

func TestCheckHealthyService(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/health" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"UP"}`))
	}))
	defer srv.Close()

	p := newPoller(nil, nil)
	hc := p.Check(context.Background(), model.Service{
		ID: "orders", Endpoint: srv.URL, Health: "/health",
	})

	if hc.Status != model.StatusUp {
		t.Fatalf("status = %q, want UP", hc.Status)
	}
	if hc.ServiceID != "orders" {
		t.Fatalf("service id = %q, want orders", hc.ServiceID)
	}
	if hc.LatencyMS < 0 {
		t.Fatalf("latency = %d, want >= 0", hc.LatencyMS)
	}
	if hc.CheckedAt.IsZero() {
		t.Fatal("CheckedAt is zero")
	}
}

func TestCheckNon2xxIsDown(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	p := newPoller(nil, nil)
	hc := p.Check(context.Background(), model.Service{ID: "orders", Endpoint: srv.URL})
	if hc.Status != model.StatusDown {
		t.Fatalf("status = %q, want DOWN", hc.Status)
	}
}

func TestCheckSelfReportedDown(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"status":"DOWN"}`))
	}))
	defer srv.Close()

	p := newPoller(nil, nil)
	hc := p.Check(context.Background(), model.Service{ID: "orders", Endpoint: srv.URL})
	if hc.Status != model.StatusDown {
		t.Fatalf("status = %q, want DOWN (self-reported)", hc.Status)
	}
}

func TestCheckUnreachableIsDown(t *testing.T) {
	p := newPoller(nil, nil)
	// Port 1 is virtually guaranteed to refuse the connection.
	hc := p.Check(context.Background(), model.Service{ID: "ghost", Endpoint: "http://127.0.0.1:1"})
	if hc.Status != model.StatusDown {
		t.Fatalf("status = %q, want DOWN (unreachable)", hc.Status)
	}
}

func TestPollOnceRecordsAllServices(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"status":"UP"}`))
	}))
	defer up.Close()
	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer down.Close()

	services := func() []model.Service {
		return []model.Service{
			{ID: "up", Endpoint: up.URL},
			{ID: "down", Endpoint: down.URL},
		}
	}

	var mu sync.Mutex
	got := map[string]model.Status{}
	record := func(_ context.Context, hc model.HealthCheck) error {
		mu.Lock()
		defer mu.Unlock()
		got[hc.ServiceID] = hc.Status
		return nil
	}

	newPoller(services, record).PollOnce(context.Background())

	if got["up"] != model.StatusUp {
		t.Errorf("up service status = %q, want UP", got["up"])
	}
	if got["down"] != model.StatusDown {
		t.Errorf("down service status = %q, want DOWN", got["down"])
	}
}
