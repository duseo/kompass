// Package health polls the health endpoints of registered services and records
// the results. Polling runs on a fixed interval and each service is checked
// concurrently so one slow service does not delay the others.
package health

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/uutingram/kompass/internal/model"
)

// ServicesFunc returns the current set of services to poll. It is a function
// (rather than a static slice) so the poller always sees the latest catalog
// as services are discovered or removed.
type ServicesFunc func() []model.Service

// RecordFunc persists a health check result. Returning an error is logged but
// does not stop polling.
type RecordFunc func(ctx context.Context, hc model.HealthCheck) error

// Poller periodically checks service health endpoints.
type Poller struct {
	client   *http.Client
	interval time.Duration
	services ServicesFunc
	record   RecordFunc
	log      *slog.Logger
	now      func() time.Time
}

// Options configures a Poller.
type Options struct {
	Interval time.Duration
	Timeout  time.Duration
	Services ServicesFunc
	Record   RecordFunc
	Logger   *slog.Logger
}

// New constructs a Poller. Sensible defaults are applied for any zero-valued
// option so callers only need to set what they care about.
func New(opts Options) *Poller {
	if opts.Interval <= 0 {
		opts.Interval = 30 * time.Second
	}
	if opts.Timeout <= 0 {
		opts.Timeout = 5 * time.Second
	}
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}
	return &Poller{
		client:   &http.Client{Timeout: opts.Timeout},
		interval: opts.Interval,
		services: opts.Services,
		record:   opts.Record,
		log:      opts.Logger,
		now:      time.Now,
	}
}

// Run polls immediately and then every interval until ctx is cancelled.
func (p *Poller) Run(ctx context.Context) {
	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()

	p.PollOnce(ctx)
	for {
		select {
		case <-ctx.Done():
			p.log.Info("health poller stopped")
			return
		case <-ticker.C:
			p.PollOnce(ctx)
		}
	}
}

// PollOnce checks every service once, concurrently, and records the results.
func (p *Poller) PollOnce(ctx context.Context) {
	services := p.services()
	var wg sync.WaitGroup
	for _, s := range services {
		wg.Add(1)
		go func(svc model.Service) {
			defer wg.Done()
			hc := p.Check(ctx, svc)
			if p.record != nil {
				if err := p.record(ctx, hc); err != nil {
					p.log.Error("record health check", "service", svc.ID, "error", err)
				}
			}
			p.log.Debug("health checked",
				"service", svc.ID, "status", hc.Status, "latency_ms", hc.LatencyMS)
		}(s)
	}
	wg.Wait()
}

// Check performs a single health check and returns the result. A service is
// UP when it responds 2xx and (if it returns a JSON body) reports status "UP".
// Any transport error, non-2xx response or self-reported non-UP status yields
// DOWN. Latency is measured around the request regardless of outcome.
func (p *Poller) Check(ctx context.Context, s model.Service) model.HealthCheck {
	start := p.now()
	status := p.probe(ctx, s.HealthURL())
	latency := p.now().Sub(start)

	return model.HealthCheck{
		ServiceID: s.ID,
		Status:    status,
		LatencyMS: latency.Milliseconds(),
		CheckedAt: p.now().UTC(),
	}
}

func (p *Poller) probe(ctx context.Context, url string) model.Status {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return model.StatusDown
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return model.StatusDown
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return model.StatusDown
	}

	// Body is optional; cap the read so a misbehaving service cannot exhaust
	// memory. If the body carries a status field, honour it.
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	var payload struct {
		Status string `json:"status"`
	}
	if json.Unmarshal(body, &payload) == nil && payload.Status != "" {
		if !strings.EqualFold(payload.Status, string(model.StatusUp)) {
			return model.StatusDown
		}
	}
	return model.StatusUp
}
