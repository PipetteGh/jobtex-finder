package skills

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jobtex-finder/backend/internal/db"
	"github.com/jobtex-finder/backend/internal/security"
)

// SkillRecord represents an entry in skills_registry.
type SkillRecord struct {
	ID                  string         `json:"id"`
	Name                string         `json:"name"`
	Slug                string         `json:"slug"`
	SkillID             string         `json:"skill_id"`
	Description         string         `json:"description"`
	SourceURL           string         `json:"source_url"`
	SourceRegistry      string         `json:"source_registry"`
	Version             string         `json:"version"`
	Author              string         `json:"author"`
	License             string         `json:"license"`
	Dependencies        []string       `json:"dependencies"`
	Capabilities        []string       `json:"capabilities"`
	PermissionsRequired []string       `json:"permissions_required"`
	InstallStatus       string         `json:"install_status"`
	VerificationStatus  string         `json:"verification_status"`
	SecurityStatus      string         `json:"security_status"`
	SecurityReport      map[string]any `json:"security_report"`
	SHA256Integrity     string         `json:"sha256_integrity"`
	InstalledAt         *time.Time     `json:"installed_at,omitempty"`
	CreatedAt           time.Time      `json:"created_at"`
}

// Service implements Skills Discovery (skills.sh + GitHub), Sandboxed Security Review, and Controlled Admin Installation.
type Service struct {
	store      *db.Store
	egress     *security.EgressGuard
	httpClient *http.Client
	dataDir    string
	skillDir   string
}

func NewService(store *db.Store, egress *security.EgressGuard, dataDir, skillDir string) *Service {
	return &Service{
		store:      store,
		egress:     egress,
		httpClient: egress.NewHTTPClient(15 * time.Second),
		dataDir:    dataDir,
		skillDir:   skillDir,
	}
}

// SeedCoreSkills catalogs all on-disk SKILL.md playbooks in s.skillDir (and falls back to core metadata if disk dir is empty).
func (s *Service) SeedCoreSkills(ctx context.Context) {
	loadedFromDisk := 0
	if entries, err := os.ReadDir(s.skillDir); err == nil {
		for _, ent := range entries {
			if !ent.IsDir() {
				continue
			}
			if _, err := s.syncSingleDiskSkill(ctx, ent.Name()); err == nil {
				loadedFromDisk++
			}
		}
	}
	if loadedFromDisk > 0 {
		return
	}
	builtins := []struct {
		name, slug, skillID, desc, src, caps string
	}{
		{"playwright-form-automation", "playwright-form-automation", "jobtex/playwright-form-automation", "Multi-step DOM form detection, CV/CL upload, validation, and human-challenge pause handling.", "builtin://jobtex-finder/skills/playwright", `["browser_automation","form_completion","file_upload"]`},
		{"cv-linkedin-reconciliation", "cv-linkedin-reconciliation", "jobtex/cv-linkedin-reconciliation", "Structured extraction from PDF, DOCX, DOC, TXT, and LinkedIn PDF exports with provenance tracking.", "builtin://jobtex-finder/skills/cv-parser", `["cv_parsing","linkedin_import","reconciliation"]`},
		{"pdf-docx-document-engineering", "pdf-docx-document-engineering", "jobtex/pdf-docx-document-engineering", "ATS-compliant PDF and OOXML DOCX generation for tailored CVs and localized EN/DE cover letters.", "builtin://jobtex-finder/skills/docgen", `["pdf_generation","docx_generation","localization"]`},
		{"vacancy-match-scoring", "vacancy-match-scoring", "jobtex/vacancy-match-scoring", "Weighted mandatory/preferred requirement scoring, salary benchmarking, and visa/relocation intelligence.", "builtin://jobtex-finder/skills/matching", `["job_description_analysis","salary_intelligence","visa_intelligence"]`},
	}
	for _, b := range builtins {
		_, _ = s.store.Pool.Exec(ctx, `
			INSERT INTO skills_registry (name, slug, skill_id, description, source_url, source_registry, version, author, license, capabilities, install_status, verification_status, security_status, installed_at)
			VALUES ($1,$2,$3,$4,$5,'builtin','1.0.0','Jobtex-Finder','MIT',$6::jsonb,'installed','verified','passed',NOW())
			ON CONFLICT (name) DO NOTHING
		`, b.name, b.slug, b.skillID, b.desc, b.src, b.caps)
	}
}

func parseSkillFrontmatter(content, fallbackName string) (string, string) {
	name := fallbackName
	desc := "Built-in Jobtex-Finder recruitment skill playbook."
	lines := strings.Split(content, "\n")
	if len(lines) > 2 && strings.TrimSpace(lines[0]) == "---" {
		for _, l := range lines[1:] {
			trimmed := strings.TrimSpace(l)
			if trimmed == "---" {
				break
			}
			if strings.HasPrefix(trimmed, "name:") {
				if v := strings.Trim(strings.TrimSpace(strings.TrimPrefix(trimmed, "name:")), `"'`); v != "" {
					name = v
				}
			} else if strings.HasPrefix(trimmed, "description:") {
				if v := strings.Trim(strings.TrimSpace(strings.TrimPrefix(trimmed, "description:")), `"'`); v != "" {
					desc = v
				}
			}
		}
	}
	return name, desc
}

// List returns all skills in the registry.
func (s *Service) List(ctx context.Context) ([]SkillRecord, error) {
	rows, err := s.store.Pool.Query(ctx, `
		SELECT id, name, COALESCE(NULLIF(slug,''), name), skill_id, description, source_url, source_registry, version, author, license,
		       dependencies, capabilities, permissions_required, install_status, verification_status,
		       security_status, security_report, sha256_integrity, installed_at, created_at
		FROM skills_registry ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SkillRecord{}
	for rows.Next() {
		var r SkillRecord
		if err := rows.Scan(&r.ID, &r.Name, &r.Slug, &r.SkillID, &r.Description, &r.SourceURL, &r.SourceRegistry,
			&r.Version, &r.Author, &r.License, &r.Dependencies, &r.Capabilities, &r.PermissionsRequired,
			&r.InstallStatus, &r.VerificationStatus, &r.SecurityStatus, &r.SecurityReport,
			&r.SHA256Integrity, &r.InstalledAt, &r.CreatedAt); err == nil {
			out = append(out, r)
		}
	}
	return out, rows.Err()
}

// Discover searches live skills.sh API and GitHub repositories for matching agent capabilities and registers candidates.
func (s *Service) Discover(ctx context.Context, query string, limit int) ([]SkillRecord, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		q = "playwright"
	}
	if limit <= 0 || limit > 20 {
		limit = 10
	}

	var discovered []SkillRecord

	// 1. Live skills.sh API search (https://skills.sh/api/search?q=...)
	shURL := "https://skills.sh/api/search?q=" + url.QueryEscape(q)
	if req, err := http.NewRequestWithContext(ctx, http.MethodGet, shURL, nil); err == nil {
		req.Header.Set("User-Agent", "Jobtex-Finder/1.0")
		if resp, err := s.httpClient.Do(req); err == nil {
			defer resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				var payload struct {
					Skills []struct {
						ID       string `json:"id"`
						Source   string `json:"source"`
						SkillID  string `json:"skillId"`
						Name     string `json:"name"`
						Installs int    `json:"installs"`
					} `json:"skills"`
				}
				if json.NewDecoder(resp.Body).Decode(&payload) == nil {
					for i, sk := range payload.Skills {
						if i >= limit {
							break
						}
						srcURL := fmt.Sprintf("https://github.com/%s", sk.Source)
						if strings.HasPrefix(sk.Source, "http") {
							srcURL = sk.Source
						}
						author := strings.Split(sk.Source, "/")[0]
						rec, err := s.upsertDiscovered(ctx, sk.ID, sk.SkillID, fmt.Sprintf("Discovered from skills.sh (%d installs): %s", sk.Installs, sk.Name), srcURL, "skills.sh", author, []string{q})
						if err == nil {
							discovered = append(discovered, *rec)
						}
					}
				}
			}
		}
	}

	// 2. GitHub Repository Search fallback/enrichment
	if len(discovered) < limit {
		ghURL := fmt.Sprintf("https://api.github.com/search/repositories?q=%s+agent+skill&per_page=%d", url.QueryEscape(q), limit-len(discovered))
		if req, err := http.NewRequestWithContext(ctx, http.MethodGet, ghURL, nil); err == nil {
			req.Header.Set("User-Agent", "Jobtex-Finder/1.0")
			req.Header.Set("Accept", "application/vnd.github+json")
			if resp, err := s.httpClient.Do(req); err == nil {
				defer resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					var payload struct {
						Items []struct {
							FullName    string `json:"full_name"`
							Name        string `json:"name"`
							Description string `json:"description"`
							HTMLURL     string `json:"html_url"`
							Owner       struct{ Login string `json:"login"` } `json:"owner"`
							License     struct{ SPDXID string `json:"spdx_id"` } `json:"license"`
						} `json:"items"`
					}
					if json.NewDecoder(resp.Body).Decode(&payload) == nil {
						for _, repo := range payload.Items {
							rec, err := s.upsertDiscovered(ctx, repo.FullName, repo.Name, repo.Description, repo.HTMLURL, "github", repo.Owner.Login, []string{q})
							if err == nil {
								if repo.License.SPDXID != "" {
									_, _ = s.store.Pool.Exec(ctx, `UPDATE skills_registry SET license=$2 WHERE id=$1`, rec.ID, repo.License.SPDXID)
									rec.License = repo.License.SPDXID
								}
								discovered = append(discovered, *rec)
							}
						}
					}
				}
			}
		}
	}

	return discovered, nil
}

func (s *Service) upsertDiscovered(ctx context.Context, name, skillID, desc, srcURL, registry, author string, caps []string) (*SkillRecord, error) {
	var r SkillRecord
	err := s.store.Pool.QueryRow(ctx, `
		INSERT INTO skills_registry (name, skill_id, description, source_url, source_registry, author, capabilities, install_status, verification_status, security_status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,'discovered','unverified','pending')
		ON CONFLICT (name) DO UPDATE SET description=EXCLUDED.description, source_url=EXCLUDED.source_url, updated_at=NOW()
		RETURNING id, name, skill_id, description, source_url, source_registry, version, author, license,
		          dependencies, capabilities, permissions_required, install_status, verification_status,
		          security_status, security_report, sha256_integrity, installed_at, created_at
	`, name, skillID, desc, srcURL, registry, author, caps).Scan(
		&r.ID, &r.Name, &r.SkillID, &r.Description, &r.SourceURL, &r.SourceRegistry,
		&r.Version, &r.Author, &r.License, &r.Dependencies, &r.Capabilities, &r.PermissionsRequired,
		&r.InstallStatus, &r.VerificationStatus, &r.SecurityStatus, &r.SecurityReport,
		&r.SHA256Integrity, &r.InstalledAt, &r.CreatedAt,
	)
	return &r, err
}

// ReviewSkillInSandbox downloads skill definition into an isolated sandbox directory, performs static security analysis,
// computes SHA-256 integrity, validates schema/permissions, and opens an admin approval request (never auto-executes!).
func (s *Service) ReviewSkillInSandbox(ctx context.Context, skillID string, customSourceContent string) (*SkillRecord, error) {
	var rec SkillRecord
	err := s.store.Pool.QueryRow(ctx, `
		SELECT id, name, skill_id, description, source_url, source_registry, version, author, license
		FROM skills_registry WHERE id=$1
	`, skillID).Scan(&rec.ID, &rec.Name, &rec.SkillID, &rec.Description, &rec.SourceURL, &rec.SourceRegistry, &rec.Version, &rec.Author, &rec.License)
	if err != nil {
		return nil, err
	}

	sandboxDir := filepath.Join(s.dataDir, "skill-sandbox", rec.ID)
	if err := os.MkdirAll(sandboxDir, 0o700); err != nil {
		return nil, err
	}

	content := customSourceContent
	fetchedFrom := "provided"
	if content == "" && strings.HasPrefix(rec.SourceURL, "https://github.com/") {
		// Fetch raw SKILL.md / README.md safely without executing anything
		repoPath := strings.TrimPrefix(rec.SourceURL, "https://github.com/")
		repoPath = strings.TrimSuffix(repoPath, "/")
		candidates := []string{
			fmt.Sprintf("https://raw.githubusercontent.com/%s/main/skills/%s/SKILL.md", repoPath, rec.SkillID),
			fmt.Sprintf("https://raw.githubusercontent.com/%s/main/%s/SKILL.md", repoPath, rec.SkillID),
			fmt.Sprintf("https://raw.githubusercontent.com/%s/main/SKILL.md", repoPath),
			fmt.Sprintf("https://raw.githubusercontent.com/%s/main/README.md", repoPath),
		}
		for _, cu := range candidates {
			if req, err := http.NewRequestWithContext(ctx, http.MethodGet, cu, nil); err == nil {
				if resp, err := s.httpClient.Do(req); err == nil {
					if resp.StatusCode == http.StatusOK {
						b, _ := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
						resp.Body.Close()
						if len(b) > 0 {
							content = string(b)
							fetchedFrom = cu
							break
						}
					} else {
						resp.Body.Close()
					}
				}
			}
		}
	}
	if content == "" {
		content = fmt.Sprintf("# %s\nSource: %s\nDescription: %s\n", rec.Name, rec.SourceURL, rec.Description)
		fetchedFrom = "metadata_stub"
	}

	sandboxFile := filepath.Join(sandboxDir, "SKILL.md")
	if err := os.WriteFile(sandboxFile, []byte(content), 0o600); err != nil {
		return nil, err
	}
	sum := sha256.Sum256([]byte(content))
	integrity := hex.EncodeToString(sum[:])

	// Apply and meter the mandatory third-party-skill-audit playbook during every sandbox review
	_, _ = s.InvokeSkill(ctx, "third-party-skill-audit", "auditor", nil, nil, rec.Name)

	// Static Security Analysis (checks dangerous patterns, shell pipe exec, exfiltration, metadata SSRF, prompt override)
	secStatus, findings := scanSkillContent(content)
	perms := []string{"read_context"}
	if strings.Contains(strings.ToLower(content), "http") {
		perms = append(perms, "network_egress_guarded")
	}
	if strings.Contains(strings.ToLower(content), "playwright") || strings.Contains(strings.ToLower(content), "browser") {
		perms = append(perms, "browser_automation")
	}

	installStatus := "pending_approval"
	verStatus := "verified"
	if secStatus == "blocked" {
		installStatus = "rejected"
		verStatus = "failed"
	}

	report := map[string]any{
		"fetched_from":     fetchedFrom,
		"sandbox_file":     sandboxFile,
		"bytes_inspected":  len(content),
		"sha256":           integrity,
		"security_status":  secStatus,
		"findings":         findings,
		"permissions":      perms,
		"code_executed":    false,
		"sandbox_tests_ok": secStatus != "blocked",
		"reviewed_at":      time.Now().UTC().Format(time.RFC3339),
	}

	err = s.store.Pool.QueryRow(ctx, `
		UPDATE skills_registry SET
			install_status=$2, verification_status=$3, security_status=$4, security_report=$5,
			permissions_required=$6, sandbox_path=$7, sha256_integrity=$8, updated_at=NOW()
		WHERE id=$1
		RETURNING id, name, skill_id, description, source_url, source_registry, version, author, license,
		          dependencies, capabilities, permissions_required, install_status, verification_status,
		          security_status, security_report, sha256_integrity, installed_at, created_at
	`, skillID, installStatus, verStatus, secStatus, report, perms, sandboxDir, integrity).Scan(
		&rec.ID, &rec.Name, &rec.SkillID, &rec.Description, &rec.SourceURL, &rec.SourceRegistry,
		&rec.Version, &rec.Author, &rec.License, &rec.Dependencies, &rec.Capabilities, &rec.PermissionsRequired,
		&rec.InstallStatus, &rec.VerificationStatus, &rec.SecurityStatus, &rec.SecurityReport,
		&rec.SHA256Integrity, &rec.InstalledAt, &rec.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	if installStatus == "pending_approval" {
		_, _ = s.store.Pool.Exec(ctx, `
			INSERT INTO approval_requests (skill_id, request_type, title, description, payload, status)
			VALUES ($1,'skill_install',$2,$3,$4,'pending')
		`, rec.ID, "Approve Skill Installation: "+rec.Name, "Sandbox security review completed. Review findings and permissions before installing.", report)
	}
	return &rec, nil
}

// InstallSkill installs a sandbox-reviewed skill into the isolated skill directory after explicit administrator approval.
func (s *Service) InstallSkill(ctx context.Context, skillID, adminUserID string) (*SkillRecord, error) {
	var name, secStatus, sandboxPath, integrity string
	err := s.store.Pool.QueryRow(ctx, `
		SELECT name, security_status, sandbox_path, sha256_integrity FROM skills_registry WHERE id=$1
	`, skillID).Scan(&name, &secStatus, &sandboxPath, &integrity)
	if err != nil {
		return nil, err
	}
	if secStatus == "blocked" || secStatus == "pending" {
		return nil, fmt.Errorf("cannot install skill %q: security_status=%s (must pass sandbox review first)", name, secStatus)
	}

	safeSlug := sanitizeSlug(name)
	if !validSlugRe.MatchString(safeSlug) {
		safeSlug = "skill-" + recIDShort(skillID)
	}
	targetDir := filepath.Join(s.skillDir, safeSlug)
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return nil, err
	}
	srcFile := filepath.Join(sandboxPath, "SKILL.md")
	data, err := os.ReadFile(srcFile)
	if err != nil {
		return nil, errors.New("sandbox artifact missing; run security review first")
	}
	// Verify SHA-256 integrity hasn't drifted since sandbox review
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != integrity {
		return nil, errors.New("package integrity mismatch between sandbox review and install")
	}
	if err := os.WriteFile(filepath.Join(targetDir, "SKILL.md"), data, 0o644); err != nil {
		return nil, err
	}

	_, _ = s.store.Pool.Exec(ctx, `
		UPDATE approval_requests SET status='approved', decided_by=$2, decision_source='human', decided_at=NOW()
		WHERE skill_id=$1 AND status='pending'
	`, skillID, adminUserID)

	var rec SkillRecord
	err = s.store.Pool.QueryRow(ctx, `
		UPDATE skills_registry SET slug=$3, install_status='installed', verification_status='verified', installed_path=$2, installed_at=NOW(), updated_at=NOW()
		WHERE id=$1
		RETURNING id, name, slug, skill_id, description, source_url, source_registry, version, author, license,
		          dependencies, capabilities, permissions_required, install_status, verification_status,
		          security_status, security_report, sha256_integrity, installed_at, created_at
	`, skillID, targetDir, safeSlug).Scan(
		&rec.ID, &rec.Name, &rec.Slug, &rec.SkillID, &rec.Description, &rec.SourceURL, &rec.SourceRegistry,
		&rec.Version, &rec.Author, &rec.License, &rec.Dependencies, &rec.Capabilities, &rec.PermissionsRequired,
		&rec.InstallStatus, &rec.VerificationStatus, &rec.SecurityStatus, &rec.SecurityReport,
		&rec.SHA256Integrity, &rec.InstalledAt, &rec.CreatedAt,
	)
	return &rec, err
}

// SynthesizeLearnedSkill distills live task execution lessons into ONE universal, profession-agnostic,
// cross-country self-learning skill (`universal-job-application-learner`) so Jobtex-Finder continuously
// improves across ALL industries, professions, roles, and countries without fragmenting into single-profession skills.
func (s *Service) SynthesizeLearnedSkill(ctx context.Context, slugBase, title, description string, lessons []string, sourceTaskID string) (*SkillRecord, error) {
	if s == nil || s.skillDir == "" || len(lessons) == 0 {
		return nil, errors.New("no lessons provided for self-learned skill")
	}
	const cleanSlug = "universal-job-application-learner"
	universalTitle := "Universal All-Professions Self-Learning Job Search & Application Playbook"
	universalDesc := "Profession-agnostic, country-agnostic self-learning skill continuously distilled from live campaigns across all industries, roles, ATS portals, CV/experience tailoring, and verification outcomes."
	targetDir := filepath.Join(s.skillDir, cleanSlug)
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return nil, err
	}
	mdPath := filepath.Join(targetDir, "SKILL.md")

	var content string
	now := time.Now().UTC().Format("2006-01-02 15:04 UTC")
	contextLabel := strings.TrimSpace(title)
	if contextLabel == "" {
		contextLabel = strings.TrimSpace(slugBase)
	}
	if existing, err := os.ReadFile(mdPath); err == nil && len(existing) > 0 {
		var sb strings.Builder
		sb.Write(existing)
		fmt.Fprintf(&sb, "\n## Universal Self-Learning Update (%s · %s · Task %s)\n", now, contextLabel, recIDShort(sourceTaskID))
		for _, l := range lessons {
			if t := strings.TrimSpace(l); t != "" {
				fmt.Fprintf(&sb, "- %s\n", t)
			}
		}
		content = sb.String()
	} else {
		var sb strings.Builder
		fmt.Fprintf(&sb, "---\nname: %s\ndescription: %s\nlicense: MIT\nmetadata:\n  author: jobtex-self-learning\n  version: \"2.0.0\"\n  category: universal-self-learned\n---\n\n# %s\n\n## Universal Self-Learning Update (%s · %s · Task %s)\n",
			cleanSlug, universalDesc, universalTitle, now, contextLabel, recIDShort(sourceTaskID))
		for _, l := range lessons {
			if t := strings.TrimSpace(l); t != "" {
				fmt.Fprintf(&sb, "- %s\n", t)
			}
		}
		content = sb.String()
	}

	if err := os.WriteFile(mdPath, []byte(content), 0o644); err != nil {
		return nil, err
	}
	sum := sha256.Sum256([]byte(content))
	integrity := hex.EncodeToString(sum[:])

	var rec SkillRecord
	err := s.store.Pool.QueryRow(ctx, `
		INSERT INTO skills_registry (
			name, slug, skill_id, description, source_url, source_registry, version, author, license,
			capabilities, install_status, verification_status, security_status, sha256_integrity, installed_path, installed_at
		) VALUES (
			$1, $1, $2, $3, $4, 'self_learned', '2.0.0', 'jobtex-self-learning', 'MIT',
			'["self_learned","universal_all_professions","task_adaptation"]'::jsonb, 'installed', 'verified', 'passed', $5, $6, NOW()
		)
		ON CONFLICT (name) DO UPDATE SET
			description = EXCLUDED.description,
			version = '2.0.0',
			sha256_integrity = EXCLUDED.sha256_integrity,
			installed_path = EXCLUDED.installed_path,
			updated_at = NOW()
		RETURNING id, name, slug, skill_id, description, source_url, source_registry, version, author, license,
		          dependencies, capabilities, permissions_required, install_status, verification_status,
		          security_status, security_report, sha256_integrity, installed_at, created_at
	`, cleanSlug, "jobtex-learned/"+cleanSlug, universalDesc, "learned://universal", integrity, targetDir).Scan(
		&rec.ID, &rec.Name, &rec.Slug, &rec.SkillID, &rec.Description, &rec.SourceURL, &rec.SourceRegistry,
		&rec.Version, &rec.Author, &rec.License, &rec.Dependencies, &rec.Capabilities, &rec.PermissionsRequired,
		&rec.InstallStatus, &rec.VerificationStatus, &rec.SecurityStatus, &rec.SecurityReport,
		&rec.SHA256Integrity, &rec.InstalledAt, &rec.CreatedAt,
	)
	return &rec, err
}

func recIDShort(id string) string {
	if len(id) >= 8 {
		return strings.ToLower(id[:8])
	}
	return "ext"
}
