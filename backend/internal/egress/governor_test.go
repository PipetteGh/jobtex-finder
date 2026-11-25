package egress

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestGovernorProfilesAndStatus(t *testing.T) {
	gov := NewGovernor("balanced")
	st := gov.Status()
	prof := st["profile"].(Profile)
	if prof.Name != "balanced" || prof.RPS != 5 {
		t.Fatalf("expected balanced profile, got %+v", prof)
	}

	if _, err := gov.SetProfile("nonexistent"); err == nil {
		t.Fatal("expected error for unknown profile")
	}
	p, err := gov.SetProfile("quiet")
	if err != nil || p.Name != "quiet" || p.MaxPerHost != 1 {
		t.Fatalf("expected quiet profile with MaxPerHost=1, got %+v err=%v", p, err)
	}
	if _, err := gov.SetProfile("off"); err != nil {
		t.Fatalf("SetProfile(off) failed: %v", err)
	}
}

func TestGovernorRetries429AndTracksHostStats(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := hits.Add(1)
		if n == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	gov := NewGovernor("aggressive")
	// Speed up base retry delay for fast deterministic test
	gov.mu.Lock()
	gov.profile.BaseDelay = 25 * time.Millisecond
	gov.profile.MaxDelay = 100 * time.Millisecond
	gov.mu.Unlock()

	client := &http.Client{Transport: gov.WrapTransport(http.DefaultTransport)}
	resp, err := client.Get(srv.URL + "/jobs")
	if err != nil {
		t.Fatalf("GET failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected HTTP 200 after 429 retry, got %d", resp.StatusCode)
	}
	if hits.Load() != 2 {
		t.Fatalf("expected 2 server hits (initial 429 + retry), got %d", hits.Load())
	}

	st := gov.Status()
	hostStats := st["host_stats"].([]HostStats)
	if len(hostStats) != 1 {
		t.Fatalf("expected 1 tracked host, got %d", len(hostStats))
	}
	if hostStats[0].RequestsSent < 2 || hostStats[0].RateLimited != 1 || hostStats[0].Retries != 1 {
		t.Fatalf("unexpected host stats: %+v", hostStats[0])
	}
}
