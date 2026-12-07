package agents

import "testing"

func TestNormalizeRecognitionDomain(t *testing.T) {
	cases := map[string]string{
		"https://www.Greenhouse.io/jobs/123":    "greenhouse.io",
		"https://jobs.ashbyhq.com/acme/apply":   "jobs.ashbyhq.com",
		"http://WWW.Personio.de/job/456?ref=1":  "personio.de",
		"boards.greenhouse.io/embed/job_app":    "boards.greenhouse.io",
		"  ":                                    "",
	}
	for input, want := range cases {
		if got := normalizeRecognitionDomain(input); got != want {
			t.Errorf("normalizeRecognitionDomain(%q) = %q, want %q", input, got, want)
		}
	}
}
