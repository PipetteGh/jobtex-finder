package gmailotp

import "testing"

func TestExtractOTPCode(t *testing.T) {
	cases := []struct {
		name    string
		subject string
		body    string
		want    string
	}{
		{
			name:    "Greenhouse 8-char alphanumeric standalone line",
			subject: "Security code for your application to Cloudflare",
			body:    "Paste this code into the security code field on your application:\n\n8xK4mN2p\n\nThis code expires in 30 minutes.",
			want:    "8xK4mN2p",
		},
		{
			name:    "Greenhouse anchored inline code",
			subject: "Verify your application",
			body:    "Your verification code is: Q7R2M9X4. Please enter it to confirm you're a human.",
			want:    "Q7R2M9X4",
		},
		{
			name:    "Numeric 6-digit OTP in HTML email",
			subject: "Your one-time verification code",
			body:    decodeEmailBody("<html><body><p>Use this verification code:</p><div style='font-size:24px'><b>492817</b></div></body></html>", ""),
			want:    "492817",
		},
		{
			name:    "Quoted-printable encoded Greenhouse email",
			subject: "Confirm your application at Datadog",
			body:    decodeEmailBody("Enter this security code:=0D=0A=0D=0Aa3B9kL2z=0D=0A", "quoted-printable"),
			want:    "a3B9kL2z",
		},
		{
			name:    "Ignores plain English words",
			subject: "Thanks for applying",
			body:    "Please confirm your account details on our careers website.",
			want:    "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ExtractOTPCode(tc.subject, tc.body)
			if got != tc.want {
				t.Fatalf("ExtractOTPCode() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestNormalizeGmailAppPassword(t *testing.T) {
	got := NormalizeGmailAppPassword("  abcd efgh ijkl mnop  ")
	if got != "abcdefghijklmnop" {
		t.Fatalf("got %q, want abcdefghijklmnop", got)
	}
}

func TestScoreApplicationOTPEmail(t *testing.T) {
	if s := scoreApplicationOTPEmail("support@link.com", "Your Link verification code: 539 496", "Adyen"); s != 0 {
		t.Fatalf("expected non-job Stripe Link OTP to score 0, got %d", s)
	}
	if s := scoreApplicationOTPEmail("no-reply@us.greenhouse-mail.io", "Security code for your application to Adyen", "Adyen"); s < 4 {
		t.Fatalf("expected exact Greenhouse Adyen OTP to score >= 4, got %d", s)
	}
	// Cross-employer theft MUST score 0!
	if s := scoreApplicationOTPEmail("no-reply@us.greenhouse-mail.io", "Security code for your application to Fanatics Betting & Gaming", "Deliveroo"); s != 0 {
		t.Fatalf("expected foreign employer Fanatics OTP to score 0 for Deliveroo, got %d", s)
	}
	if s := scoreApplicationOTPEmail("no-reply@us.greenhouse-mail.io", "Security code for your application to Cognite - AI for Industry", "Quince"); s != 0 {
		t.Fatalf("expected foreign employer Cognite OTP to score 0 for Quince, got %d", s)
	}
	// Abbreviated / concatenated ATS slugs MUST still match their real employer name!
	if s := scoreApplicationOTPEmail("no-reply@us.greenhouse-mail.io", "Security code for your application to CoreWeave Europe", "Coreweaveu"); s < 4 {
		t.Fatalf("expected CoreWeave Europe OTP to match Coreweaveu with score >= 4, got %d", s)
	}
	if s := scoreApplicationOTPEmail("no-reply@us.greenhouse-mail.io", "Security code for your application to Anduril Industries", "Andurilindustries"); s < 4 {
		t.Fatalf("expected Anduril Industries OTP to match Andurilindustries with score >= 4, got %d", s)
	}
	if s := scoreApplicationOTPEmail("no-reply@us.greenhouse-mail.io", "Security code for your application to N26", "N26"); s < 4 {
		t.Fatalf("expected N26 OTP to match N26 with score >= 4, got %d", s)
	}
}
