package candidate

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestPDFExtractionOnRealUploadedCV(t *testing.T) {
	// Locate any real uploaded CV PDF in ../../data/uploads (optional local verification)
	matches, _ := filepath.Glob(filepath.Join("..", "..", "..", "data", "uploads", "*", "*CV*.pdf"))
	if len(matches) == 0 {
		t.Skip("no local uploaded CV PDF present for integration check")
	}
	raw, err := os.ReadFile(matches[0])
	if err != nil {
		t.Fatalf("read sample PDF: %v", err)
	}
	txt, err := ExtractTextFromFile(filepath.Base(matches[0]), raw)
	if err != nil {
		t.Fatalf("ExtractTextFromFile failed: %v", err)
	}
	if len(txt) < 200 {
		t.Fatalf("expected rich extracted PDF text (>=200 chars), got %d chars", len(txt))
	}
	parsed, err := ParseCandidateText(context.Background(), nil, txt, "test_cv_pdf", false)
	if err != nil {
		t.Fatalf("ParseCandidateText failed: %v", err)
	}
	t.Logf("Extracted from %s: name=%q email=%q headline=%q skills=%d exp=%d edu=%d certs=%d",
		filepath.Base(matches[0]), parsed.FullName, parsed.Email, parsed.Headline,
		len(parsed.Skills), len(parsed.Experience), len(parsed.Education), len(parsed.Certifications))
	if parsed.FullName == "" || len(parsed.Skills) == 0 {
		t.Fatalf("expected non-empty FullName and Skills from real CV PDF; got name=%q skills=%d", parsed.FullName, len(parsed.Skills))
	}
}
