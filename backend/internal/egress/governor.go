package egress

import (
	"context"
	"fmt"
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Profile controls outbound per-host politeness & rate pacing for job portals and APIs.
type Profile struct {
	Name       string        `json:"name"`
	RPS        float64       `json:"rps"`
	Burst      int           `json:"burst"`
	MaxPerHost int           `json:"max_per_host"`
	MaxGlobal  int           `json:"max_global"`
	Jitter     float64       `json:"jitter"`
	MaxRetries int           `json:"max_retries"`
	BaseDelay  time.Duration `json:"base_delay_ns"`
	MaxDelay   time.Duration `json:"max_delay_ns"`
}

// Profiles enumerates built-in noise/politeness profiles inspired by ARTEX's egress governor.
var Profiles = map[string]Profile{
	"off":        {Name: "off"},
	"quiet":      {Name: "quiet", RPS: 2, Burst: 4, MaxPerHost: 1, MaxGlobal: 8, Jitter: 0.5, MaxRetries: 3, BaseDelay: 2 * time.Second, MaxDelay: 30 * time.Second},
	"balanced":   {Name: "balanced", RPS: 5, Burst: 10, MaxPerHost: 2, MaxGlobal: 16, Jitter: 0.2, MaxRetries: 3, BaseDelay: time.Second, MaxDelay: 20 * time.Second},
	"aggressive": {Name: "aggressive", RPS: 20, Burst: 40, MaxPerHost: 4, MaxGlobal: 32, Jitter: 0.1, MaxRetries: 2, BaseDelay: 500 * time.Millisecond, MaxDelay: 10 * time.Second},
}

// HostStats summarizes pacing metrics for one outbound host.
type HostStats struct {
	Host          string `json:"host"`
	RequestsSent  int64  `json:"requests_sent"`
	Retries       int64  `json:"retries"`
	RateLimited   int64  `json:"rate_limited"`
	InFlight      int    `json:"in_flight"`
	PeakInFlight  int    `json:"peak_in_flight"`
	BackoffActive bool   `json:"backoff_active"`
}

type hostBucket struct {
	slots        chan struct{}
	tokens       float64
	lastRefill   time.Time
	notBefore    time.Time
	sent         int64
	retries      int64
	rateLimited  int64
	inFlight     int
	peakInFlight int
}

// Governor wraps any http.RoundTripper with per-host token-bucket pacing, jitter, concurrency caps, and 429/503 backoff.
type Governor struct {
	mu      sync.Mutex
	profile Profile
	global  chan struct{}
	hosts   map[string]*hostBucket
}

// NewGovernor constructs an egress pacing governor with the requested profile (defaults to "balanced").
func NewGovernor(profileName string) *Governor {
	p, ok := Profiles[strings.ToLower(strings.TrimSpace(profileName))]
	if !ok {
		p = Profiles["balanced"]
	}
	g := &Governor{hosts: map[string]*hostBucket{}}
	g.SetProfile(p.Name)
	return g
}

// SetProfile updates the active pacing profile at runtime without restarting the server.
func (g *Governor) SetProfile(name string) (Profile, error) {
	p, ok := Profiles[strings.ToLower(strings.TrimSpace(name))]
	if !ok {
		return Profile{}, fmt.Errorf("unknown egress profile %q (expected off, quiet, balanced, aggressive)", name)
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.profile = p
	if p.MaxGlobal > 0 {
		g.global = make(chan struct{}, p.MaxGlobal)
	} else {
		g.global = nil
	}
	g.hosts = map[string]*hostBucket{}
	return p, nil
}

// Status returns the active profile and live per-host pacing statistics.
func (g *Governor) Status() map[string]any {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	stats := make([]HostStats, 0, len(g.hosts))
	for h, b := range g.hosts {
		stats = append(stats, HostStats{
			Host:          h,
			RequestsSent:  b.sent,
			Retries:       b.retries,
			RateLimited:   b.rateLimited,
			InFlight:      b.inFlight,
			PeakInFlight:  b.peakInFlight,
			BackoffActive: b.notBefore.After(now),
		})
	}
	return map[string]any{
		"profile":    g.profile,
		"host_stats": stats,
	}
}

// WrapTransport returns an http.RoundTripper governed by g.
func (g *Governor) WrapTransport(base http.RoundTripper) http.RoundTripper {
	if base == nil {
		base = http.DefaultTransport
	}
	return &pacedTransport{gov: g, base: base}
}

type pacedTransport struct {
	gov  *Governor
	base http.RoundTripper
}

func (t *pacedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	t.gov.mu.Lock()
	p := t.gov.profile
	globalSem := t.gov.global
	t.gov.mu.Unlock()

	if p.Name == "off" || p.RPS <= 0 {
		return t.base.RoundTrip(req)
	}

	host := strings.ToLower(req.URL.Hostname())
	canRetry := req.Method == http.MethodGet || req.Method == http.MethodHead || req.Method == http.MethodOptions

	for attempt := 0; ; attempt++ {
		if err := t.gov.acquire(req.Context(), host, p, globalSem); err != nil {
			return nil, err
		}
		resp, err := t.base.RoundTrip(req)
		t.gov.release(host, globalSem)
		if err != nil {
			return nil, err
		}

		if (resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusServiceUnavailable) && canRetry && attempt < p.MaxRetries {
			delay := retryDelay(resp.Header.Get("Retry-After"), p, attempt)
			t.gov.noteBackoff(host, delay)
			_ = resp.Body.Close()
			select {
			case <-req.Context().Done():
				return nil, req.Context().Err()
			case <-time.After(delay):
				continue
			}
		}
		return resp, nil
	}
}

func (g *Governor) acquire(ctx context.Context, host string, p Profile, globalSem chan struct{}) error {
	// Global concurrency gate
	if globalSem != nil {
		select {
		case globalSem <- struct{}{}:
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	g.mu.Lock()
	b, ok := g.hosts[host]
	if !ok {
		b = &hostBucket{
			slots:      make(chan struct{}, maxInt(p.MaxPerHost, 1)),
			tokens:     float64(maxInt(p.Burst, 1)),
			lastRefill: time.Now(),
		}
		g.hosts[host] = b
	}
	slots := b.slots
	g.mu.Unlock()

	// Per-host concurrency gate
	select {
	case slots <- struct{}{}:
	case <-ctx.Done():
		if globalSem != nil {
			<-globalSem
		}
		return ctx.Err()
	}

	// Token bucket + backoff + jitter pacing
	var wait time.Duration
	g.mu.Lock()
	now := time.Now()
	if b.notBefore.After(now) {
		wait = b.notBefore.Sub(now)
	}
	elapsed := now.Sub(b.lastRefill).Seconds()
	b.tokens += elapsed * p.RPS
	if b.tokens > float64(p.Burst) {
		b.tokens = float64(p.Burst)
	}
	b.lastRefill = now
	if b.tokens < 1.0 {
		need := time.Duration(((1.0 - b.tokens) / p.RPS) * float64(time.Second))
		if need > wait {
			wait = need
		}
		b.tokens = 0
	} else {
		b.tokens -= 1.0
	}
	if p.Jitter > 0 && p.RPS > 0 {
		maxJ := time.Duration((p.Jitter / p.RPS) * float64(time.Second))
		if maxJ > 250*time.Millisecond {
			maxJ = 250 * time.Millisecond
		}
		if maxJ > 0 {
			wait += time.Duration(rand.Int64N(int64(maxJ)))
		}
	}
	b.sent++
	b.inFlight++
	if b.inFlight > b.peakInFlight {
		b.peakInFlight = b.inFlight
	}
	g.mu.Unlock()

	if wait > 0 {
		select {
		case <-ctx.Done():
			g.release(host, globalSem)
			return ctx.Err()
		case <-time.After(wait):
		}
	}
	return nil
}

func (g *Governor) release(host string, globalSem chan struct{}) {
	g.mu.Lock()
	if b, ok := g.hosts[host]; ok {
		if b.inFlight > 0 {
			b.inFlight--
		}
		select {
		case <-b.slots:
		default:
		}
	}
	g.mu.Unlock()
	if globalSem != nil {
		select {
		case <-globalSem:
		default:
		}
	}
}

func (g *Governor) noteBackoff(host string, delay time.Duration) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if b, ok := g.hosts[host]; ok {
		b.rateLimited++
		b.retries++
		until := time.Now().Add(delay)
		if until.After(b.notBefore) {
			b.notBefore = until
		}
	}
}

func retryDelay(hdr string, p Profile, attempt int) time.Duration {
	if secs, err := strconv.Atoi(strings.TrimSpace(hdr)); err == nil && secs > 0 {
		d := time.Duration(secs) * time.Second
		if d > p.MaxDelay {
			return p.MaxDelay
		}
		return d
	}
	d := p.BaseDelay << attempt
	if d > p.MaxDelay {
		return p.MaxDelay
	}
	return d
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
