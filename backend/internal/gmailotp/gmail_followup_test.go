package gmailotp

import "testing"

func TestExtractFollowUpActionURL(t *testing.T) {
	htmlBody := `
		<html><body>
		<p>Thank you for starting your application at Acme GmbH. Please click the link below to complete your application and answer two short questions:</p>
		<a href="https://acme.jobs.personio.de/candidate/complete?token=abc123">Complete Your Application</a>
		<p>Follow us on <a href="https://www.linkedin.com/company/acme">LinkedIn</a> or <a href="https://acme.de/unsubscribe">Unsubscribe</a>.</p>
		</body></html>
	`
	if !needsCandidateAction("Action required: Complete your application at Acme GmbH", decodeEmailBody(htmlBody, "")) {
		t.Fatal("expected needsCandidateAction=true")
	}
	got := ExtractFollowUpActionURL(htmlBody, decodeEmailBody(htmlBody, ""))
	want := "https://acme.jobs.personio.de/candidate/complete?token=abc123"
	if got != want {
		t.Fatalf("ExtractFollowUpActionURL() = %q, want %q", got, want)
	}

	// Ensure Stripe checkout / rejection emails are strictly ignored!
	if isCandidateFollowUpHeader("no-reply@company.com", "Unfortunately we are not moving forward with your application") {
		t.Fatal("expected rejection email to be excluded")
	}
	if isCandidateFollowUpHeader("receipts@stripe.com", "Complete your payment") {
		t.Fatal("expected Stripe billing email to be excluded")
	}
	stripeHTML := `<a href="https://checkout.stripe.com/c/pay/cs_live_123">Complete Your Application</a>`
	if got := ExtractFollowUpActionURL(stripeHTML, ""); got != "" {
		t.Fatalf("expected Stripe checkout URL to be blocked, got %q", got)
	}
}
