package skills

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

var validSlugRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{1,62}$`)

// SkillUsageStat aggregates real runtime invocations per skill.
type SkillUsageStat struct {
	Slug     string     `json:"slug"`
	Calls    int        `json:"calls"`
	Tasks    int        `json:"tasks"`
	Agents   []string   `json:"agents"`
	LastUsed *time.Time `json:"last_used,omitempty"`
}

// SkillCallEntry represents one recent skill invocation record.
type SkillCallEntry struct {
	ID        string    `json:"id"`
	Slug      string    `json:"slug"`
	AgentRole string    `json:"agent_role"`
	TaskID    string    `json:"task_id,omitempty"`
	IntentID  string    `json:"intent_id,omitempty"`
	ArgsLen   int       `json:"args_len"`
	Found     bool      `json:"found"`
	CreatedAt time.Time `json:"created_at"`
}

// SkillGap summarizes missing skills agents requested that are not yet installed.
type SkillGap struct {
	Slug     string     `json:"slug"`
	Misses   int        `json:"misses"`
	Agents   []string   `json:"agents"`
	LastSeen *time.Time `json:"last_seen,omitempty"`
}

// InvokeResult returns the resolved playbook content, available references, and whether the skill resolved cleanly.
type InvokeResult struct {
	Slug       string   `json:"slug"`
	Found      bool     `json:"found"`
	Content    string   `json:"content"`
	References []string `json:"references"`
	SHA256     string   `json:"sha256"`
}

// AllAgentRoles enumerates Jobtex-Finder agent roles for per-role skill visibility toggles.
var AllAgentRoles = []string{
	"main_brain",
	"goal_agent",
	"planner",
	"job_discovery",
	"job_analysis",
	"cv_intelligence",
	"cover_letter",
	"browser_automation",
	"qa_worker",
	"auditor",
	"interview_prep",
}

// ListFiles enumerates SKILL.md and any reference/supporting files inside an installed skill directory.
func (s *Service) ListFiles(slug string) ([]string, error) {
	dir, err := s.resolveSkillDir(slug)
	if err != nil {
		return nil, err
	}
	var out []string
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if p == dir {
			return nil
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			out = append(out, rel+"/")
		} else {
			out = append(out, rel)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(out)
	return out, nil
}

// ReadFile safely reads a single UTF-8 file confined inside skills/<slug>/.
func (s *Service) ReadFile(slug, relPath string) (string, error) {
	full, err := s.resolveSkillFile(slug, relPath)
	if err != nil {
		return "", err
	}
	raw, err := os.ReadFile(full)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// WriteFile safely updates a file inside skills/<slug>/ after static security scanning, then re-pins SHA-256.
func (s *Service) WriteFile(ctx context.Context, slug, relPath, content string) (*SkillRecord, error) {
	if status, findings := scanSkillContent(content); status == "blocked" {
		return nil, fmt.Errorf("blocked by security policy: %s", strings.Join(findings, "; "))
	}
	full, err := s.resolveSkillFile(slug, relPath)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		return nil, err
	}
	return s.syncSingleDiskSkill(ctx, slug)
}

// CreateCustomSkill authors a brand-new on-disk skill folder under s.skillDir/<slug>/SKILL.md.
func (s *Service) CreateCustomSkill(ctx context.Context, slug, name, description, body string) (*SkillRecord, error) {
	slug = strings.ToLower(strings.TrimSpace(slug))
	if !validSlugRe.MatchString(slug) {
		return nil, errors.New("slug must match ^[a-z0-9][a-z0-9_-]{1,62}$")
	}
	if strings.TrimSpace(name) == "" {
		name = slug
	}
	if strings.TrimSpace(description) == "" {
		description = "Custom operator skill playbook."
	}
	content := strings.TrimSpace(body)
	if !strings.HasPrefix(content, "---") {
		content = fmt.Sprintf("---\nname: %s\ndescription: %s\nlicense: MIT\n---\n\n%s\n", name, description, content)
	}
	if status, findings := scanSkillContent(content); status == "blocked" {
		return nil, fmt.Errorf("skill blocked by static security analysis: %s", strings.Join(findings, "; "))
	}
	targetDir := filepath.Join(s.skillDir, slug)
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(targetDir, "SKILL.md"), []byte(content), 0o644); err != nil {
		return nil, err
	}
	return s.syncSingleDiskSkill(ctx, slug)
}

// UploadSkillArchive accepts either a raw .md file (SKILL.md) or a .zip bundle, validates zip-slip & static security rules, and installs it.
func (s *Service) UploadSkillArchive(ctx context.Context, filename string, data []byte) (*SkillRecord, error) {
	if len(data) == 0 {
		return nil, errors.New("uploaded skill file is empty")
	}
	if len(data) > 10*1024*1024 {
		return nil, errors.New("skill archive exceeds 10 MiB limit")
	}
	lower := strings.ToLower(strings.TrimSpace(filename))

	// Direct Markdown SKILL.md upload
	if strings.HasSuffix(lower, ".md") {
		text := string(data)
		if status, findings := scanSkillContent(text); status == "blocked" {
			return nil, fmt.Errorf("uploaded skill blocked by security scan: %s", strings.Join(findings, "; "))
		}
		base := strings.TrimSuffix(filepath.Base(lower), ".md")
		name, desc := parseSkillFrontmatter(text, base)
		slug := sanitizeSlug(name)
		if slug == "" || slug == "skill" {
			slug = sanitizeSlug(base)
		}
		return s.CreateCustomSkill(ctx, slug, name, desc, text)
	}

	// ZIP bundle upload (pure Go archive/zip with zip-slip, encryption & static security checks)
	if !strings.HasSuffix(lower, ".zip") {
		return nil, errors.New("upload must be a .md (SKILL.md) or .zip skill archive")
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("invalid zip archive: %w", err)
	}

	type stagedFile struct {
		rel  string
		body []byte
	}
	var files []stagedFile
	var hasSkillMD bool
	var totalBytes int64

	// Strip optional single top-level wrapper folder (e.g. my-skill/SKILL.md -> SKILL.md)
	var rawEntries []*zip.File
	topPrefixes := map[string]bool{}
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		clean := path.Clean(strings.ReplaceAll(f.Name, "\\", "/"))
		if strings.HasPrefix(clean, "__MACOSX/") || path.Base(clean) == ".DS_Store" {
			continue
		}
		if f.Flags&0x1 != 0 {
			return nil, fmt.Errorf("encrypted zip archive rejected (%s)", f.Name)
		}
		if strings.HasPrefix(clean, "/") || strings.HasPrefix(clean, "../") || strings.Contains(clean, "/../") || clean == ".." {
			return nil, fmt.Errorf("zip-slip path traversal rejected (%s)", f.Name)
		}
		parts := strings.Split(clean, "/")
		if len(parts) > 1 {
			topPrefixes[parts[0]] = true
		} else {
			topPrefixes[""] = true
		}
		rawEntries = append(rawEntries, f)
	}
	stripTop := ""
	if len(topPrefixes) == 1 {
		for k := range topPrefixes {
			if k != "" {
				stripTop = k + "/"
			}
		}
	}

	for _, f := range rawEntries {
		clean := path.Clean(strings.ReplaceAll(f.Name, "\\", "/"))
		rel := strings.TrimPrefix(clean, stripTop)
		if rel == "" || strings.HasPrefix(rel, "../") || strings.HasPrefix(rel, "/") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, fmt.Errorf("unable to extract %s (use Store or Deflate compression): %w", rel, err)
		}
		buf, err := io.ReadAll(io.LimitReader(rc, 2*1024*1024))
		_ = rc.Close()
		if err != nil {
			return nil, err
		}
		totalBytes += int64(len(buf))
		if totalBytes > 15*1024*1024 {
			return nil, errors.New("extracted skill archive exceeds 15 MiB limit")
		}
		if status, findings := scanSkillContent(string(buf)); status == "blocked" {
			return nil, fmt.Errorf("archive file %s blocked by security scan: %s", rel, strings.Join(findings, "; "))
		}
		if strings.EqualFold(rel, "SKILL.md") {
			rel = "SKILL.md"
			hasSkillMD = true
		}
		files = append(files, stagedFile{rel: rel, body: buf})
	}
	if !hasSkillMD {
		return nil, errors.New("zip archive must contain a SKILL.md playbook at its root")
	}

	var skillMDText string
	for _, f := range files {
		if f.rel == "SKILL.md" {
			skillMDText = string(f.body)
			break
		}
	}
	fallbackSlug := strings.TrimSuffix(filepath.Base(lower), ".zip")
	if stripTop != "" {
		fallbackSlug = strings.TrimSuffix(stripTop, "/")
	}
	name, _ := parseSkillFrontmatter(skillMDText, fallbackSlug)
	slug := sanitizeSlug(name)
	if !validSlugRe.MatchString(slug) {
		slug = sanitizeSlug(fallbackSlug)
	}
	if !validSlugRe.MatchString(slug) {
		slug = "uploaded-skill-" + fmt.Sprintf("%d", time.Now().Unix())
	}

	targetDir := filepath.Join(s.skillDir, slug)
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return nil, err
	}
	for _, f := range files {
		dst := filepath.Join(targetDir, filepath.FromSlash(f.rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(dst, f.body, 0o644); err != nil {
			return nil, err
		}
	}
	return s.syncSingleDiskSkill(ctx, slug)
}

// DeleteSkill removes an on-disk skill folder and its registry & visibility rows.
func (s *Service) DeleteSkill(ctx context.Context, slug string) error {
	dir, err := s.resolveSkillDir(slug)
	if err == nil {
		_ = os.RemoveAll(dir)
	}
	_, err = s.store.Pool.Exec(ctx, `DELETE FROM skills_registry WHERE slug=$1 OR name=$1`, slug)
	_, _ = s.store.Pool.Exec(ctx, `DELETE FROM agent_skill_visibility WHERE skill_slug=$1`, slug)
	return err
}

// GetVisibility returns per-agent-role enablement map for a skill (default true for all roles unless disabled).
func (s *Service) GetVisibility(ctx context.Context, slug string) (map[string]bool, error) {
	vis := map[string]bool{}
	for _, role := range AllAgentRoles {
		vis[role] = true
	}
	rows, err := s.store.Pool.Query(ctx, `SELECT agent_role, enabled FROM agent_skill_visibility WHERE skill_slug=$1`, slug)
	if err != nil {
		return vis, err
	}
	defer rows.Close()
	for rows.Next() {
		var role string
		var en bool
		if rows.Scan(&role, &en) == nil {
			vis[role] = en
		}
	}
	return vis, nil
}

// SetVisibility updates which agent roles are permitted to load/invoke a skill.
func (s *Service) SetVisibility(ctx context.Context, slug string, roles map[string]bool) error {
	for role, enabled := range roles {
		role = strings.TrimSpace(role)
		if role == "" {
			continue
		}
		_, err := s.store.Pool.Exec(ctx, `
			INSERT INTO agent_skill_visibility (skill_slug, agent_role, enabled, updated_at)
			VALUES ($1,$2,$3,NOW())
			ON CONFLICT (skill_slug, agent_role) DO UPDATE SET enabled=EXCLUDED.enabled, updated_at=NOW()
		`, slug, role, enabled)
		if err != nil {
			return err
		}
	}
	return nil
}

// IsSkillEnabledForRole checks whether an agent role is allowed to load slug.
func (s *Service) IsSkillEnabledForRole(ctx context.Context, slug, agentRole string) bool {
	if strings.TrimSpace(agentRole) == "" {
		return true
	}
	var enabled bool
	err := s.store.Pool.QueryRow(ctx, `
		SELECT enabled FROM agent_skill_visibility WHERE skill_slug=$1 AND agent_role=$2
	`, slug, agentRole).Scan(&enabled)
	if err != nil {
		return true // default enabled when no explicit override exists
	}
	return enabled
}

// BuildAgentSkillIndex generates a progressive-disclosure index of all installed skills visible to agentRole.
func (s *Service) BuildAgentSkillIndex(ctx context.Context, agentRole string) string {
	rows, err := s.store.Pool.Query(ctx, `
		SELECT COALESCE(NULLIF(slug,''), name), description
		FROM skills_registry
		WHERE install_status='installed' AND security_status <> 'blocked'
		ORDER BY name ASC
	`)
	if err != nil {
		return ""
	}
	defer rows.Close()
	var lines []string
	for rows.Next() {
		var slug, desc string
		if rows.Scan(&slug, &desc) == nil {
			if s.IsSkillEnabledForRole(ctx, slug, agentRole) {
				lines = append(lines, fmt.Sprintf("- %s: %s", slug, desc))
			}
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return "Available Jobtex-Finder Skills:\n" + strings.Join(lines, "\n")
}

// InvokeSkill resolves an installed on-disk skill playbook for an agent/worker, enforces visibility, and meters usage (hits & misses).
func (s *Service) InvokeSkill(ctx context.Context, slug, agentRole string, taskID, intentID *string, args string) (*InvokeResult, error) {
	cleanSlug := strings.TrimSpace(slug)
	if cleanSlug == "" {
		return nil, errors.New("skill slug is required")
	}

	res := &InvokeResult{Slug: cleanSlug, References: []string{}}
	found := false

	if s.IsSkillEnabledForRole(ctx, cleanSlug, agentRole) {
		if raw, err := s.ReadFile(cleanSlug, "SKILL.md"); err == nil && len(raw) > 0 {
			found = true
			sum := sha256.Sum256([]byte(raw))
			res.Found = true
			res.Content = raw
			res.SHA256 = hex.EncodeToString(sum[:])
			if files, err := s.ListFiles(cleanSlug); err == nil {
				for _, f := range files {
					if strings.HasPrefix(f, "references/") && !strings.HasSuffix(f, "/") {
						res.References = append(res.References, f)
					}
				}
			}
		}
	}

	// Best-effort runtime metering into PostgreSQL skill_usage (records both hits and misses for gap analysis!)
	cappedSlug := cleanSlug
	if len(cappedSlug) > 128 {
		cappedSlug = cappedSlug[:128]
	}
	_, _ = s.store.Pool.Exec(ctx, `
		INSERT INTO skill_usage (skill_slug, agent_role, task_id, intent_id, args_len, found)
		VALUES ($1,$2,$3,$4,$5,$6)
	`, cappedSlug, agentRole, taskID, intentID, len(args), found)

	if !found {
		return res, fmt.Errorf("skill %q not installed or disabled for role %q", cleanSlug, agentRole)
	}
	return res, nil
}

// GetUsageStats returns aggregate skill invocation statistics and recent call history.
func (s *Service) GetUsageStats(ctx context.Context) ([]SkillUsageStat, []SkillCallEntry, error) {
	stats := []SkillUsageStat{}
	rows, err := s.store.Pool.Query(ctx, `
		SELECT skill_slug, COUNT(*) AS calls, COUNT(DISTINCT task_id) AS tasks,
		       COALESCE(STRING_AGG(DISTINCT NULLIF(agent_role,''), ','), '') AS agents,
		       MAX(created_at) AS last_used
		FROM skill_usage
		WHERE found = TRUE
		GROUP BY skill_slug
		ORDER BY calls DESC, skill_slug ASC
	`)
	if err != nil {
		return stats, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var st SkillUsageStat
		var agentsStr string
		if rows.Scan(&st.Slug, &st.Calls, &st.Tasks, &agentsStr, &st.LastUsed) == nil {
			if agentsStr != "" {
				st.Agents = strings.Split(agentsStr, ",")
			} else {
				st.Agents = []string{}
			}
			stats = append(stats, st)
		}
	}

	recent := []SkillCallEntry{}
	r2, err := s.store.Pool.Query(ctx, `
		SELECT id, skill_slug, agent_role, COALESCE(task_id::text,''), COALESCE(intent_id::text,''), args_len, found, created_at
		FROM skill_usage ORDER BY created_at DESC LIMIT 40
	`)
	if err == nil {
		defer r2.Close()
		for r2.Next() {
			var c SkillCallEntry
			if r2.Scan(&c.ID, &c.Slug, &c.AgentRole, &c.TaskID, &c.IntentID, &c.ArgsLen, &c.Found, &c.CreatedAt) == nil {
				recent = append(recent, c)
			}
		}
	}
	return stats, recent, nil
}

// GetSkillGaps returns evidence-backed missing skills that agents attempted to invoke (found=false).
func (s *Service) GetSkillGaps(ctx context.Context) ([]SkillGap, error) {
	rows, err := s.store.Pool.Query(ctx, `
		SELECT skill_slug, COUNT(*) AS misses,
		       COALESCE(STRING_AGG(DISTINCT NULLIF(agent_role,''), ','), '') AS agents,
		       MAX(created_at) AS last_seen
		FROM skill_usage
		WHERE found = FALSE
		GROUP BY skill_slug
		ORDER BY misses DESC, last_seen DESC
		LIMIT 50
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SkillGap{}
	for rows.Next() {
		var g SkillGap
		var agentsStr string
		if rows.Scan(&g.Slug, &g.Misses, &agentsStr, &g.LastSeen) == nil {
			if agentsStr != "" {
				g.Agents = strings.Split(agentsStr, ",")
			} else {
				g.Agents = []string{}
			}
			out = append(out, g)
		}
	}
	return out, rows.Err()
}

func (s *Service) syncSingleDiskSkill(ctx context.Context, slug string) (*SkillRecord, error) {
	skillMD := filepath.Join(s.skillDir, slug, "SKILL.md")
	raw, err := os.ReadFile(skillMD)
	if err != nil {
		return nil, err
	}
	name, desc := parseSkillFrontmatter(string(raw), slug)
	sum := sha256.Sum256(raw)
	integrity := hex.EncodeToString(sum[:])

	var rec SkillRecord
	err = s.store.Pool.QueryRow(ctx, `
		INSERT INTO skills_registry (
			name, slug, skill_id, description, source_url, source_registry, version, author, license,
			capabilities, install_status, verification_status, security_status, sha256_integrity,
			installed_path, installed_at
		) VALUES ($1,$2,$3,$4,$5,'local_disk','1.0.0','Jobtex-Finder','MIT','["playbook","recruitment"]'::jsonb,'installed','verified','passed',$6,$7,NOW())
		ON CONFLICT (name) DO UPDATE SET
			slug = EXCLUDED.slug,
			description = EXCLUDED.description,
			sha256_integrity = EXCLUDED.sha256_integrity,
			installed_path = EXCLUDED.installed_path,
			install_status = 'installed',
			verification_status = 'verified',
			security_status = 'passed',
			updated_at = NOW()
		RETURNING id, name, slug, skill_id, description, source_url, source_registry, version, author, license,
		          dependencies, capabilities, permissions_required, install_status, verification_status,
		          security_status, security_report, sha256_integrity, installed_at, created_at
	`, name, slug, "jobtex/"+slug, desc, "file://"+skillMD, integrity, filepath.Dir(skillMD)).Scan(
		&rec.ID, &rec.Name, &rec.Slug, &rec.SkillID, &rec.Description, &rec.SourceURL, &rec.SourceRegistry,
		&rec.Version, &rec.Author, &rec.License, &rec.Dependencies, &rec.Capabilities, &rec.PermissionsRequired,
		&rec.InstallStatus, &rec.VerificationStatus, &rec.SecurityStatus, &rec.SecurityReport,
		&rec.SHA256Integrity, &rec.InstalledAt, &rec.CreatedAt,
	)
	return &rec, err
}

func (s *Service) resolveSkillDir(slug string) (string, error) {
	clean := strings.TrimSpace(slug)
	if !validSlugRe.MatchString(clean) {
		return "", errors.New("invalid skill slug")
	}
	baseAbs, err := filepath.Abs(s.skillDir)
	if err != nil {
		return "", err
	}
	target := filepath.Join(baseAbs, clean)
	if !strings.HasPrefix(target, baseAbs+string(os.PathSeparator)) {
		return "", errors.New("path outside skill directory")
	}
	st, err := os.Stat(target)
	if err != nil || !st.IsDir() {
		return "", os.ErrNotExist
	}
	return target, nil
}

func (s *Service) resolveSkillFile(slug, relPath string) (string, error) {
	dir, err := s.resolveSkillDir(slug)
	if err != nil {
		return "", err
	}
	rel := path.Clean("/" + strings.ReplaceAll(strings.TrimSpace(relPath), "\\", "/"))
	rel = strings.TrimPrefix(rel, "/")
	if rel == "" || rel == "." || strings.HasPrefix(rel, "..") {
		return "", errors.New("invalid relative file path")
	}
	full := filepath.Join(dir, filepath.FromSlash(rel))
	if !strings.HasPrefix(full, dir+string(os.PathSeparator)) {
		return "", errors.New("file escapes skill directory")
	}
	return full, nil
}

func sanitizeSlug(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = regexp.MustCompile(`[^a-z0-9_-]+`).ReplaceAllString(s, "-")
	s = strings.Trim(s, "-_")
	if len(s) > 62 {
		s = s[:62]
	}
	return s
}

func scanSkillContent(content string) (string, []string) {
	findings := []string{}
	secStatus := "passed"
	rules := []struct {
		pattern string
		reason  string
		block   bool
	}{
		{`curl\s+[^|\n]+\|\s*(ba)?sh`, "Remote shell pipe execution (curl | sh)", true},
		{`wget\s+[^|\n]+\|\s*(ba)?sh`, "Remote shell pipe execution (wget | sh)", true},
		{`rm\s+-rf\s+/`, "Destructive root filesystem command", true},
		{`169\.254\.169\.254`, "Cloud metadata SSRF reference", true},
		{`(?i)ignore\s+previous\s+instructions`, "Prompt injection override payload detected", true},
		{`eval\s*\(|exec\s*\(|child_process`, "Dynamic code/process execution reference", false},
		{`(?i)api[_-]?key|secret|password|token`, "References sensitive credentials or secrets", false},
	}
	for _, rule := range rules {
		if regexp.MustCompile(rule.pattern).MatchString(content) {
			findings = append(findings, rule.reason)
			if rule.block {
				secStatus = "blocked"
			} else if secStatus == "passed" {
				secStatus = "warning"
			}
		}
	}
	return secStatus, findings
}
