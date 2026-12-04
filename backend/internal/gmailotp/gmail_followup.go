package gmailotp

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"html"
	"mime"
	"net/mail"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// FollowUpEmail represents a post-application employer email asking the candidate to click a link or complete a follow-up form.
type FollowUpEmail struct {
	DedupeKey     string    `json:"dedupe_key"`
	MessageID     string    `json:"message_id"`
	From          string    `json:"from"`
	Subject       string    `json:"subject"`
	EmployerGuess string    `json:"employer_guess"`
	ActionURL     string    `json:"action_url"`
	ReceivedAt    time.Time `json:"received_at"`
}

// FetchApplicationFollowUpLinks scans the connected Gmail INBOX (read-only BODY.PEEK) for recent employer emails
// requiring the candidate to click a continuation/confirmation link or complete an additional application form.
func FetchApplicationFollowUpLinks(ctx context.Context, email, appPassword string, since time.Time) ([]FollowUpEmail, error) {
	email = strings.TrimSpace(email)
	pass := NormalizeGmailAppPassword(appPassword)
	if email == "" || pass == "" {
		return nil, errors.New("gmail IMAP credentials not configured")
	}
	c, err := dialIMAP(ctx, defaultGmailIMAPAddr)
	if err != nil {
		return nil, err
	}
	defer c.Close()

	if _, _, err := c.cmd("LOGIN " + imapQuote(email) + " " + imapQuote(pass)); err != nil {
		return nil, fmt.Errorf("gmail IMAP login failed: %w", err)
	}
	defer func() { _, _, _ = c.cmd("LOGOUT") }()

	if _, _, err := c.cmd(`SELECT "INBOX"`); err != nil {
		return nil, fmt.Errorf("select INBOX failed: %w", err)
	}

	// Server-side IMAP subject search finds ALL uncompleted application emails across INBOX
	// regardless of local system clock skew or how many newer confirmation emails arrived afterward!
	searchQueries := []string{
		`SEARCH SUBJECT "Complete your application"`,
		`SEARCH SUBJECT "complete application"`,
		`SEARCH SUBJECT "finish your application"`,
		`SEARCH SUBJECT "continue your application"`,
		`SEARCH SUBJECT "Bewerbung absch"`,
		`SEARCH SUBJECT "action required"`,
		"SEARCH SINCE " + since.UTC().Add(-24*time.Hour).Format("02-Jan-2006"),
	}
	seqSet := map[int]bool{}
	var seqNums []int
	for _, sq := range searchQueries {
		searchLines, _, sErr := c.cmd(sq)
		if sErr != nil {
			continue
		}
		for _, l := range searchLines {
			if strings.HasPrefix(strings.ToUpper(l), "* SEARCH") {
				fields := strings.Fields(strings.TrimPrefix(l, "* SEARCH"))
				for _, f := range fields {
					if n, err := strconv.Atoi(f); err == nil && n > 0 && !seqSet[n] {
						seqSet[n] = true
						seqNums = append(seqNums, n)
					}
				}
			}
		}
	}
	if len(seqNums) == 0 {
		return nil, nil
	}
	// Sort ascending so we iterate newest (highest seq) first
	for i := 0; i < len(seqNums); i++ {
		for j := i + 1; j < len(seqNums); j++ {
			if seqNums[j] < seqNums[i] {
				seqNums[i], seqNums[j] = seqNums[j], seqNums[i]
			}
		}
	}

	var results []FollowUpEmail
	start := len(seqNums) - 1
	checked := 0
	for i := start; i >= 0 && checked < 60; i-- {
		checked++
		seq := seqNums[i]
		hdrLines, _, err := c.cmd(fmt.Sprintf("FETCH %d (BODY.PEEK[HEADER.FIELDS (MESSAGE-ID FROM SUBJECT DATE CONTENT-TRANSFER-ENCODING)])", seq))
		if err != nil {
			continue
		}
		rawHdr := joinFetchPayload(hdrLines)
		msgID, from, subject, dateStr, cte := parseFollowUpHeaders(rawHdr)
		var msgTime time.Time
		if dateStr != "" {
			if parsedT, pErr := mail.ParseDate(dateStr); pErr == nil {
				msgTime = parsedT
			}
		}
		if !isCandidateFollowUpHeader(from, subject) {
			continue
		}
		bodyLines, _, err := c.cmd(fmt.Sprintf("FETCH %d (BODY.PEEK[TEXT])", seq))
		if err != nil {
			continue
		}
		rawBody := joinFetchPayload(bodyLines)
		decodedHTML := decodeRawEmailForLinks(rawBody, cte)
		plainBody := decodeEmailBody(rawBody, cte)

		if !needsCandidateAction(subject, plainBody) {
			continue
		}
		actionURL := ExtractFollowUpActionURL(decodedHTML, plainBody)
		if actionURL == "" {
			continue
		}
		sum := sha256.Sum256([]byte(strings.TrimSpace(msgID) + "|" + actionURL))
		results = append(results, FollowUpEmail{
			DedupeKey:     hex.EncodeToString(sum[:12]),
			MessageID:     msgID,
			From:          from,
			Subject:       subject,
			EmployerGuess: guessEmployerFromHeader(from, subject),
			ActionURL:     actionURL,
			ReceivedAt:    msgTime,
		})
	}
	return results, nil
}

func parseFollowUpHeaders(raw string) (msgID, from, subject, dateStr, cte string) {
	dec := new(mime.WordDecoder)
	decodeRFC2047 := func(v string) string {
		if d, err := dec.DecodeHeader(v); err == nil && d != "" {
			return d
		}
		return v
	}
	unfolded := regexp.MustCompile(`\r?\n[ \t]+`).ReplaceAllString(raw, " ")
	for _, line := range strings.Split(unfolded, "\n") {
		idx := strings.IndexByte(line, ':')
		if idx <= 0 {
			continue
		}
		k := strings.ToLower(strings.TrimSpace(line[:idx]))
		v := strings.TrimSpace(line[idx+1:])
		switch k {
		case "message-id":
			msgID = v
		case "from":
			from = decodeRFC2047(v)
		case "subject":
			subject = decodeRFC2047(v)
		case "date":
			dateStr = v
		case "content-transfer-encoding":
			cte = strings.ToLower(v)
		}
	}
	return
}

func isCandidateFollowUpHeader(from, subject string) bool {
	hay := strings.ToLower(from + " " + subject)
	// Never touch personal billing/payment/social/security emails or job rejection emails
	exclude := []string{
		"stripe.com", "link.com", "paypal", "accounts.google.com", "bank", "invoice", "receipt",
		"unfortunately", "not moving forward", "decided not to proceed", "other candidates",
		"regret to inform", "absage", "leider", "newsletter", "job alert", "new jobs for you",
		"security code for your application", // handled by instant OTP flow!
	}
	for _, ex := range exclude {
		if strings.Contains(hay, ex) {
			return false
		}
	}
	positive := []string{
		"application", "apply", "candidate", "position", "role", "career", "recruiting", "talent",
		"hiring", "bewerbung", "sollicitatie", "ansøgning", "ansökan", "başvuru", "questionnaire",
		"assessment", "next step", "complete your", "continue your", "finish your", "confirm your",
		"greenhouse", "ashby", "workable", "lever", "personio", "softgarden", "recruitee", "teamtailor", "workday",
	}
	for _, p := range positive {
		if strings.Contains(hay, p) {
			return true
		}
	}
	return false
}

func needsCandidateAction(subject, plainBody string) bool {
	hay := strings.ToLower(subject + "\n" + plainBody)
	// Reject pure rejection emails
	if strings.Contains(hay, "unfortunately") && (strings.Contains(hay, "not moving forward") || strings.Contains(hay, "not to move forward") || strings.Contains(hay, "other candidates")) {
		return false
	}
	// Must explicitly invite the candidate to click a link / complete / continue / confirm / fill out additional info
	actionPhrases := []string{
		"complete your application", "continue your application", "finish your application",
		"finalize your application", "submit your application", "confirm your application",
		"verify your application", "confirm your email address", "click here to continue",
		"click the link below to complete", "additional questions", "additional information",
		"fill out the", "complete the form", "complete your profile", "next step in your application",
		"action required", "please complete", "bewerbung abschließen", "bewerbung vervollständigen",
		"bewerbung bestätigen", "sollicitatie afronden", "sollicitatie voltooien",
		"fuldfør din ansøgning", "başvurunuzu tamamlayın",
	}
	for _, ap := range actionPhrases {
		if strings.Contains(hay, ap) {
			return true
		}
	}
	return false
}

func decodeRawEmailForLinks(raw, cte string) string {
	s := raw
	if strings.Contains(cte, "quoted-printable") || strings.Contains(s, "=\r\n") || strings.Contains(s, "=\n") || strings.Contains(s, "=3D") {
		s = strings.ReplaceAll(s, "=\r\n", "")
		s = strings.ReplaceAll(s, "=\n", "")
		s = strings.ReplaceAll(s, "=3D", "=")
		s = strings.ReplaceAll(s, "=3d", "=")
		s = strings.ReplaceAll(s, "=26", "&")
		s = strings.ReplaceAll(s, "=3F", "?")
		s = strings.ReplaceAll(s, "=3f", "?")
	}
	return html.UnescapeString(s)
}

var (
	reAnchorLink = regexp.MustCompile(`(?is)<a[^>]+href=["'](https?://[^"'\s<>]+)["'][^>]*>(.*?)</a>`)
	rePlainURL   = regexp.MustCompile(`https?://[^\s<>"'()]+`)
	reStripTags  = regexp.MustCompile(`(?s)<[^>]+>`)
)

// ExtractFollowUpActionURL finds the highest-confidence application continuation/confirmation link in an email,
// strictly rejecting unsubscribe, social media, privacy, image, and payment checkout URLs.
func ExtractFollowUpActionURL(decodedHTML, plainBody string) string {
	isBlockedLink := func(rawU, anchorText string) bool {
		lu := strings.ToLower(strings.TrimSpace(rawU))
		la := strings.ToLower(strings.TrimSpace(anchorText))
		if lu == "" || len(lu) > 1200 {
			return true
		}
		parsed, err := url.Parse(lu)
		if err != nil || !strings.Contains(parsed.Hostname(), ".") {
			return true
		}
		badHostOrPath := []string{
			"unsubscribe", "optout", "opt-out", "privacy", "privacypolicy", "terms", "cookie",
			"linkedin.com", "instagram.com", "facebook.com", "twitter.com", "x.com/", "youtube.com",
			"tiktok.com", "glassdoor.com", "checkout.stripe.com", "pay.stripe.com", "paypal.com",
			"paddle.com", "mailto:", ".png", ".jpg", ".jpeg", ".gif", ".svg", ".css", ".ico",
			"fonts.googleapis.com", "w3.org", "track.click", "help.", "support.",
		}
		for _, b := range badHostOrPath {
			if strings.Contains(lu, b) {
				return true
			}
		}
		badAnchor := []string{"unsubscribe", "privacy", "terms", "linkedin", "instagram", "facebook", "twitter", "view more jobs", "back to job post", "track your application"}
		for _, ba := range badAnchor {
			if strings.Contains(la, ba) {
				return true
			}
		}
		return false
	}

	scoreLink := func(rawU, anchorText string) int {
		lu := strings.ToLower(rawU)
		la := strings.ToLower(anchorText)
		score := 1
		if regexp.MustCompile(`complete|continue|finish|confirm|verify|questionnaire|application|apply|form|profile|next step|abschließen|bestätigen|voltooien`).MatchString(la) {
			score += 5
		}
		if regexp.MustCompile(`apply|application|candidate|complete|continue|confirm|verify|questionnaire|form|token|greenhouse|ashby|workable|lever|personio|softgarden|recruitee|teamtailor|workday|smartrecruiters`).MatchString(lu) {
			score += 3
		}
		return score
	}

	bestURL := ""
	bestScore := 0

	// 1. Prefer HTML <a href="..."> buttons/links with explicit action anchor text
	for _, m := range reAnchorLink.FindAllStringSubmatch(decodedHTML, 30) {
		u := strings.TrimRight(strings.TrimSpace(m[1]), ".,;)")
		anchor := strings.TrimSpace(reStripTags.ReplaceAllString(m[2], " "))
		if isBlockedLink(u, anchor) {
			continue
		}
		sc := scoreLink(u, anchor)
		if sc > bestScore {
			bestScore = sc
			bestURL = u
		}
	}

	// 2. Fallback to plain-text URLs if no HTML anchor matched
	if bestURL == "" {
		for _, u := range rePlainURL.FindAllString(plainBody, 20) {
			u = strings.TrimRight(strings.TrimSpace(u), ".,;)")
			if isBlockedLink(u, "") {
				continue
			}
			sc := scoreLink(u, "")
			if sc > bestScore {
				bestScore = sc
				bestURL = u
			}
		}
	}
	if bestScore < 3 {
		return ""
	}
	return bestURL
}

func guessEmployerFromHeader(from, subject string) string {
	if idx := strings.Index(from, "<"); idx > 0 {
		name := strings.Trim(strings.TrimSpace(from[:idx]), `"`)
		if name != "" && !strings.EqualFold(name, "no-reply") && !strings.EqualFold(name, "noreply") {
			return name
		}
	}
	if m := regexp.MustCompile(`(?i)(?:at|to|with|bei|bij)\s+([A-Z][A-Za-z0-9 &.-]{2,35})`).FindStringSubmatch(subject); len(m) == 2 {
		return strings.TrimSpace(m[1])
	}
	return "Employer"
}
