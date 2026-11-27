package gmailotp

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"html"
	"io"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const defaultGmailIMAPAddr = "imap.gmail.com:993"

// NormalizeGmailAppPassword strips whitespace from Google's 16-character App Password format ("abcd efgh ijkl mnop").
func NormalizeGmailAppPassword(raw string) string {
	return strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(raw), " ", ""), "\t", "")
}

func imapQuote(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return `"` + s + `"`
}

type imapClient struct {
	conn   net.Conn
	reader *bufio.Reader
	seq    int
}

func dialIMAP(ctx context.Context, addr string) (*imapClient, error) {
	if strings.TrimSpace(addr) == "" {
		addr = defaultGmailIMAPAddr
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = "imap.gmail.com"
	}
	dialer := &net.Dialer{Timeout: 12 * time.Second}
	rawConn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("connect to %s: %w", addr, err)
	}
	tlsConn := tls.Client(rawConn, &tls.Config{
		ServerName: host,
		MinVersion: tls.VersionTLS12,
	})
	if deadline, ok := ctx.Deadline(); ok {
		_ = tlsConn.SetDeadline(deadline)
	} else {
		_ = tlsConn.SetDeadline(time.Now().Add(20 * time.Second))
	}
	if err := tlsConn.HandshakeContext(ctx); err != nil {
		_ = rawConn.Close()
		return nil, fmt.Errorf("TLS handshake with %s failed: %w", addr, err)
	}
	c := &imapClient{
		conn:   tlsConn,
		reader: bufio.NewReaderSize(tlsConn, 64*1024),
	}
	greeting, err := c.readLine()
	if err != nil {
		_ = tlsConn.Close()
		return nil, fmt.Errorf("read IMAP greeting: %w", err)
	}
	if !strings.HasPrefix(strings.ToUpper(greeting), "* OK") {
		_ = tlsConn.Close()
		return nil, fmt.Errorf("unexpected IMAP greeting: %s", greeting)
	}
	return c, nil
}

func (c *imapClient) Close() {
	if c.conn != nil {
		_ = c.conn.Close()
	}
}

func (c *imapClient) readLine() (string, error) {
	line, err := c.reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

var reLiteralSize = regexp.MustCompile(`\{(\d+)\}$`)

func (c *imapClient) cmd(command string) ([]string, string, error) {
	c.seq++
	tag := fmt.Sprintf("J%04d", c.seq)
	if _, err := fmt.Fprintf(c.conn, "%s %s\r\n", tag, command); err != nil {
		return nil, "", err
	}
	var lines []string
	for {
		line, err := c.readLine()
		if err != nil {
			return lines, "", err
		}
		if strings.HasPrefix(line, tag+" ") {
			status := strings.TrimPrefix(line, tag+" ")
			if strings.HasPrefix(strings.ToUpper(status), "OK") {
				return lines, status, nil
			}
			return lines, status, errors.New(status)
		}
		lines = append(lines, line)
		if m := reLiteralSize.FindStringSubmatch(line); len(m) == 2 {
			size, _ := strconv.Atoi(m[1])
			if size > 0 && size <= 2*1024*1024 {
				buf := make([]byte, size)
				if _, err := io.ReadFull(c.reader, buf); err != nil {
					return lines, "", err
				}
				lines = append(lines, string(buf))
			}
		}
	}
}

var reExistsCount = regexp.MustCompile(`(?i)^\*\s+(\d+)\s+EXISTS\b`)

// TestGmailIMAP verifies TLS IMAP credentials against imap.gmail.com:993 and returns INBOX message count.
func TestGmailIMAP(ctx context.Context, email, appPassword string) (int, error) {
	email = strings.TrimSpace(email)
	pass := NormalizeGmailAppPassword(appPassword)
	if email == "" || !strings.Contains(email, "@") {
		return 0, errors.New("valid Gmail address is required")
	}
	if len(pass) < 8 {
		return 0, errors.New("16-character Google App Password is required")
	}
	c, err := dialIMAP(ctx, defaultGmailIMAPAddr)
	if err != nil {
		return 0, err
	}
	defer c.Close()

	if _, _, err := c.cmd("LOGIN " + imapQuote(email) + " " + imapQuote(pass)); err != nil {
		return 0, errors.New("Gmail rejected IMAP login — ensure 2-Step Verification is enabled and use a 16-character Google App Password (myaccount.google.com/apppasswords)")
	}
	lines, _, err := c.cmd(`SELECT "INBOX"`)
	if err != nil {
		return 0, fmt.Errorf("failed to select INBOX: %w", err)
	}
	_, _, _ = c.cmd("LOGOUT")

	msgCount := 0
	for _, l := range lines {
		if m := reExistsCount.FindStringSubmatch(l); len(m) == 2 {
			msgCount, _ = strconv.Atoi(m[1])
		}
	}
	return msgCount, nil
}

// FetchLatestApplicationOTP checks Gmail INBOX via TLS IMAP for a recent job application OTP/security code.
// It strictly matches employerHint (never stealing another employer's Greenhouse security code) and skips any code in excludeCodes.
func FetchLatestApplicationOTP(ctx context.Context, email, appPassword, employerHint string, since time.Time, excludeCodes map[string]bool) (string, string, error) {
	email = strings.TrimSpace(email)
	pass := NormalizeGmailAppPassword(appPassword)
	if email == "" || pass == "" {
		return "", "", errors.New("gmail IMAP credentials not configured")
	}
	c, err := dialIMAP(ctx, defaultGmailIMAPAddr)
	if err != nil {
		return "", "", err
	}
	defer c.Close()

	if _, _, err := c.cmd("LOGIN " + imapQuote(email) + " " + imapQuote(pass)); err != nil {
		return "", "", fmt.Errorf("gmail IMAP login failed: %w", err)
	}
	defer func() { _, _, _ = c.cmd("LOGOUT") }()

	if _, _, err := c.cmd(`SELECT "INBOX"`); err != nil {
		return "", "", fmt.Errorf("select INBOX failed: %w", err)
	}

	sinceDate := since.UTC().Add(-24 * time.Hour).Format("02-Jan-2006")
	searchLines, _, err := c.cmd("SEARCH SINCE " + sinceDate)
	if err != nil {
		return "", "", fmt.Errorf("IMAP search failed: %w", err)
	}

	var seqNums []int
	for _, l := range searchLines {
		if strings.HasPrefix(strings.ToUpper(l), "* SEARCH") {
			fields := strings.Fields(strings.TrimPrefix(l, "* SEARCH"))
			for _, f := range fields {
				if n, err := strconv.Atoi(f); err == nil && n > 0 {
					seqNums = append(seqNums, n)
				}
			}
		}
	}
	if len(seqNums) == 0 {
		return "", "", nil
	}

	cutoff := since.Add(-120 * time.Second)
	start := len(seqNums) - 1
	checked := 0
	var fallbackCode, fallbackSubject string
	for i := start; i >= 0 && checked < 25; i-- {
		checked++
		seq := seqNums[i]
		hdrLines, _, err := c.cmd(fmt.Sprintf("FETCH %d (BODY.PEEK[HEADER.FIELDS (FROM SUBJECT DATE CONTENT-TRANSFER-ENCODING)])", seq))
		if err != nil {
			continue
		}
		rawHdr := joinFetchPayload(hdrLines)
		from, subject, dateStr, cte := parseBasicHeaders(rawHdr)
		if dateStr != "" {
			if msgTime, err := mail.ParseDate(dateStr); err == nil && msgTime.Before(cutoff) {
				continue
			}
		}
		score := scoreApplicationOTPEmail(from, subject, employerHint)
		if score <= 0 {
			continue
		}
		bodyLines, _, err := c.cmd(fmt.Sprintf("FETCH %d (BODY.PEEK[TEXT])", seq))
		if err != nil {
			continue
		}
		rawBody := joinFetchPayload(bodyLines)
		plainBody := decodeEmailBody(rawBody, cte)
		if code := ExtractOTPCode(subject, plainBody); code != "" {
			if excludeCodes != nil && excludeCodes[code] {
				continue
			}
			// Score >= 4 means BOTH ATS/OTP signal AND exact employer match — return immediately!
			if score >= 4 || (strings.TrimSpace(employerHint) == "" && score >= 2) {
				return code, subject, nil
			}
			if fallbackCode == "" && score >= 2 {
				fallbackCode = code
				fallbackSubject = subject
			}
		}
	}
	if fallbackCode != "" {
		return fallbackCode, fallbackSubject, nil
	}
	return "", "", nil
}

func joinFetchPayload(lines []string) string {
	var parts []string
	for _, l := range lines {
		trim := strings.TrimSpace(l)
		if trim == "" || trim == ")" || strings.HasPrefix(trim, "* ") {
			continue
		}
		parts = append(parts, l)
	}
	return strings.Join(parts, "\n")
}

func parseBasicHeaders(raw string) (from, subject, dateStr, cte string) {
	unfolded := regexp.MustCompile(`\r?\n[ \t]+`).ReplaceAllString(raw, " ")
	dec := new(mime.WordDecoder)
	for _, line := range strings.Split(unfolded, "\n") {
		idx := strings.IndexByte(line, ':')
		if idx <= 0 {
			continue
		}
		k := strings.ToLower(strings.TrimSpace(line[:idx]))
		v := strings.TrimSpace(line[idx+1:])
		if decoded, err := dec.DecodeHeader(v); err == nil && decoded != "" {
			v = decoded
		}
		switch k {
		case "from":
			from = v
		case "subject":
			subject = v
		case "date":
			dateStr = v
		case "content-transfer-encoding":
			cte = strings.ToLower(v)
		}
	}
	return
}

var (
	reSubjectEmployer = regexp.MustCompile(`(?i)(?:application\s+(?:to|at|for|with)|applying\s+(?:to|at|for))\s+([^\r\n|]{2,60})`)
	reNonAlnum        = regexp.MustCompile(`[^a-z0-9]+`)
)

func compactAlnum(s string) string {
	return reNonAlnum.ReplaceAllString(strings.ToLower(strings.TrimSpace(s)), "")
}

func significantEmployerTokens(s string) []string {
	stop := map[string]bool{
		"the": true, "and": true, "for": true, "inc": true, "ltd": true, "llc": true, "gmbh": true,
		"ag": true, "bv": true, "se": true, "ab": true, "as": true, "oy": true, "group": true,
		"english": true, "europe": true, "global": true, "international": true, "careers": true,
		"jobs": true, "hiring": true, "team": true, "your": true, "application": true,
	}
	raw := reNonAlnum.Split(strings.ToLower(strings.TrimSpace(s)), -1)
	var out []string
	for _, tok := range raw {
		if tok == "" || stop[tok] {
			continue
		}
		// Keep short alphanumeric brand names like "n26" or "ai" only if >=3 chars (or contains a digit)
		hasDigit := false
		for _, r := range tok {
			if r >= '0' && r <= '9' {
				hasDigit = true
				break
			}
		}
		if len(tok) >= 3 || (len(tok) >= 2 && hasDigit) {
			out = append(out, tok)
		}
	}
	return out
}

func employerMatchesEmail(from, subject, employerHint string) (matched bool, foreignEmployer bool) {
	emp := strings.TrimSpace(employerHint)
	if emp == "" {
		return false, false
	}
	hay := strings.ToLower(from + " " + subject)
	hayCompact := compactAlnum(hay)
	empCompact := compactAlnum(emp)
	empTokens := significantEmployerTokens(emp)

	// 1. Direct token match from employerHint -> email From/Subject (e.g. "deliveroo", "n26", "quince", "wolt")
	for _, tok := range empTokens {
		if strings.Contains(hay, tok) || (len(tok) >= 4 && strings.Contains(hayCompact, tok)) {
			return true, false
		}
	}

	// 2. Reverse match: check explicit employer named in subject (e.g. "Security code for your application to CoreWeave Europe" vs hint "Coreweaveu" or "Anduril Industries" vs "Andurilindustries")
	if m := reSubjectEmployer.FindStringSubmatch(subject); len(m) == 2 {
		subjEmp := strings.TrimRight(strings.TrimSpace(m[1]), ".!?,:-")
		subjTokens := significantEmployerTokens(subjEmp)
		for _, st := range subjTokens {
			if len(st) >= 4 && strings.Contains(empCompact, st) {
				return true, false
			}
			for _, et := range empTokens {
				if len(st) >= 4 && len(et) >= 4 && (strings.HasPrefix(et, st) || strings.HasPrefix(st, et)) {
					return true, false
				}
			}
		}
		// Subject explicitly named a DIFFERENT employer (e.g. Fanatics / FeverUp / Cognite while we want Deliveroo / Quince)!
		if len(subjTokens) > 0 {
			return false, true
		}
	}
	return false, false
}

// scoreApplicationOTPEmail scores how strongly an email matches a job application OTP:
// 0 = unrelated/non-job OR explicitly belongs to a DIFFERENT employer,
// 1 = weak generic OTP, 2 = generic ATS OTP (no foreign employer), 4+ = exact employer + ATS/OTP match.
func scoreApplicationOTPEmail(from, subject, employerHint string) int {
	hay := strings.ToLower(from + " " + subject)
	emp := strings.ToLower(strings.TrimSpace(employerHint))

	// Exclude common non-job personal OTP senders (Stripe Link, Google Account, banking, PayPal) unless employer matches!
	nonJobSenders := []string{"link.com", "your link verification", "accounts.google.com", "google verification", "paypal", "whatsapp", "instagram", "facebook", "bank", "binance", "coinbase account"}
	for _, nj := range nonJobSenders {
		if strings.Contains(hay, nj) && (emp == "" || !strings.Contains(emp, strings.Fields(nj)[0])) {
			return 0
		}
	}

	empMatched, foreignEmp := employerMatchesEmail(from, subject, employerHint)
	// STRICT CROSS-EMPLOYER GUARD: Never steal Fanatics' or Cognite's security code when applying to Deliveroo or Quince!
	if foreignEmp {
		return 0
	}

	score := 0
	// Strong ATS / application-specific signals
	strongSignals := []string{
		"greenhouse", "security code for your application", "confirm your application",
		"application verification", "application code", "ashby", "workable", "lever.co",
		"smartrecruiters", "workday", "icims", "bamboohr", "recruitee", "teamtailor",
		"careers", "recruiting", "talent", "hiring", "jobs@", "no-reply@us.greenhouse",
		"no-reply@greenhouse", "no-reply@eu.greenhouse",
	}
	for _, kw := range strongSignals {
		if strings.Contains(hay, kw) {
			score += 2
			break
		}
	}

	if empMatched {
		score += 3
	}

	// General OTP subject keywords
	otpKeywords := []string{
		"verification code", "security code", "verify your email", "verify your identity",
		"one-time", "otp", "passcode", "confirm you", "kod", "doğrulama", "bestätigungscode",
	}
	hasOTPWord := false
	for _, kw := range otpKeywords {
		if strings.Contains(hay, kw) {
			hasOTPWord = true
			break
		}
	}
	if !hasOTPWord && score < 2 {
		return 0
	}
	if hasOTPWord && score == 0 {
		if strings.Contains(hay, "application") || strings.Contains(hay, "apply") || strings.Contains(hay, "candidate") || strings.Contains(hay, "job") {
			return 2
		}
		return 1
	}
	return score
}

var (
	reHTMLStyle  = regexp.MustCompile(`(?is)<(style|script)[^>]*>.*?</(style|script)>`)
	reHTMLTag    = regexp.MustCompile(`(?s)<[^>]+>`)
	reMultiSpace = regexp.MustCompile(`[ \t]+`)
)

func decodeEmailBody(raw, cte string) string {
	s := raw
	if strings.Contains(cte, "base64") {
		clean := strings.Map(func(r rune) rune {
			if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '+' || r == '/' || r == '=' {
				return r
			}
			return -1
		}, s)
		if b, err := base64.StdEncoding.DecodeString(clean); err == nil && len(b) > 0 {
			s = string(b)
		}
	} else if strings.Contains(cte, "quoted-printable") || strings.Contains(s, "=\r\n") || strings.Contains(s, "=\n") || strings.Contains(s, "=3D") {
		if b, err := io.ReadAll(quotedprintable.NewReader(strings.NewReader(s))); err == nil && len(b) > 0 {
			s = string(b)
		}
	}
	s = reHTMLStyle.ReplaceAllString(s, " ")
	s = strings.NewReplacer("</p>", "\n", "</div>", "\n", "<br>", "\n", "<br/>", "\n", "<br />", "\n", "</td>", "\n", "</tr>", "\n").Replace(s)
	s = reHTMLTag.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	s = reMultiSpace.ReplaceAllString(s, " ")
	return s
}

var (
	reAnchoredCode = []*regexp.Regexp{
		regexp.MustCompile(`(?i)(?:security\s*code|verification\s*code|one[- ]time\s*(?:code|password|passcode)|confirmation\s*code|application\s*code|passcode|your\s*code)\s*(?:is|:|\-|\n|\r|\s){1,24}\b([A-Za-z0-9]{6,8})\b`),
		regexp.MustCompile(`(?i)(?:enter|paste|use)\s+(?:this|the|following)?\s*(?:8[- ]character|6[- ]digit)?\s*(?:security|verification)?\s*code[^A-Za-z0-9]{1,30}\b([A-Za-z0-9]{6,8})\b`),
		regexp.MustCompile(`(?i)\bcode\s*[:\-]\s*([A-Za-z0-9]{6,8})\b`),
	}
	reStandaloneCodeLine = regexp.MustCompile(`^\s*([A-Za-z0-9]{6,8})\s*$`)
	reSixDigitFallback   = regexp.MustCompile(`\b(\d{6})\b`)
)

// ExtractOTPCode extracts a Greenhouse 8-character alphanumeric security code or 6-digit numeric OTP from an email's subject/body.
func ExtractOTPCode(subject, plainBody string) string {
	combined := subject + "\n" + plainBody

	for _, re := range reAnchoredCode {
		matches := re.FindAllStringSubmatch(combined, 5)
		for _, m := range matches {
			if len(m) >= 2 && isValidOTPToken(m[1]) {
				return m[1]
			}
		}
	}

	for _, line := range strings.Split(plainBody, "\n") {
		if m := reStandaloneCodeLine.FindStringSubmatch(line); len(m) == 2 && isValidOTPToken(m[1]) {
			return m[1]
		}
	}

	low := strings.ToLower(combined)
	if strings.Contains(low, "verification") || strings.Contains(low, "security code") || strings.Contains(low, "otp") || strings.Contains(low, "passcode") {
		if m := reSixDigitFallback.FindStringSubmatch(plainBody); len(m) == 2 {
			return m[1]
		}
	}
	return ""
}

var otpNoiseWords = map[string]bool{
	"security": true, "verify": true, "confirm": true, "submit": true,
	"greenhouse": true, "noreply": true, "support": true, "careers": true,
	"please": true, "thanks": true, "regards": true, "account": true,
	"message": true, "privacy": true, "company": true, "website": true,
	"minutes": true, "seconds": true, "entered": true, "request": true,
	"browser": true, "expired": true, "invalid": true, "applied": true,
}

func isValidOTPToken(tok string) bool {
	if len(tok) < 6 || len(tok) > 8 {
		return false
	}
	if otpNoiseWords[strings.ToLower(tok)] {
		return false
	}
	hasDigit := false
	hasUpper := false
	hasLower := false
	for _, r := range tok {
		switch {
		case r >= '0' && r <= '9':
			hasDigit = true
		case r >= 'A' && r <= 'Z':
			hasUpper = true
		case r >= 'a' && r <= 'z':
			hasLower = true
		default:
			return false
		}
	}
	if hasDigit {
		return true
	}
	return len(tok) == 8 && hasUpper && hasLower
}
