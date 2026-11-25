package portals_test

import (
	"testing"

	"github.com/jobtex-finder/backend/internal/portals"
)

func TestPortalDirectoryExceeds200AndDistinguishesSupportTiers(t *testing.T) {
	dir := portals.DefaultPortalDirectory()
	if len(dir) < 200 {
		t.Fatalf("expected >= 200 global portals in registry, got %d", len(dir))
	}
	seen := map[string]bool{}
	tiers := map[string]int{}
	for _, p := range dir {
		if seen[p.Name] {
			t.Fatalf("duplicate portal name in registry: %s", p.Name)
		}
		seen[p.Name] = true
		tiers[p.ApplicationAutoSupport]++
	}
	if tiers["fully_supported"] == 0 || tiers["manual_assisted"] == 0 || tiers["requires_auth"] == 0 || tiers["search_only"] == 0 {
		t.Fatalf("expected honest distribution across support tiers, got %+v", tiers)
	}

	// Verify deterministic duplicate vacancy fingerprinting
	fp1 := portals.ComputeVacancyFingerprint("AlpineSec GmbH", "Cloud Security Engineer", "Munich", "EXT-1", "https://example.com/1", "desc")
	fp2 := portals.ComputeVacancyFingerprint("alpinesec gmbh", "cloud security engineer", "munich", "ext-1", "https://example.com/1", "desc")
	if fp1 != fp2 {
		t.Fatal("expected normalized fingerprints to match for duplicate vacancies")
	}
}
