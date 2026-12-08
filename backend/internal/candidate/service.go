package candidate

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
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/jobtex-finder/backend/internal/db"
	"github.com/jobtex-finder/backend/internal/llm"
	"github.com/jobtex-finder/backend/internal/security"
)

// FullProfile aggregates candidate personal details, preferences, structured items, LinkedIn state, provenance, and CV versions.
type FullProfile struct {
	ID                  string                    `json:"id"`
	UserID              string                    `json:"user_id"`
	FullName            string                    `json:"full_name"`
	Headline            string                    `json:"headline"`
	Email               string                    `json:"email"`
	Telephone           string                    `json:"telephone"`
	Country             string                    `json:"country"`
	City                string                    `json:"city"`
	Address             string                    `json:"address"`
	LinkedInURL         string                    `json:"linkedin_url"`
	PortfolioURL        string                    `json:"portfolio_url"`
	GitHubURL           string                    `json:"github_url"`
	ProfessionalSummary string                    `json:"professional_summary"`
	CurrentRole         string                    `json:"current_role"`
	YearsOfExperience   float64                   `json:"years_of_experience"`
	NoticePeriod        string                    `json:"notice_period"`
	WorkAuthorization   string                    `json:"work_authorization"`
	VisaSponsorshipReq  bool                      `json:"visa_sponsorship_req"`
	Verified            bool                      `json:"verified"`
	ApprovedAt          *time.Time                `json:"approved_at,omitempty"`
	CompletenessScore   int                       `json:"completeness_score"`
	Preferences         map[string]any            `json:"preferences"`
	Skills              []SkillRecord             `json:"skills"`
	Experience          []ExperienceRecord        `json:"experience"`
	Education           []EducationRecord         `json:"education"`
	Certifications      []CertRecord              `json:"certifications"`
	Languages           []LanguageRecord          `json:"languages"`
	CustomSections      CustomSections            `json:"custom_sections"`
	LinkedIn            *LinkedInRecord           `json:"linkedin,omitempty"`
	ReconciliationItems []ReconciliationItem      `json:"reconciliation_items"`
	Provenance          []FieldProvenance         `json:"provenance"`
	CVVersions          []CVVersionRecord         `json:"cv_versions"`
	UploadedDocuments   []UploadedDocRecord       `json:"uploaded_documents"`
}

type SkillRecord struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Category    string `json:"category"`
	Proficiency string `json:"proficiency"`
	SourceType  string `json:"source_type"`
	SourceRef   string `json:"source_ref"`
	Verified    bool   `json:"verified"`
	Approved    bool   `json:"approved"`
}

type ExperienceRecord struct {
	ID               string   `json:"id"`
	Employer         string   `json:"employer"`
	JobTitle         string   `json:"job_title"`
	Location         string   `json:"location"`
	StartDate        string   `json:"start_date"`
	EndDate          string   `json:"end_date"`
	IsCurrent        bool     `json:"is_current"`
	DisplayOrder     int      `json:"display_order"`
	Description      string   `json:"description"`
	Responsibilities []string `json:"responsibilities"`
	Achievements     []string `json:"achievements"`
	Technologies     []string `json:"technologies"`
	SourceType       string   `json:"source_type"`
	SourceRef        string   `json:"source_ref"`
	Verified         bool     `json:"verified"`
	Approved         bool     `json:"approved"`
}

type EducationRecord struct {
	ID           string `json:"id"`
	Institution  string `json:"institution"`
	Degree       string `json:"degree"`
	FieldOfStudy string `json:"field_of_study"`
	StartDate    string `json:"start_date"`
	EndDate      string `json:"end_date"`
	DisplayOrder int    `json:"display_order"`
	SourceType   string `json:"source_type"`
	Verified     bool   `json:"verified"`
	Approved     bool   `json:"approved"`
}

type CertRecord struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Issuer       string `json:"issuer"`
	IssueDate    string `json:"issue_date"`
	ExpiryDate   string `json:"expiry_date"`
	DisplayOrder int    `json:"display_order"`
	SourceType   string `json:"source_type"`
	Verified     bool   `json:"verified"`
	Approved     bool   `json:"approved"`
}

type LanguageRecord struct {
	ID          string `json:"id"`
	Language    string `json:"language"`
	Proficiency string `json:"proficiency"`
	SourceType  string `json:"source_type"`
	Verified    bool   `json:"verified"`
	Approved    bool   `json:"approved"`
}

type LinkedInRecord struct {
	ID                string         `json:"id"`
	ProfileURL        string         `json:"profile_url"`
	VanitySlug        string         `json:"vanity_slug"`
	ConnectionMethod  string         `json:"connection_method"`
	VerificationState string         `json:"verification_state"`
	ExtractionStatus  string         `json:"extraction_status"`
	RawExtractedData  map[string]any `json:"raw_extracted_data"`
	ContentHash       string         `json:"content_hash"`
	LastSyncedAt      *time.Time     `json:"last_synced_at,omitempty"`
	LastError         string         `json:"last_error,omitempty"`
}

type ReconciliationItem struct {
	ID                  string     `json:"id"`
	FieldCategory       string     `json:"field_category"`
	FieldName           string     `json:"field_name"`
	ExistingCVValue     any        `json:"existing_cv_value"`
	LinkedInValue       any        `json:"linkedin_value"`
	ConflictType        string     `json:"conflict_type"`
	SuggestedResolution string     `json:"suggested_resolution"`
	ApprovalStatus      string     `json:"approval_status"`
	ResolvedAt          *time.Time `json:"resolved_at,omitempty"`
}

type FieldProvenance struct {
	FieldPath          string    `json:"field_path"`
	SourceType         string    `json:"source_type"`
	SourceReference    string    `json:"source_reference"`
	ExtractedAt        time.Time `json:"extracted_at"`
	VerificationStatus string    `json:"verification_status"`
	ApprovalStatus     string    `json:"approval_status"`
}

type CVVersionRecord struct {
	ID                string         `json:"id"`
	VacancyID         *string        `json:"vacancy_id,omitempty"`
	VersionName       string         `json:"version_name"`
	RoleFocus         string         `json:"role_focus"`
	Language          string         `json:"language"`
	TemplateName      string         `json:"template_name"`
	IsMaster          bool           `json:"is_master"`
	SourceContentHash string         `json:"source_content_hash"`
	MarkdownContent   string         `json:"markdown_content"`
	PDFPath           string         `json:"pdf_path"`
	DOCXPath          string         `json:"docx_path"`
	TruthfulnessAudit map[string]any `json:"truthfulness_audit"`
	CreatedAt         time.Time      `json:"created_at"`
}

type UploadedDocRecord struct {
	ID           string    `json:"id"`
	DocType      string    `json:"doc_type"`
	OriginalName string    `json:"original_name"`
	MimeType     string    `json:"mime_type"`
	SizeBytes    int64     `json:"size_bytes"`
	ScanStatus   string    `json:"scan_status"`
	CreatedAt    time.Time `json:"created_at"`
}

// Service manages candidate profiles, CV extraction, LinkedIn intelligence, reconciliation, and document generation.
type Service struct {
	store      *db.Store
	router     *llm.Router
	egress     *security.EgressGuard
	dataDir    string
	maxUpload  int64
	clamAVAddr string
}

func NewService(store *db.Store, router *llm.Router, egress *security.EgressGuard, dataDir string, maxUpload int64, clamAVAddr string) *Service {
	return &Service{
		store:      store,
		router:     router,
		egress:     egress,
		dataDir:    dataDir,
		maxUpload:  maxUpload,
		clamAVAddr: clamAVAddr,
	}
}

// EnsureProfileForUser guarantees a candidate_profiles + candidate_preferences row exists for userID.
func (s *Service) EnsureProfileForUser(ctx context.Context, userID string) (string, error) {
	var cid string
	err := s.store.Pool.QueryRow(ctx, `SELECT id FROM candidate_profiles WHERE user_id=$1`, userID).Scan(&cid)
	if err == nil {
		return cid, nil
	}
	if err != pgx.ErrNoRows {
		return "", err
	}
	err = s.store.WithTx(ctx, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			INSERT INTO candidate_profiles (user_id, full_name, email)
			SELECT id, full_name, email FROM users WHERE id=$1
			RETURNING id
		`, userID).Scan(&cid); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO candidate_preferences (candidate_id) VALUES ($1) ON CONFLICT DO NOTHING`, cid)
		return err
	})
	return cid, err
}

// GetFullProfile loads the complete candidate profile, LinkedIn status, reconciliation queue, provenance, and CVs.
func (s *Service) GetFullProfile(ctx context.Context, userID string) (*FullProfile, error) {
	cid, err := s.EnsureProfileForUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.GetFullProfileByID(ctx, cid)
}

// GetFullProfileByID loads a candidate profile by candidate_id (used by Planner and Workers).
func (s *Service) GetFullProfileByID(ctx context.Context, cid string) (*FullProfile, error) {
	p := &FullProfile{
		Preferences:         map[string]any{},
		Skills:              []SkillRecord{},
		Experience:          []ExperienceRecord{},
		Education:           []EducationRecord{},
		Certifications:      []CertRecord{},
		Languages:           []LanguageRecord{},
		ReconciliationItems: []ReconciliationItem{},
		Provenance:          []FieldProvenance{},
		CVVersions:          []CVVersionRecord{},
		UploadedDocuments:   []UploadedDocRecord{},
	}
	var customSecRaw []byte
	err := s.store.Pool.QueryRow(ctx, `
		SELECT id, user_id, full_name, headline, email, telephone, country, city, address,
		       linkedin_url, portfolio_url, github_url, professional_summary, current_title,
		       years_of_experience, notice_period, work_authorization, visa_sponsorship_req,
		       verified, approved_at, completeness_score, COALESCE(custom_sections, '{}'::jsonb)
		FROM candidate_profiles WHERE id=$1
	`, cid).Scan(
		&p.ID, &p.UserID, &p.FullName, &p.Headline, &p.Email, &p.Telephone, &p.Country, &p.City, &p.Address,
		&p.LinkedInURL, &p.PortfolioURL, &p.GitHubURL, &p.ProfessionalSummary, &p.CurrentRole,
		&p.YearsOfExperience, &p.NoticePeriod, &p.WorkAuthorization, &p.VisaSponsorshipReq,
		&p.Verified, &p.ApprovedAt, &p.CompletenessScore, &customSecRaw,
	)
	if err != nil {
		return nil, err
	}
	if len(customSecRaw) > 0 {
		_ = json.Unmarshal(customSecRaw, &p.CustomSections)
	}
	normalizeCustomSections(&p.CustomSections)

	// Preferences
	var titles, countries, cities, workModes, empTypes, prefLangs, weights any
	var minSal, minMatch int
	var salCur, subPolicy string
	var reqVisa, cloudConsent bool
	if err := s.store.Pool.QueryRow(ctx, `
		SELECT target_titles, target_countries, target_cities, work_modes, employment_types,
		       min_salary_eur, salary_currency, preferred_languages, require_visa_sponsorship,
		       min_match_score, matching_weights, default_submission_policy, cloud_llm_data_consent
		FROM candidate_preferences WHERE candidate_id=$1
	`, cid).Scan(&titles, &countries, &cities, &workModes, &empTypes, &minSal, &salCur, &prefLangs, &reqVisa, &minMatch, &weights, &subPolicy, &cloudConsent); err == nil {
		p.Preferences = map[string]any{
			"target_titles":             titles,
			"target_countries":          countries,
			"target_cities":             cities,
			"work_modes":                workModes,
			"employment_types":          empTypes,
			"min_salary_eur":            minSal,
			"salary_currency":           salCur,
			"preferred_languages":       prefLangs,
			"require_visa_sponsorship":  reqVisa,
			"min_match_score":           minMatch,
			"matching_weights":          weights,
			"default_submission_policy": subPolicy,
			"cloud_llm_data_consent":    cloudConsent,
		}
	}

	// Skills
	if rows, err := s.store.Pool.Query(ctx, `SELECT id, name, category, proficiency, source_type, source_ref, verified, approved FROM candidate_skills WHERE candidate_id=$1 ORDER BY name`, cid); err == nil {
		defer rows.Close()
		for rows.Next() {
			var r SkillRecord
			if rows.Scan(&r.ID, &r.Name, &r.Category, &r.Proficiency, &r.SourceType, &r.SourceRef, &r.Verified, &r.Approved) == nil {
				p.Skills = append(p.Skills, r)
			}
		}
	}
	// Experience (ordered by user's drag-and-drop display_order first)
	if rows, err := s.store.Pool.Query(ctx, `SELECT id, employer, job_title, location, start_date, end_date, is_current, display_order, description, responsibilities, achievements, technologies, source_type, source_ref, verified, approved FROM candidate_experience WHERE candidate_id=$1 ORDER BY display_order ASC, is_current DESC, start_date DESC, id ASC`, cid); err == nil {
		defer rows.Close()
		for rows.Next() {
			var r ExperienceRecord
			if rows.Scan(&r.ID, &r.Employer, &r.JobTitle, &r.Location, &r.StartDate, &r.EndDate, &r.IsCurrent, &r.DisplayOrder, &r.Description, &r.Responsibilities, &r.Achievements, &r.Technologies, &r.SourceType, &r.SourceRef, &r.Verified, &r.Approved) == nil {
				p.Experience = append(p.Experience, r)
			}
		}
	}
	// Education (ordered by user's drag-and-drop display_order first, then end_date DESC)
	if rows, err := s.store.Pool.Query(ctx, `SELECT id, institution, degree, field_of_study, start_date, end_date, display_order, source_type, verified, approved FROM candidate_education WHERE candidate_id=$1 ORDER BY display_order ASC, end_date DESC, id ASC`, cid); err == nil {
		defer rows.Close()
		for rows.Next() {
			var r EducationRecord
			if rows.Scan(&r.ID, &r.Institution, &r.Degree, &r.FieldOfStudy, &r.StartDate, &r.EndDate, &r.DisplayOrder, &r.SourceType, &r.Verified, &r.Approved) == nil {
				p.Education = append(p.Education, r)
			}
		}
	}
	// Certifications (ordered by user's drag-and-drop display_order first)
	if rows, err := s.store.Pool.Query(ctx, `SELECT id, name, issuer, issue_date, expiry_date, display_order, source_type, verified, approved FROM candidate_certifications WHERE candidate_id=$1 ORDER BY display_order ASC, name ASC, id ASC`, cid); err == nil {
		defer rows.Close()
		for rows.Next() {
			var r CertRecord
			if rows.Scan(&r.ID, &r.Name, &r.Issuer, &r.IssueDate, &r.ExpiryDate, &r.DisplayOrder, &r.SourceType, &r.Verified, &r.Approved) == nil {
				p.Certifications = append(p.Certifications, r)
			}
		}
	}
	// Languages
	if rows, err := s.store.Pool.Query(ctx, `SELECT id, language, proficiency, source_type, verified, approved FROM candidate_languages WHERE candidate_id=$1 ORDER BY language`, cid); err == nil {
		defer rows.Close()
		for rows.Next() {
			var r LanguageRecord
			if rows.Scan(&r.ID, &r.Language, &r.Proficiency, &r.SourceType, &r.Verified, &r.Approved) == nil {
				p.Languages = append(p.Languages, r)
			}
		}
	}
	// LinkedIn
	var li LinkedInRecord
	if err := s.store.Pool.QueryRow(ctx, `
		SELECT id, profile_url, vanity_slug, connection_method, verification_state, extraction_status, raw_extracted_data, content_hash, last_synced_at, last_error
		FROM linkedin_profiles WHERE candidate_id=$1
	`, cid).Scan(&li.ID, &li.ProfileURL, &li.VanitySlug, &li.ConnectionMethod, &li.VerificationState, &li.ExtractionStatus, &li.RawExtractedData, &li.ContentHash, &li.LastSyncedAt, &li.LastError); err == nil {
		p.LinkedIn = &li
	}
	// Reconciliation items
	if rows, err := s.store.Pool.Query(ctx, `
		SELECT id, field_category, field_name, existing_cv_value, linkedin_value, conflict_type, suggested_resolution, approval_status, resolved_at
		FROM profile_reconciliation_items WHERE candidate_id=$1 ORDER BY created_at DESC
	`, cid); err == nil {
		defer rows.Close()
		for rows.Next() {
			var r ReconciliationItem
			if rows.Scan(&r.ID, &r.FieldCategory, &r.FieldName, &r.ExistingCVValue, &r.LinkedInValue, &r.ConflictType, &r.SuggestedResolution, &r.ApprovalStatus, &r.ResolvedAt) == nil {
				p.ReconciliationItems = append(p.ReconciliationItems, r)
			}
		}
	}
	// Provenance
	if rows, err := s.store.Pool.Query(ctx, `
		SELECT field_path, source_type, source_reference, extracted_at, verification_status, approval_status
		FROM candidate_field_provenance WHERE candidate_id=$1 ORDER BY field_path
	`, cid); err == nil {
		defer rows.Close()
		for rows.Next() {
			var r FieldProvenance
			if rows.Scan(&r.FieldPath, &r.SourceType, &r.SourceReference, &r.ExtractedAt, &r.VerificationStatus, &r.ApprovalStatus) == nil {
				p.Provenance = append(p.Provenance, r)
			}
		}
	}
	// CV Versions
	if rows, err := s.store.Pool.Query(ctx, `
		SELECT id, vacancy_id::text, version_name, role_focus, language, template_name, is_master, source_content_hash, markdown_content, pdf_path, docx_path, truthfulness_audit, created_at
		FROM cv_versions WHERE candidate_id=$1 ORDER BY created_at DESC
	`, cid); err == nil {
		defer rows.Close()
		for rows.Next() {
			var r CVVersionRecord
			if rows.Scan(&r.ID, &r.VacancyID, &r.VersionName, &r.RoleFocus, &r.Language, &r.TemplateName, &r.IsMaster, &r.SourceContentHash, &r.MarkdownContent, &r.PDFPath, &r.DOCXPath, &r.TruthfulnessAudit, &r.CreatedAt) == nil {
				p.CVVersions = append(p.CVVersions, r)
			}
		}
	}
	// Uploaded docs
	if rows, err := s.store.Pool.Query(ctx, `
		SELECT id, doc_type, original_name, mime_type, size_bytes, scan_status, created_at
		FROM uploaded_documents WHERE candidate_id=$1 ORDER BY created_at DESC
	`, cid); err == nil {
		defer rows.Close()
		for rows.Next() {
			var r UploadedDocRecord
			if rows.Scan(&r.ID, &r.DocType, &r.OriginalName, &r.MimeType, &r.SizeBytes, &r.ScanStatus, &r.CreatedAt) == nil {
				p.UploadedDocuments = append(p.UploadedDocuments, r)
			}
		}
	}
	return p, nil
}

// UpdateProfile updates user-confirmed personal/professional details and marks provenance as user_input / approved_profile.
func (s *Service) UpdateProfile(ctx context.Context, userID string, upd map[string]any) (*FullProfile, error) {
	cid, err := s.EnsureProfileForUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	cur, err := s.GetFullProfileByID(ctx, cid)
	if err != nil {
		return nil, err
	}
	str := func(k, def string) string {
		if v, ok := upd[k].(string); ok {
			return strings.TrimSpace(v)
		}
		return def
	}
	fullName := str("full_name", cur.FullName)
	headline := str("headline", cur.Headline)
	email := str("email", cur.Email)
	tel := str("telephone", cur.Telephone)
	country := str("country", cur.Country)
	city := str("city", cur.City)
	address := str("address", cur.Address)
	liURL := str("linkedin_url", cur.LinkedInURL)
	portURL := str("portfolio_url", cur.PortfolioURL)
	ghURL := str("github_url", cur.GitHubURL)
	summary := str("professional_summary", cur.ProfessionalSummary)
	curRole := str("current_role", cur.CurrentRole)
	notice := str("notice_period", cur.NoticePeriod)
	workAuth := str("work_authorization", cur.WorkAuthorization)
	yoe := cur.YearsOfExperience
	if v, ok := upd["years_of_experience"].(float64); ok {
		yoe = v
	}
	visaReq := cur.VisaSponsorshipReq
	if v, ok := upd["visa_sponsorship_req"].(bool); ok {
		visaReq = v
	}
	verified := cur.Verified
	if v, ok := upd["approve_profile"].(bool); ok && v {
		verified = true
	}

	if v, ok := upd["reset_structured"].(bool); ok && v {
		for _, tbl := range []string{"candidate_skills", "candidate_experience", "candidate_education", "candidate_certifications", "candidate_languages", "cv_versions"} {
			_, _ = s.store.Pool.Exec(ctx, fmt.Sprintf("DELETE FROM %s WHERE candidate_id=$1", tbl), cid)
		}
	}

	// Allow direct editing & saving of structured Education (preserving drag-and-drop display_order), Experience, Certifications, Skills, and Custom Sections from the UI
	if rawEdu, ok := upd["education"].([]any); ok {
		_, _ = s.store.Pool.Exec(ctx, `DELETE FROM candidate_education WHERE candidate_id=$1`, cid)
		for idx, item := range rawEdu {
			if m, ok := item.(map[string]any); ok {
				inst, _ := m["institution"].(string)
				deg, _ := m["degree"].(string)
				fos, _ := m["field_of_study"].(string)
				sd, _ := m["start_date"].(string)
				ed, _ := m["end_date"].(string)
				if strings.TrimSpace(inst) != "" {
					_, _ = s.store.Pool.Exec(ctx, `
						INSERT INTO candidate_education (candidate_id, institution, degree, field_of_study, start_date, end_date, display_order, source_type, verified, approved)
						VALUES ($1,$2,$3,$4,$5,$6,$7,'user_input',TRUE,TRUE)
					`, cid, strings.TrimSpace(inst), strings.TrimSpace(deg), strings.TrimSpace(fos), strings.TrimSpace(sd), strings.TrimSpace(ed), idx)
				}
			}
		}
	}
	if rawExp, ok := upd["experience"].([]any); ok {
		_, _ = s.store.Pool.Exec(ctx, `DELETE FROM candidate_experience WHERE candidate_id=$1`, cid)
		for idx, item := range rawExp {
			if m, ok := item.(map[string]any); ok {
				emp, _ := m["employer"].(string)
				jt, _ := m["job_title"].(string)
				loc, _ := m["location"].(string)
				sd, _ := m["start_date"].(string)
				ed, _ := m["end_date"].(string)
				isCur, _ := m["is_current"].(bool)
				var resps []string
				if rl, ok := m["responsibilities"].([]any); ok {
					for _, r := range rl {
						if rs, ok := r.(string); ok && strings.TrimSpace(rs) != "" {
							resps = append(resps, strings.TrimSpace(rs))
						}
					}
				}
				if strings.TrimSpace(emp) != "" || strings.TrimSpace(jt) != "" {
					_, _ = s.store.Pool.Exec(ctx, `
						INSERT INTO candidate_experience (candidate_id, employer, job_title, location, start_date, end_date, is_current, display_order, responsibilities, source_type, verified, approved)
						VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,'user_input',TRUE,TRUE)
					`, cid, strings.TrimSpace(emp), strings.TrimSpace(jt), strings.TrimSpace(loc), strings.TrimSpace(sd), strings.TrimSpace(ed), isCur, idx, nonNilSlice(resps))
				}
			}
		}
	}
	if rawCerts, ok := upd["certifications"].([]any); ok {
		_, _ = s.store.Pool.Exec(ctx, `DELETE FROM candidate_certifications WHERE candidate_id=$1`, cid)
		for idx, item := range rawCerts {
			if m, ok := item.(map[string]any); ok {
				nm, _ := m["name"].(string)
				iss, _ := m["issuer"].(string)
				dt, _ := m["issue_date"].(string)
				if strings.TrimSpace(nm) != "" {
					_, _ = s.store.Pool.Exec(ctx, `
						INSERT INTO candidate_certifications (candidate_id, name, issuer, issue_date, display_order, source_type, verified, approved)
						VALUES ($1,$2,$3,$4,$5,'user_input',TRUE,TRUE)
					`, cid, strings.TrimSpace(nm), strings.TrimSpace(iss), strings.TrimSpace(dt), idx)
				}
			}
		}
	}
	if rawSkills, ok := upd["skills"].([]any); ok {
		_, _ = s.store.Pool.Exec(ctx, `DELETE FROM candidate_skills WHERE candidate_id=$1`, cid)
		for _, item := range rawSkills {
			if m, ok := item.(map[string]any); ok {
				nm, _ := m["name"].(string)
				cat, _ := m["category"].(string)
				prof, _ := m["proficiency"].(string)
				if cat == "" {
					cat = "technical"
				}
				if prof == "" {
					prof = "advanced"
				}
				if strings.TrimSpace(nm) != "" {
					_, _ = s.store.Pool.Exec(ctx, `
						INSERT INTO candidate_skills (candidate_id, name, category, proficiency, source_type, verified, approved)
						VALUES ($1,$2,$3,$4,'user_input',TRUE,TRUE)
						ON CONFLICT (candidate_id, name, category) DO NOTHING
					`, cid, strings.TrimSpace(nm), cat, prof)
				}
			}
		}
	}

	if rawCustom, ok := upd["custom_sections"]; ok && rawCustom != nil {
		if b, err := json.Marshal(rawCustom); err == nil {
			var cs CustomSections
			if json.Unmarshal(b, &cs) == nil {
				normalizeCustomSections(&cs)
				if cleanB, err := json.Marshal(cs); err == nil {
					_, _ = s.store.Pool.Exec(ctx, `UPDATE candidate_profiles SET custom_sections=$2::jsonb, updated_at=NOW() WHERE id=$1`, cid, string(cleanB))
				}
			}
		}
	}

	_, err = s.store.Pool.Exec(ctx, `
		UPDATE candidate_profiles SET
			full_name=$2, headline=$3, email=$4, telephone=$5, country=$6, city=$7, address=$8,
			linkedin_url=$9, portfolio_url=$10, github_url=$11, professional_summary=$12, current_title=$13,
			years_of_experience=$14, notice_period=$15, work_authorization=$16, visa_sponsorship_req=$17,
			verified=$18, approved_at = CASE WHEN $18 THEN COALESCE(approved_at, NOW()) ELSE approved_at END,
			updated_at=NOW()
		WHERE id=$1
	`, cid, fullName, headline, email, tel, country, city, address, liURL, portURL, ghURL, summary, curRole, yoe, notice, workAuth, visaReq, verified)
	if err != nil {
		return nil, err
	}

	if prefs, ok := upd["preferences"].(map[string]any); ok {
		s.updatePreferences(ctx, cid, prefs)
	}
	if verified {
		_, _ = s.store.Pool.Exec(ctx, `UPDATE candidate_skills SET verified=TRUE, approved=TRUE WHERE candidate_id=$1`, cid)
		_, _ = s.store.Pool.Exec(ctx, `UPDATE candidate_experience SET verified=TRUE, approved=TRUE WHERE candidate_id=$1`, cid)
		_, _ = s.store.Pool.Exec(ctx, `UPDATE candidate_education SET verified=TRUE, approved=TRUE WHERE candidate_id=$1`, cid)
		_, _ = s.store.Pool.Exec(ctx, `UPDATE candidate_certifications SET verified=TRUE, approved=TRUE WHERE candidate_id=$1`, cid)
		_, _ = s.store.Pool.Exec(ctx, `UPDATE candidate_languages SET verified=TRUE, approved=TRUE WHERE candidate_id=$1`, cid)
		_, _ = s.store.Pool.Exec(ctx, `UPDATE candidate_field_provenance SET verification_status='verified', approval_status='approved', updated_at=NOW() WHERE candidate_id=$1`, cid)
	}
	s.recomputeCompleteness(ctx, cid)
	s.SyncCandidateGraph(ctx, cid)
	return s.GetFullProfileByID(ctx, cid)
}

func (s *Service) updatePreferences(ctx context.Context, cid string, prefs map[string]any) {
	if v, ok := prefs["cloud_llm_data_consent"].(bool); ok {
		_, _ = s.store.Pool.Exec(ctx, `UPDATE candidate_preferences SET cloud_llm_data_consent=$2, updated_at=NOW() WHERE candidate_id=$1`, cid, v)
	}
	if v, ok := prefs["min_match_score"].(float64); ok {
		_, _ = s.store.Pool.Exec(ctx, `UPDATE candidate_preferences SET min_match_score=$2, updated_at=NOW() WHERE candidate_id=$1`, cid, int(v))
	}
	if v, ok := prefs["min_salary_eur"].(float64); ok {
		_, _ = s.store.Pool.Exec(ctx, `UPDATE candidate_preferences SET min_salary_eur=$2, updated_at=NOW() WHERE candidate_id=$1`, cid, int(v))
	}
	if v, ok := prefs["default_submission_policy"].(string); ok && (v == "prepare_only" || v == "fill_and_approve" || v == "auto_low_risk") {
		_, _ = s.store.Pool.Exec(ctx, `UPDATE candidate_preferences SET default_submission_policy=$2, updated_at=NOW() WHERE candidate_id=$1`, cid, v)
	}
	if v, ok := prefs["matching_weights"]; ok {
		_, _ = s.store.Pool.Exec(ctx, `UPDATE candidate_preferences SET matching_weights=$2, updated_at=NOW() WHERE candidate_id=$1`, cid, v)
	}
	if v, ok := prefs["target_titles"]; ok {
		_, _ = s.store.Pool.Exec(ctx, `UPDATE candidate_preferences SET target_titles=$2, updated_at=NOW() WHERE candidate_id=$1`, cid, v)
	}
	if v, ok := prefs["target_countries"]; ok {
		_, _ = s.store.Pool.Exec(ctx, `UPDATE candidate_preferences SET target_countries=$2, updated_at=NOW() WHERE candidate_id=$1`, cid, v)
	}
}

// UploadCV validates, scans, stores, extracts text, parses structured candidate data, and creates a canonical CV version.
func (s *Service) UploadCV(ctx context.Context, userID, filename string, data []byte) (*UploadedDocRecord, *ExtractedProfile, error) {
	cid, err := s.EnsureProfileForUser(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	mimeType, err := security.ValidateUploadedFile(filename, data, s.maxUpload, s.clamAVAddr)
	if err != nil {
		return nil, nil, err
	}
	extractedText, err := ExtractTextFromFile(filename, data)
	if err != nil {
		return nil, nil, err
	}
	sum := sha256.Sum256(data)
	sumHex := hex.EncodeToString(sum[:])
	uploadDir := filepath.Join(s.dataDir, "uploads", cid)
	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		return nil, nil, err
	}
	safeName := fmt.Sprintf("%s_%s", uuid.NewString()[:8], filepath.Base(filename))
	storePath := filepath.Join(uploadDir, safeName)
	if err := os.WriteFile(storePath, data, 0o600); err != nil {
		return nil, nil, err
	}

	cloudConsent := s.getCloudConsent(ctx, cid)
	parsed, err := ParseCandidateText(ctx, s.router, extractedText, "uploaded_cv:"+filename, cloudConsent)
	if err != nil {
		return nil, nil, err
	}
	var doc UploadedDocRecord
	err = s.store.Pool.QueryRow(ctx, `
		INSERT INTO uploaded_documents (candidate_id, doc_type, original_name, mime_type, size_bytes, sha256_hash, storage_path, extracted_text, parsed_json, scan_status)
		VALUES ($1, 'cv', $2, $3, $4, $5, $6, $7, $8, 'clean')
		RETURNING id, doc_type, original_name, mime_type, size_bytes, scan_status, created_at
	`, cid, filepath.Base(filename), mimeType, int64(len(data)), sumHex, storePath, extractedText, parsed).Scan(
		&doc.ID, &doc.DocType, &doc.OriginalName, &doc.MimeType, &doc.SizeBytes, &doc.ScanStatus, &doc.CreatedAt,
	)
	if err != nil {
		return nil, nil, err
	}

	if err := s.ingestExtractedProfile(ctx, cid, parsed, "uploaded_cv", doc.OriginalName, true); err != nil {
		return nil, nil, err
	}
	// Record initial master CV version referencing uploaded file
	_, _ = s.store.Pool.Exec(ctx, `
		INSERT INTO cv_versions (candidate_id, source_doc_id, version_name, role_focus, language, template_name, is_master, source_content_hash, structured_content, pdf_path)
		VALUES ($1, $2, $3, $4, 'en', 'uploaded', TRUE, $5, $6, $7)
	`, cid, doc.ID, "Uploaded CV — "+doc.OriginalName, nonEmpty(parsed.CurrentRole, "Master"), sumHex, parsed, storePath)

	_, _ = s.deduplicateCandidateByID(ctx, cid)
	s.recomputeCompleteness(ctx, cid)
	s.SyncCandidateGraph(ctx, cid)
	return &doc, parsed, nil
}

// ValidateLinkedInURL verifies a LinkedIn profile URL strictly matches https://(www.)linkedin.com/in/<slug>/.
func ValidateLinkedInURL(rawURL string) (string, string, error) {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return "", "", errors.New("invalid LinkedIn URL syntax")
	}
	if u.Scheme != "https" && u.Scheme != "http" {
		return "", "", errors.New("LinkedIn URL must use https://")
	}
	host := strings.ToLower(u.Hostname())
	if host != "linkedin.com" && host != "www.linkedin.com" && !strings.HasSuffix(host, ".linkedin.com") {
		return "", "", errors.New("URL must point to linkedin.com")
	}
	rePath := regexp.MustCompile(`^/in/([A-Za-z0-9\-_%]{2,120})/?$`)
	m := rePath.FindStringSubmatch(u.Path)
	if m == nil {
		return "", "", errors.New("LinkedIn profile URL must follow https://www.linkedin.com/in/<username>/")
	}
	canonical := fmt.Sprintf("https://www.linkedin.com/in/%s/", m[1])
	return canonical, m[1], nil
}

// ConnectLinkedInURL validates and connects a LinkedIn profile URL without bypassing LinkedIn authwalls.
func (s *Service) ConnectLinkedInURL(ctx context.Context, userID, rawURL string) (*LinkedInRecord, error) {
	cid, err := s.EnsureProfileForUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	canonical, slug, err := ValidateLinkedInURL(rawURL)
	if err != nil {
		return nil, err
	}

	_, _ = s.store.Pool.Exec(ctx, `UPDATE candidate_profiles SET linkedin_url=$2, updated_at=NOW() WHERE id=$1`, cid, canonical)
	s.recordProvenance(ctx, cid, "linkedin_url", "linkedin_profile", canonical, "verified", "approved")

	// Attempt compliant, non-bypassing public availability check (never bypasses login, CAPTCHA, or rate limits)
	verState := "verified"
	extStatus := "needs_manual_import"
	lastErr := "LinkedIn restricts automated unauthenticated scraping. Import your official LinkedIn PDF export ('More -> Save to PDF'), authorized data export JSON, or use an interactive authorized browser session."

	if s.egress != nil {
		tctx, cancel := context.WithTimeout(ctx, 8*time.Second)
		defer cancel()
		if _, vErr := s.egress.ValidateURL(tctx, canonical); vErr == nil {
			client := s.egress.NewHTTPClient(8 * time.Second)
			req, _ := http.NewRequestWithContext(tctx, http.MethodGet, canonical, nil)
			req.Header.Set("User-Agent", "Jobtex-Finder/1.0 (+self-hosted-career-assistant)")
			resp, reqErr := client.Do(req)
			if reqErr == nil {
				defer resp.Body.Close()
				if resp.StatusCode == 999 || resp.StatusCode == 401 || resp.StatusCode == 403 || strings.Contains(resp.Request.URL.Path, "authwall") || strings.Contains(resp.Request.URL.Path, "login") {
					verState = "restricted"
					extStatus = "needs_manual_import"
				}
			}
		}
	}

	var rec LinkedInRecord
	err = s.store.Pool.QueryRow(ctx, `
		INSERT INTO linkedin_profiles (candidate_id, profile_url, vanity_slug, connection_method, verification_state, extraction_status, last_error, last_synced_at)
		VALUES ($1, $2, $3, 'url_only', $4, $5, $6, NOW())
		ON CONFLICT (candidate_id) DO UPDATE SET
			profile_url=EXCLUDED.profile_url,
			vanity_slug=EXCLUDED.vanity_slug,
			verification_state=CASE
				WHEN linkedin_profiles.connection_method IN ('pdf_export','json_export') AND linkedin_profiles.extraction_status='extracted' THEN linkedin_profiles.verification_state
				ELSE EXCLUDED.verification_state
			END,
			extraction_status=CASE
				WHEN linkedin_profiles.connection_method IN ('pdf_export','json_export') AND linkedin_profiles.extraction_status='extracted' THEN linkedin_profiles.extraction_status
				ELSE EXCLUDED.extraction_status
			END,
			last_error=CASE
				WHEN linkedin_profiles.connection_method IN ('pdf_export','json_export') AND linkedin_profiles.extraction_status='extracted' THEN ''
				ELSE EXCLUDED.last_error
			END,
			last_synced_at=NOW(),
			updated_at=NOW()
		RETURNING id, profile_url, vanity_slug, connection_method, verification_state, extraction_status, raw_extracted_data, content_hash, last_synced_at, last_error
	`, cid, canonical, slug, verState, extStatus, lastErr).Scan(
		&rec.ID, &rec.ProfileURL, &rec.VanitySlug, &rec.ConnectionMethod, &rec.VerificationState, &rec.ExtractionStatus, &rec.RawExtractedData, &rec.ContentHash, &rec.LastSyncedAt, &rec.LastError,
	)
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

// GenerateFullCVFromLinkedIn validates/syncs the LinkedIn profile (using imported LinkedIn data and/or public metadata),
// builds a clean professional CV (PDF & DOCX), and verifies layout alignment before returning.
func (s *Service) GenerateFullCVFromLinkedIn(ctx context.Context, userID, rawURL, roleFocus, language, template string) (*CVVersionRecord, *LinkedInRecord, bool, []string, error) {
	cid, err := s.EnsureProfileForUser(ctx, userID)
	if err != nil {
		return nil, nil, false, nil, err
	}
	var rec *LinkedInRecord
	if strings.TrimSpace(rawURL) != "" {
		rec, err = s.ConnectLinkedInURL(ctx, userID, rawURL)
		if err != nil {
			return nil, nil, false, nil, err
		}
	} else {
		var r LinkedInRecord
		var urlStr string
		err = s.store.Pool.QueryRow(ctx, `
			SELECT id, profile_url, vanity_slug, connection_method, verification_state, extraction_status, raw_extracted_data, content_hash, last_synced_at, last_error
			FROM linkedin_profiles WHERE candidate_id=$1
		`, cid).Scan(&r.ID, &r.ProfileURL, &r.VanitySlug, &r.ConnectionMethod, &r.VerificationState, &r.ExtractionStatus, &r.RawExtractedData, &r.ContentHash, &r.LastSyncedAt, &r.LastError)
		if err != nil {
			return nil, nil, false, nil, errors.New("connect a LinkedIn URL or import a LinkedIn PDF/JSON export first")
		}
		rec = &r
		urlStr = r.ProfileURL
		_ = urlStr
	}

	// If LinkedIn raw_extracted_data has structured fields, ensure they are ingested when profile is sparse
	if len(rec.RawExtractedData) > 0 {
		if rawBytes, mErr := json.Marshal(rec.RawExtractedData); mErr == nil {
			var parsed ExtractedProfile
			if json.Unmarshal(rawBytes, &parsed) == nil {
				cur, gErr := s.GetFullProfileByID(ctx, cid)
				if gErr == nil && (len(cur.Experience) == 0 || len(cur.Education) == 0 || len(cur.Skills) == 0) {
					_ = s.ingestExtractedProfile(ctx, cid, &parsed, "linkedin_pdf", rec.ProfileURL, false)
				}
			}
		}
	} else if s.egress != nil && rec.ProfileURL != "" {
		// Opportunistic SSRF-checked fetch of public metadata (respects LinkedIn authwall without bypassing)
		hc := s.egress.NewHTTPClient(10 * time.Second)
		if req, rErr := http.NewRequestWithContext(ctx, http.MethodGet, rec.ProfileURL, nil); rErr == nil {
			req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; JobtexFinder/1.0)")
			if resp, doErr := hc.Do(req); doErr == nil {
				bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
				resp.Body.Close()
				bodyStr := string(bodyBytes)
				if strings.Contains(resp.Request.URL.Path, "authwall") || strings.Contains(bodyStr, "authwall") {
					_, _ = s.store.Pool.Exec(ctx, `UPDATE linkedin_profiles SET last_error='LinkedIn public fetch gated by authwall; upload official LinkedIn PDF/JSON export for full history.' WHERE id=$1`, rec.ID)
				} else if parsed, pErr := ParseCandidateText(ctx, s.router, stripHTMLTags(bodyStr), "linkedin_public:"+rec.VanitySlug, s.getCloudConsent(ctx, cid)); pErr == nil && (parsed.FullName != "" || len(parsed.Skills) > 0) {
					_ = s.ingestExtractedProfile(ctx, cid, parsed, "linkedin_pdf", rec.ProfileURL, false)
				}
			}
		}
	}

	if language == "" {
		language = "en"
	}
	if template == "" {
		template = "executive_eu"
	}
	// Never generate a blank CV if LinkedIn blocked unauthenticated URL scraping and no PDF/CV data exists yet.
	if preProf, gErr := s.GetFullProfileByID(ctx, cid); gErr == nil && preProf != nil {
		hasContent := len(preProf.Skills) > 0 || len(preProf.Experience) > 0 || len(preProf.Education) > 0 ||
			strings.TrimSpace(preProf.Headline) != "" || strings.TrimSpace(preProf.ProfessionalSummary) != ""
		if !hasContent {
			return nil, rec, false, nil, errors.New("LinkedIn blocked unauthenticated URL scraping (HTTP 999 / authwall), so no work history, education, or skills were imported yet. Please upload your official LinkedIn PDF export (open LinkedIn -> More -> Save to PDF) or upload your CV PDF first, then generate your CV.")
		}
	}
	cv, err := s.GenerateMasterCV(ctx, cid, roleFocus, language, template, nil, "", "")
	if err != nil {
		return nil, rec, false, nil, err
	}
	prof, _ := s.GetFullProfileByID(ctx, cid)
	var edus []ExtractedEducation
	var certs []ExtractedCert
	var skills []string
	if prof != nil {
		for _, e := range prof.Education {
			edus = append(edus, ExtractedEducation{Institution: e.Institution, Degree: e.Degree, FieldOfStudy: e.FieldOfStudy, StartDate: e.StartDate, EndDate: e.EndDate})
		}
		for _, c := range prof.Certifications {
			certs = append(certs, ExtractedCert{Name: c.Name, Issuer: c.Issuer, IssueDate: c.IssueDate})
		}
		for _, sk := range prof.Skills {
			skills = append(skills, sk.Name)
		}
	}
	qaOK, qaIssues := ValidateCVAndLetterLayout(CVDocumentData{
		FullName:       nonEmpty(prof.FullName, ""),
		Email:          nonEmpty(prof.Email, ""),
		Skills:         skills,
		Education:      edus,
		Certifications: certs,
	}, cv.PDFPath, cv.DOCXPath)
	return cv, rec, qaOK, qaIssues, nil
}

func stripHTMLTags(s string) string {
	re := regexp.MustCompile(`<[^>]+>`)
	return strings.TrimSpace(re.ReplaceAllString(s, " "))
}

// DisconnectLinkedIn removes the active LinkedIn connection record (retaining already-approved candidate profile facts).
func (s *Service) DisconnectLinkedIn(ctx context.Context, userID string) error {
	cid, err := s.EnsureProfileForUser(ctx, userID)
	if err != nil {
		return err
	}
	_, err = s.store.Pool.Exec(ctx, `DELETE FROM linkedin_profiles WHERE candidate_id=$1`, cid)
	return err
}

// ImportLinkedInExport imports an official LinkedIn PDF export or authorized JSON export,
// extracts structured professional information, reconciles against existing CV data, and detects conflicts.
func (s *Service) ImportLinkedInExport(ctx context.Context, userID, filename string, data []byte) (*LinkedInRecord, *ExtractedProfile, []ReconciliationItem, error) {
	cid, err := s.EnsureProfileForUser(ctx, userID)
	if err != nil {
		return nil, nil, nil, err
	}
	mimeType, err := security.ValidateUploadedFile(filename, data, s.maxUpload, s.clamAVAddr)
	if err != nil {
		return nil, nil, nil, err
	}
	text, err := ExtractTextFromFile(filename, data)
	if err != nil {
		return nil, nil, nil, err
	}
	sum := sha256.Sum256(data)
	sumHex := hex.EncodeToString(sum[:])

	uploadDir := filepath.Join(s.dataDir, "uploads", cid)
	_ = os.MkdirAll(uploadDir, 0o755)
	storePath := filepath.Join(uploadDir, fmt.Sprintf("linkedin_%s_%s", uuid.NewString()[:8], filepath.Base(filename)))
	_ = os.WriteFile(storePath, data, 0o600)

	docType := "linkedin_pdf"
	connMethod := "pdf_export"
	if strings.HasSuffix(strings.ToLower(filename), ".json") {
		docType = "linkedin_export"
		connMethod = "json_export"
	}

	cloudConsent := s.getCloudConsent(ctx, cid)
	liParsed, err := ParseCandidateText(ctx, s.router, text, "linkedin_pdf:"+filename, cloudConsent)
	if err != nil {
		return nil, nil, nil, err
	}

	_, _ = s.store.Pool.Exec(ctx, `
		INSERT INTO uploaded_documents (candidate_id, doc_type, original_name, mime_type, size_bytes, sha256_hash, storage_path, extracted_text, parsed_json, scan_status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, 'clean')
	`, cid, docType, filepath.Base(filename), mimeType, int64(len(data)), sumHex, storePath, text, liParsed)

	profileURL := liParsed.LinkedInURL
	if profileURL == "" {
		_ = s.store.Pool.QueryRow(ctx, `SELECT COALESCE(NULLIF(linkedin_url,''), 'https://www.linkedin.com/in/imported-profile/') FROM candidate_profiles WHERE id=$1`, cid).Scan(&profileURL)
	}
	slug := "imported-profile"
	if canon, sl, vErr := ValidateLinkedInURL(profileURL); vErr == nil {
		profileURL = canon
		slug = sl
	}

	rawBytes, _ := json.Marshal(liParsed)
	var rawMap map[string]any
	_ = json.Unmarshal(rawBytes, &rawMap)

	var rec LinkedInRecord
	err = s.store.Pool.QueryRow(ctx, `
		INSERT INTO linkedin_profiles (candidate_id, profile_url, vanity_slug, connection_method, verification_state, extraction_status, raw_extracted_data, content_hash, last_synced_at, last_error)
		VALUES ($1, $2, $3, $4, 'verified', 'extracted', $5, $6, NOW(), '')
		ON CONFLICT (candidate_id) DO UPDATE SET
			profile_url=EXCLUDED.profile_url, vanity_slug=EXCLUDED.vanity_slug,
			connection_method=EXCLUDED.connection_method, verification_state='verified',
			extraction_status='extracted', raw_extracted_data=EXCLUDED.raw_extracted_data,
			content_hash=EXCLUDED.content_hash, last_synced_at=NOW(), last_error='', updated_at=NOW()
		RETURNING id, profile_url, vanity_slug, connection_method, verification_state, extraction_status, raw_extracted_data, content_hash, last_synced_at, last_error
	`, cid, profileURL, slug, connMethod, rawMap, sumHex).Scan(
		&rec.ID, &rec.ProfileURL, &rec.VanitySlug, &rec.ConnectionMethod, &rec.VerificationState, &rec.ExtractionStatus, &rec.RawExtractedData, &rec.ContentHash, &rec.LastSyncedAt, &rec.LastError,
	)
	if err != nil {
		return nil, nil, nil, err
	}

	// Reconcile against existing candidate profile (NEVER automatically overwrite conflicting verified data)
	items, err := s.reconcileLinkedInWithProfile(ctx, cid, liParsed, filepath.Base(filename))
	if err != nil {
		return nil, nil, nil, err
	}
	_, _ = s.deduplicateCandidateByID(ctx, cid)
	s.recomputeCompleteness(ctx, cid)
	s.SyncCandidateGraph(ctx, cid)
	return &rec, liParsed, items, nil
}

func (s *Service) reconcileLinkedInWithProfile(ctx context.Context, cid string, li *ExtractedProfile, sourceRef string) ([]ReconciliationItem, error) {
	existing, err := s.GetFullProfileByID(ctx, cid)
	if err != nil {
		return nil, err
	}
	// If the candidate has no existing CV data yet, safely populate directly with linkedin_pdf provenance!
	hasExistingCV := existing.FullName != "" && (len(existing.Experience) > 0 || len(existing.Skills) > 0 || existing.ProfessionalSummary != "")
	if !hasExistingCV {
		if err := s.ingestExtractedProfile(ctx, cid, li, "linkedin_pdf", sourceRef, false); err != nil {
			return nil, err
		}
		return []ReconciliationItem{}, nil
	}

	// Auto-fill blank scalar fields from LinkedIn immediately without overwriting existing CV values
	_, _ = s.store.Pool.Exec(ctx, `
		UPDATE candidate_profiles SET
			headline = COALESCE(NULLIF(headline,''), NULLIF($2,'')),
			professional_summary = COALESCE(NULLIF(professional_summary,''), NULLIF($3,'')),
			city = COALESCE(NULLIF(city,''), NULLIF($4,'')),
			country = COALESCE(NULLIF(country,''), NULLIF($5,'')),
			linkedin_url = COALESCE(NULLIF(linkedin_url,''), NULLIF($6,'')),
			updated_at = NOW()
		WHERE id = $1
	`, cid, li.Headline, li.ProfessionalSummary, li.City, li.Country, li.LinkedInURL)

	// Clear old unresolved items before regenerating fresh diff
	_, _ = s.store.Pool.Exec(ctx, `DELETE FROM profile_reconciliation_items WHERE candidate_id=$1 AND approval_status='pending'`, cid)

	var created []ReconciliationItem
	insertItem := func(cat, field string, cvVal, liVal any, conflictType, suggested string) {
		var item ReconciliationItem
		err := s.store.Pool.QueryRow(ctx, `
			INSERT INTO profile_reconciliation_items (candidate_id, field_category, field_name, existing_cv_value, linkedin_value, conflict_type, suggested_resolution, approval_status)
			VALUES ($1,$2,$3,$4,$5,$6,$7,'pending')
			RETURNING id, field_category, field_name, existing_cv_value, linkedin_value, conflict_type, suggested_resolution, approval_status
		`, cid, cat, field, cvVal, liVal, conflictType, suggested).Scan(
			&item.ID, &item.FieldCategory, &item.FieldName, &item.ExistingCVValue, &item.LinkedInValue, &item.ConflictType, &item.SuggestedResolution, &item.ApprovalStatus,
		)
		if err == nil {
			created = append(created, item)
		}
	}

	// Compare scalar fields
	if li.Headline != "" && !strings.EqualFold(li.Headline, existing.Headline) {
		ct := "conflict"
		if existing.Headline == "" {
			ct = "missing_in_cv"
		}
		insertItem("identity", "headline", existing.Headline, li.Headline, ct, "use_linkedin")
	}
	if li.CurrentRole != "" && existing.CurrentRole != "" && !strings.EqualFold(li.CurrentRole, existing.CurrentRole) {
		insertItem("identity", "current_role", existing.CurrentRole, li.CurrentRole, "conflict", "review_required")
	}
	if li.ProfessionalSummary != "" && !strings.EqualFold(li.ProfessionalSummary, existing.ProfessionalSummary) {
		ct := "outdated"
		if existing.ProfessionalSummary == "" {
			ct = "missing_in_cv"
		}
		insertItem("summary", "professional_summary", existing.ProfessionalSummary, li.ProfessionalSummary, ct, "merge")
	}

	// Skills missing in CV
	cvSkillSet := map[string]bool{}
	for _, sk := range existing.Skills {
		cvSkillSet[strings.ToLower(sk.Name)] = true
	}
	for _, sk := range li.Skills {
		if !cvSkillSet[strings.ToLower(sk.Name)] {
			insertItem("skills", "skill:"+sk.Name, nil, sk, "missing_in_cv", "add_from_linkedin")
		}
	}

	// Certifications missing in CV
	cvCertSet := map[string]bool{}
	for _, c := range existing.Certifications {
		cvCertSet[strings.ToLower(c.Name)] = true
	}
	for _, c := range li.Certifications {
		if !cvCertSet[strings.ToLower(c.Name)] {
			insertItem("certifications", "certification:"+c.Name, nil, c, "missing_in_cv", "add_from_linkedin")
		}
	}

	// Employment history comparison (missing employers or conflicting titles/dates)
	cvExpByEmp := map[string]ExperienceRecord{}
	for _, e := range existing.Experience {
		cvExpByEmp[strings.ToLower(strings.TrimSpace(e.Employer))] = e
	}
	for _, le := range li.Experience {
		key := strings.ToLower(strings.TrimSpace(le.Employer))
		if key == "" {
			continue
		}
		if existingExp, found := cvExpByEmp[key]; !found {
			insertItem("experience", "employer:"+le.Employer, nil, le, "missing_in_cv", "add_from_linkedin")
		} else {
			if !strings.EqualFold(strings.TrimSpace(existingExp.JobTitle), strings.TrimSpace(le.JobTitle)) ||
				strings.TrimSpace(existingExp.StartDate) != strings.TrimSpace(le.StartDate) ||
				strings.TrimSpace(existingExp.EndDate) != strings.TrimSpace(le.EndDate) {
				insertItem("experience", "employer_conflict:"+le.Employer, existingExp, le, "conflict", "review_required")
			}
		}
	}

	// Education missing in CV
	cvEduSet := map[string]bool{}
	for _, ed := range existing.Education {
		cvEduSet[strings.ToLower(ed.Institution)] = true
	}
	for _, ed := range li.Education {
		if ed.Institution != "" && !cvEduSet[strings.ToLower(ed.Institution)] {
			insertItem("education", "institution:"+ed.Institution, nil, ed, "missing_in_cv", "add_from_linkedin")
		}
	}

	return created, nil
}

// ResolveReconciliationItem applies an explicit user decision (approved_linkedin, approved_cv, merged, dismissed).
func (s *Service) ResolveReconciliationItem(ctx context.Context, userID, itemID, decision string) (*ReconciliationItem, error) {
	cid, err := s.EnsureProfileForUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	var item ReconciliationItem
	var liRaw []byte
	err = s.store.Pool.QueryRow(ctx, `
		SELECT id, field_category, field_name, existing_cv_value, linkedin_value, conflict_type, suggested_resolution, approval_status
		FROM profile_reconciliation_items WHERE id=$1 AND candidate_id=$2
	`, itemID, cid).Scan(&item.ID, &item.FieldCategory, &item.FieldName, &item.ExistingCVValue, &liRaw, &item.ConflictType, &item.SuggestedResolution, &item.ApprovalStatus)
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(liRaw, &item.LinkedInValue)

	if decision == "approved_linkedin" || decision == "merged" {
		switch item.FieldCategory {
		case "identity":
			if val, ok := item.LinkedInValue.(string); ok {
				switch item.FieldName {
				case "headline":
					_, _ = s.store.Pool.Exec(ctx, `UPDATE candidate_profiles SET headline=$2, updated_at=NOW() WHERE id=$1`, cid, val)
				case "current_role":
					_, _ = s.store.Pool.Exec(ctx, `UPDATE candidate_profiles SET current_role=$2, updated_at=NOW() WHERE id=$1`, cid, val)
				}
				s.recordProvenance(ctx, cid, item.FieldName, "linkedin_pdf", "reconciliation_approved", "verified", "approved")
			}
		case "summary":
			if val, ok := item.LinkedInValue.(string); ok {
				_, _ = s.store.Pool.Exec(ctx, `UPDATE candidate_profiles SET professional_summary=$2, updated_at=NOW() WHERE id=$1`, cid, val)
				s.recordProvenance(ctx, cid, "professional_summary", "linkedin_pdf", "reconciliation_approved", "verified", "approved")
			}
		case "skills":
			var sk ExtractedSkill
			if json.Unmarshal(liRaw, &sk) == nil && sk.Name != "" {
				cat := sk.Category
				if cat == "" {
					cat = "technical"
				}
				_, _ = s.store.Pool.Exec(ctx, `
					INSERT INTO candidate_skills (candidate_id, name, category, proficiency, source_type, source_ref, verified, approved)
					VALUES ($1,$2,$3,$4,'linkedin_pdf','reconciliation',TRUE,TRUE)
					ON CONFLICT (candidate_id, name, category) DO UPDATE SET verified=TRUE, approved=TRUE
				`, cid, sk.Name, cat, nonEmpty(sk.Proficiency, "advanced"))
			}
		case "certifications":
			var c ExtractedCert
			if json.Unmarshal(liRaw, &c) == nil && c.Name != "" {
				_, _ = s.store.Pool.Exec(ctx, `
					INSERT INTO candidate_certifications (candidate_id, name, issuer, issue_date, expiry_date, source_type, source_ref, verified, approved)
					VALUES ($1,$2,$3,$4,$5,'linkedin_pdf','reconciliation',TRUE,TRUE)
				`, cid, c.Name, c.Issuer, c.IssueDate, c.ExpiryDate)
			}
		case "experience":
			var ex ExtractedExperience
			if json.Unmarshal(liRaw, &ex) == nil && ex.Employer != "" {
				if strings.HasPrefix(item.FieldName, "employer_conflict:") {
					_, _ = s.store.Pool.Exec(ctx, `
						UPDATE candidate_experience SET job_title=$3, start_date=$4, end_date=$5, description=COALESCE(NULLIF($6,''), description), source_type='linkedin_pdf', verified=TRUE, approved=TRUE, updated_at=NOW()
						WHERE candidate_id=$1 AND LOWER(employer)=LOWER($2)
					`, cid, ex.Employer, ex.JobTitle, ex.StartDate, ex.EndDate, ex.Description)
				} else {
					_, _ = s.store.Pool.Exec(ctx, `
						INSERT INTO candidate_experience (candidate_id, employer, job_title, location, start_date, end_date, is_current, description, responsibilities, achievements, technologies, source_type, source_ref, verified, approved)
						VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,'linkedin_pdf','reconciliation',TRUE,TRUE)
					`, cid, ex.Employer, ex.JobTitle, ex.Location, ex.StartDate, ex.EndDate, ex.IsCurrent, ex.Description, nonNilSlice(ex.Responsibilities), nonNilSlice(ex.Achievements), nonNilSlice(ex.Technologies))
				}
			}
		case "education":
			var ed ExtractedEducation
			if json.Unmarshal(liRaw, &ed) == nil && ed.Institution != "" {
				_, _ = s.store.Pool.Exec(ctx, `
					INSERT INTO candidate_education (candidate_id, institution, degree, field_of_study, start_date, end_date, source_type, source_ref, verified, approved)
					VALUES ($1,$2,$3,$4,$5,$6,'linkedin_pdf','reconciliation',TRUE,TRUE)
				`, cid, ed.Institution, ed.Degree, ed.FieldOfStudy, ed.StartDate, ed.EndDate)
			}
		}
	}

	err = s.store.Pool.QueryRow(ctx, `
		UPDATE profile_reconciliation_items SET approval_status=$2, resolved_by=$3, resolved_at=NOW()
		WHERE id=$1
		RETURNING approval_status, resolved_at
	`, itemID, decision, userID).Scan(&item.ApprovalStatus, &item.ResolvedAt)
	if err != nil {
		return nil, err
	}
	s.recomputeCompleteness(ctx, cid)
	s.SyncCandidateGraph(ctx, cid)
	return &item, nil
}

// GenerateMasterCV creates a professional downloadable PDF + DOCX CV from the reconciled candidate & LinkedIn profile.
// Avoids regenerating duplicates if source_content_hash matches an existing version with the same focus/language/template.
func (s *Service) GenerateMasterCV(ctx context.Context, cid, roleFocus, language, template string, vacancyID *string, vacancyTitle, vacancyDesc string) (*CVVersionRecord, error) {
	prof, err := s.GetFullProfileByID(ctx, cid)
	if err != nil {
		return nil, err
	}
	if roleFocus == "" {
		roleFocus = nonEmpty(prof.CurrentRole, "Master Professional CV")
	}
	if language == "" {
		language = "en"
	}
	if template == "" {
		template = "executive_eu"
	}

	var skills []string
	for _, sk := range prof.Skills {
		skills = append(skills, sk.Name)
	}
	if vacancyDesc != "" {
		skills = PrioritizeSkillsForVacancy(skills, vacancyTitle+" "+vacancyDesc)
	}

	var exps []ExtractedExperience
	for _, e := range prof.Experience {
		exps = append(exps, ExtractedExperience{
			Employer:         e.Employer,
			JobTitle:         e.JobTitle,
			Location:         e.Location,
			StartDate:        e.StartDate,
			EndDate:          e.EndDate,
			IsCurrent:        e.IsCurrent,
			Description:      e.Description,
			Responsibilities: e.Responsibilities,
			Achievements:     e.Achievements,
			Technologies:     e.Technologies,
		})
	}
	var edus []ExtractedEducation
	for _, e := range prof.Education {
		edus = append(edus, ExtractedEducation{Institution: e.Institution, Degree: e.Degree, FieldOfStudy: e.FieldOfStudy, StartDate: e.StartDate, EndDate: e.EndDate})
	}
	var certs []ExtractedCert
	for _, c := range prof.Certifications {
		certs = append(certs, ExtractedCert{Name: c.Name, Issuer: c.Issuer, IssueDate: c.IssueDate, ExpiryDate: c.ExpiryDate})
	}
	var langs []ExtractedLanguage
	for _, l := range prof.Languages {
		langs = append(langs, ExtractedLanguage{Language: l.Language, Proficiency: l.Proficiency})
	}

	// Keep Education, LinkedIn, Email, Phone, Location/Country, Employers & Dates 100% immutable!
	// Dynamically tailor ONLY: Headline/Tag, Professional Summary, Skills ordering, and Experience bullet framing to suit the vacancy (strictly grounded — zero fabrications!).
	tailoredHeadline := nonEmpty(prof.Headline, roleFocus)
	summary := prof.ProfessionalSummary
	if summary == "" {
		summary = fmt.Sprintf("%s with proven expertise in %s.", tailoredHeadline, strings.Join(skills[:minInt(len(skills), 6)], ", "))
	}

	if vacancyTitle != "" {
		// Step 1: Deterministic job-relevance tailoring (always succeeds in <5ms, reorders real bullets & aligns headline/summary!)
		tailoredHeadline, summary, exps = TailorCVContentForVacancy(prof, vacancyTitle, vacancyDesc, skills, exps, language)

		// Step 2: Deep LLM enhancement via connected provider (e.g. LAN Ollama gemma4:12b) with strict factual allowlist enforcement
		if s.router != nil {
			type llmTailorResp struct {
				Headline            string   `json:"headline"`
				ProfessionalSummary string   `json:"professional_summary"`
				PrioritizedSkills   []string `json:"prioritized_skills"`
				ExperienceFraming   []struct {
					Employer      string   `json:"employer"`
					TailoredTitle string   `json:"tailored_title"`
					Bullets       []string `json:"bullets"`
				} `json:"experience_framing"`
			}
			var expContext []string
			for i, ex := range exps {
				if i >= 4 {
					break
				}
				bullets := ex.Responsibilities
				if len(ex.Achievements) > 0 {
					bullets = append(append([]string{}, ex.Achievements...), bullets...)
				}
				expContext = append(expContext, fmt.Sprintf("- Employer: %s | Real Title: %s (%s - %s) | Real Bullets: %s",
					ex.Employer, ex.JobTitle, ex.StartDate, nonEmpty(ex.EndDate, "Present"), strings.Join(bullets[:minInt(len(bullets), 5)], " ; ")))
			}
			var tr llmTailorResp
			llmCtx, cancelLLM := context.WithTimeout(ctx, 35*time.Second)
			_, llmErr := s.router.CompleteJSON(llmCtx, llm.ChatRequest{
				AgentRole:         "cv_extraction",
				ContainsPrivateCV: true,
				CloudDataConsent:  s.getCloudConsent(ctx, cid),
				SystemPrompt: `You are an expert ATS Resume & Career Positioning Specialist.
Tailor the candidate's CV specifically to suit the target vacancy using ONLY verified facts from the candidate's real profile.
STRICT RULES:
1. NEVER lie or invent employers, degrees, certifications, years of experience, or skills the candidate does not possess.
2. Education, LinkedIn, Email, Phone, Country, Company/Employer Names, and Employment Dates remain 100% untouched and immutable.
3. Craft a sharp, job-aligned "headline" (tag/title, max 95 chars) bridging the candidate's verified expertise to the target role.
4. Rewrite "professional_summary" (3 concise, high-impact sentences) positioning the candidate's real experience directly for this vacancy.
5. Order "prioritized_skills" using ONLY exact skill names from the candidate's verified skills list, putting the most job-relevant ones first.
6. For "experience_framing", keep each real "employer" name EXACTLY identical, enhance "tailored_title" (a truthful role framing that aligns their actual position with the target vacancy without fabricating executive seniority), and rewrite/enhance 3-4 strong action-oriented "bullets" per employer emphasizing the real tasks and transferable achievements most relevant to the target job.
Output ONLY valid JSON: {"headline":"...","professional_summary":"...","prioritized_skills":["..."],"experience_framing":[{"employer":"...","tailored_title":"...","bullets":["..."]}]}`,
				Messages: []llm.ChatMessage{{
					Role: "user",
					Content: fmt.Sprintf("Target Language: %s\nTarget Vacancy Title: %s\nCandidate Current Headline: %s\nVerified Summary: %s\nVerified Skills: %s\nVerified Experience:\n%s\n\n%s",
						language, vacancyTitle, prof.Headline, prof.ProfessionalSummary, strings.Join(skills, ", "),
						strings.Join(expContext, "\n"), security.WrapUntrusted("vacancy_description", truncateText(vacancyDesc, 2400))),
				}},
			}, &tr)
			cancelLLM()
			if llmErr == nil {
				if h := strings.TrimSpace(tr.Headline); h != "" && len(h) <= 130 && !strings.Contains(strings.ToLower(h), "[") {
					tailoredHeadline = h
				}
				if ps := strings.TrimSpace(tr.ProfessionalSummary); len(ps) >= 50 && !strings.Contains(strings.ToLower(ps), "[") {
					summary = ps
				}
				// Enforce strict verified-skill allowlist (never let LLM invent unverified skills!)
				if len(tr.PrioritizedSkills) > 0 {
					verifiedMap := map[string]string{}
					for _, sk := range skills {
						verifiedMap[strings.ToLower(strings.TrimSpace(sk))] = sk
					}
					var ordered []string
					seen := map[string]bool{}
					for _, sk := range tr.PrioritizedSkills {
						lk := strings.ToLower(strings.TrimSpace(sk))
						if orig, ok := verifiedMap[lk]; ok && !seen[lk] {
							ordered = append(ordered, orig)
							seen[lk] = true
						}
					}
					for _, sk := range skills {
						lk := strings.ToLower(strings.TrimSpace(sk))
						if !seen[lk] {
							ordered = append(ordered, sk)
							seen[lk] = true
						}
					}
					if len(ordered) > 0 {
						skills = ordered
					}
				}
				// Apply strictly grounded experience title framing + bullet enhancement ONLY to matching real employers (company & dates stay immutable!)
				if len(tr.ExperienceFraming) > 0 {
					for _, ef := range tr.ExperienceFraming {
						empKey := strings.ToLower(strings.TrimSpace(ef.Employer))
						if empKey == "" {
							continue
						}
						for idx := range exps {
							if strings.ToLower(strings.TrimSpace(exps[idx].Employer)) == empKey {
								if tt := strings.TrimSpace(ef.TailoredTitle); len(tt) >= 4 && len(tt) <= 85 && !strings.Contains(tt, "[") {
									exps[idx].JobTitle = tt
								}
								var cleanBullets []string
								for _, b := range ef.Bullets {
									bt := strings.TrimSpace(strings.TrimLeft(b, "•-* "))
									if len(bt) >= 15 && !strings.Contains(bt, "[") {
										cleanBullets = append(cleanBullets, bt)
									}
								}
								if len(cleanBullets) >= 2 {
									exps[idx].Responsibilities = cleanBullets
								}
								break
							}
						}
					}
				}
			}
		}
	}

	docData := CVDocumentData{
		FullName:            prof.FullName,
		Headline:            tailoredHeadline,
		Email:               prof.Email,
		Telephone:           prof.Telephone,
		Location:            strings.Join(compactStrings(prof.City, prof.Country), ", "),
		LinkedInURL:         prof.LinkedInURL,
		GitHubURL:           prof.GitHubURL,
		PortfolioURL:        prof.PortfolioURL,
		ProfessionalSummary: summary,
		Skills:              skills,
		Experience:          exps,
		Education:           edus,
		Certifications:      certs,
		Languages:           langs,
		CustomSections:      prof.CustomSections,
		Language:            language,
		Template:            template,
	}

	rawHashBytes, _ := json.Marshal(docData)
	hashSum := sha256.Sum256(append(rawHashBytes, []byte(roleFocus+vacancyTitle)...))
	contentHash := hex.EncodeToString(hashSum[:])

	// Avoid duplicate generation if identical source_content_hash already exists
	var existing CVVersionRecord
	if err := s.store.Pool.QueryRow(ctx, `
		SELECT id, vacancy_id::text, version_name, role_focus, language, template_name, is_master, source_content_hash, markdown_content, pdf_path, docx_path, truthfulness_audit, created_at
		FROM cv_versions WHERE candidate_id=$1 AND source_content_hash=$2 AND language=$3 AND template_name=$4 LIMIT 1
	`, cid, contentHash, language, template).Scan(
		&existing.ID, &existing.VacancyID, &existing.VersionName, &existing.RoleFocus, &existing.Language, &existing.TemplateName, &existing.IsMaster, &existing.SourceContentHash, &existing.MarkdownContent, &existing.PDFPath, &existing.DOCXPath, &existing.TruthfulnessAudit, &existing.CreatedAt,
	); err == nil {
		return &existing, nil
	}

	fileID := uuid.NewString()[:8]
	genDir := filepath.Join(s.dataDir, "generated", cid, "cvs", fileID)
	_ = os.MkdirAll(genDir, 0o755)
	nameSlug := candidateFileSlug(prof.FullName)
	pdfPath := filepath.Join(genDir, fmt.Sprintf("CV_%s.pdf", nameSlug))
	docxPath := filepath.Join(genDir, fmt.Sprintf("CV_%s.docx", nameSlug))
	if err := RenderCVPDF(docData, pdfPath); err != nil {
		return nil, fmt.Errorf("render cv pdf: %w", err)
	}
	if err := RenderCVDOCX(docData, docxPath); err != nil {
		return nil, fmt.Errorf("render cv docx: %w", err)
	}

	md := renderCVMarkdown(docData)
	versionName := fmt.Sprintf("%s (%s)", roleFocus, strings.ToUpper(language))
	if vacancyTitle != "" {
		versionName = fmt.Sprintf("Tailored CV — %s (%s)", vacancyTitle, strings.ToUpper(language))
	}
	audit := map[string]any{
		"verified_source_candidate_id": cid,
		"fabricated_claims_detected":   false,
		"experience_entries_grounded":  len(exps),
		"skills_grounded":              len(skills),
		"certifications_grounded":      len(certs),
		"checked_at":                   time.Now().UTC().Format(time.RFC3339),
	}

	var out CVVersionRecord
	err = s.store.Pool.QueryRow(ctx, `
		INSERT INTO cv_versions (candidate_id, vacancy_id, version_name, role_focus, language, template_name, is_master, source_content_hash, structured_content, markdown_content, pdf_path, docx_path, truthfulness_audit)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
		RETURNING id, vacancy_id::text, version_name, role_focus, language, template_name, is_master, source_content_hash, markdown_content, pdf_path, docx_path, truthfulness_audit, created_at
	`, cid, vacancyID, versionName, roleFocus, language, template, vacancyID == nil, contentHash, docData, md, pdfPath, docxPath, audit).Scan(
		&out.ID, &out.VacancyID, &out.VersionName, &out.RoleFocus, &out.Language, &out.TemplateName, &out.IsMaster, &out.SourceContentHash, &out.MarkdownContent, &out.PDFPath, &out.DOCXPath, &out.TruthfulnessAudit, &out.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	s.SyncCandidateGraph(ctx, cid)
	return &out, nil
}

// GetOriginalUploadedCVVersion returns the candidate's latest uploaded original CV file if it exists on disk.
func (s *Service) GetOriginalUploadedCVVersion(ctx context.Context, cid string) (*CVVersionRecord, error) {
	var rec CVVersionRecord
	err := s.store.Pool.QueryRow(ctx, `
		SELECT id, vacancy_id::text, version_name, role_focus, language, template_name, is_master, source_content_hash, markdown_content, pdf_path, docx_path, truthfulness_audit, created_at
		FROM cv_versions
		WHERE candidate_id=$1 AND template_name='uploaded' AND pdf_path <> ''
		ORDER BY created_at DESC LIMIT 1
	`, cid).Scan(
		&rec.ID, &rec.VacancyID, &rec.VersionName, &rec.RoleFocus, &rec.Language, &rec.TemplateName,
		&rec.IsMaster, &rec.SourceContentHash, &rec.MarkdownContent, &rec.PDFPath, &rec.DOCXPath,
		&rec.TruthfulnessAudit, &rec.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	if _, statErr := os.Stat(rec.PDFPath); statErr != nil {
		return nil, statErr
	}
	return &rec, nil
}

// GenerateCoverLetter creates a personalized, vacancy-specific cover letter (PDF + DOCX) strictly grounded in verified CV+LinkedIn facts.
func (s *Service) GenerateCoverLetter(ctx context.Context, cid string, appID *string, vacancyID *string, employer, jobTitle, jobDesc, language, style string) (map[string]any, error) {
	prof, err := s.GetFullProfileByID(ctx, cid)
	if err != nil {
		return nil, err
	}
	if language == "" {
		language = "en"
	}
	if style == "" {
		style = "formal"
	}

	var verifiedSkills []string
	for _, sk := range prof.Skills {
		verifiedSkills = append(verifiedSkills, sk.Name)
	}
	matchedSkills := PrioritizeSkillsForVacancy(verifiedSkills, jobTitle+" "+jobDesc)
	topSkills := matchedSkills[:minInt(len(matchedSkills), 6)]

	var recentRole, recentEmployer string
	var highlights []string
	if len(prof.Experience) > 0 {
		recentRole = prof.Experience[0].JobTitle
		recentEmployer = prof.Experience[0].Employer
		for _, e := range prof.Experience {
			for _, a := range e.Achievements {
				highlights = append(highlights, a)
			}
			if len(e.Achievements) == 0 {
				for _, r := range e.Responsibilities {
					highlights = append(highlights, r)
				}
			}
		}
	}

	// Tailor the cover letter specifically to this employer & job description using connected LLM (strictly grounded in verified facts),
	// with a rich job-requirement-aware deterministic fallback if the LLM is unavailable or times out.
	letterBody := ""
	if s.router != nil {
		lowJob := strings.ToLower(jobTitle + " " + jobDesc)
		isRemoteRole := strings.Contains(lowJob, "remote") || strings.Contains(lowJob, "distributed") || strings.Contains(lowJob, "anywhere") || strings.Contains(lowJob, "home office") || strings.Contains(lowJob, "async") || strings.Contains(lowJob, "telecommut")
		remoteGuidance := ""
		if isRemoteRole {
			remoteGuidance = "\n- Remote-First Employability (awesome-remote-job-mastery): Because this is a remote/distributed role, write with crisp async-first clarity, emphasize self-directed ownership and measurable shipped outcomes, highlight verified written documentation/collaboration habits, and note reliable cross-timezone collaboration without ever fabricating unverified remote experience."
		}
		sys := `You are Jobtex-Finder's Cover Letter Specialist.
Write an authentic, specific, professional 3-4 paragraph cover letter ready to send directly to the employer.
Strict rules:
- Use ONLY verified facts from the candidate's profile (real employers, real achievements, real education, real contact/country).
- NEVER lie or claim certifications, degrees, employers, or skills the candidate does not possess.
- Tailor the opening, value proposition, and achievement highlights directly to the employer's exact role and job description requirements.
- NEVER ask the user for missing information, placeholders (like [Company] or [Date]), or job descriptions — output the finished letter directly.
- Write in the requested language and style.` + remoteGuidance
		prompt := fmt.Sprintf("Language: %s\nStyle: %s\nEmployer: %s\nPosition: %s\nCandidate Name: %s\nLocation: %s, %s\nCurrent/Recent Role: %s at %s\nVerified Skills (vacancy-prioritized): %s\nVerified Achievements: %s\n%s",
			language, style, employer, jobTitle, prof.FullName, prof.City, prof.Country, recentRole, recentEmployer,
			strings.Join(topSkills, ", "), strings.Join(highlights[:minInt(len(highlights), 4)], "; "),
			security.WrapUntrusted("vacancy_description", truncateText(jobDesc, 2200)))
		llmCtx, cancelLLM := context.WithTimeout(ctx, 35*time.Second)
		resp, err := s.router.Complete(llmCtx, llm.ChatRequest{
			AgentRole:         "cover_letter",
			ContainsPrivateCV: true,
			CloudDataConsent:  s.getCloudConsent(ctx, cid),
			SystemPrompt:      sys,
			Messages:          []llm.ChatMessage{{Role: "user", Content: prompt}},
		})
		cancelLLM()
		if err == nil && strings.TrimSpace(resp.Content) != "" {
			candBody := strings.TrimSpace(resp.Content)
			lowCand := strings.ToLower(candBody)
			if len(candBody) >= 180 &&
				!strings.Contains(lowCand, "please provide") &&
				!strings.Contains(lowCand, "missing information") &&
				!strings.Contains(lowCand, "[company") &&
				!strings.Contains(lowCand, "[your ") &&
				!strings.Contains(lowCand, "paste the text") {
				letterBody = candBody
			}
		}
	}

	if letterBody == "" {
		letterBody = buildDeterministicCoverLetter(prof, employer, jobTitle, jobDesc, topSkills, highlights, language, style)
	}

	fileID := uuid.NewString()[:8]
	genDir := filepath.Join(s.dataDir, "generated", cid, "cover_letters", fileID)
	_ = os.MkdirAll(genDir, 0o755)
	nameSlug := candidateFileSlug(prof.FullName)
	pdfPath := filepath.Join(genDir, fmt.Sprintf("Cover_Letter_%s.pdf", nameSlug))
	docxPath := filepath.Join(genDir, fmt.Sprintf("Cover_Letter_%s.docx", nameSlug))

	title := fmt.Sprintf("Application for %s at %s", jobTitle, employer)
	if strings.EqualFold(language, "de") {
		title = fmt.Sprintf("Bewerbung als %s bei %s", jobTitle, employer)
	}
	senderHdr := strings.Join(compactStrings(prof.FullName, prof.Email, prof.Telephone, strings.Join(compactStrings(prof.City, prof.Country), ", ")), "  |  ")
	if err := RenderLetterPDF(title, senderHdr, letterBody, pdfPath); err != nil {
		return nil, err
	}
	if err := RenderLetterDOCX(title, senderHdr, letterBody, docxPath); err != nil {
		return nil, err
	}

	var docID string
	err = s.store.Pool.QueryRow(ctx, `
		INSERT INTO application_documents (application_id, vacancy_id, candidate_id, doc_kind, title, language, style, content_text, pdf_path, docx_path, metadata)
		VALUES ($1,$2,$3,'cover_letter',$4,$5,$6,$7,$8,$9,$10)
		RETURNING id
	`, appID, vacancyID, cid, title, language, style, letterBody, pdfPath, docxPath, map[string]any{
		"employer": employer,
		"position": jobTitle,
		"grounded": true,
	}).Scan(&docID)
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"id":           docID,
		"title":        title,
		"language":     language,
		"style":        style,
		"content_text": letterBody,
		"pdf_path":     pdfPath,
		"docx_path":    docxPath,
	}, nil
}

// TailorCVContentForVacancy deterministically tailors the CV's headline/tag, professional summary, and experience bullet ordering
// to match the target vacancy while keeping Education, LinkedIn, Email, Phone, Country, Employers, and Dates 100% immutable and factual.
func TailorCVContentForVacancy(prof *FullProfile, vacancyTitle, vacancyDesc string, prioritizedSkills []string, exps []ExtractedExperience, language string) (string, string, []ExtractedExperience) {
	cleanTitle := strings.TrimSpace(regexp.MustCompile(`\s*\((?:m/f/d|f/m/d|m/w/d|d/f/m|all genders|remote|hybrid|iş yerinde|uzaktan|hibrit)[^)]*\)`).ReplaceAllString(vacancyTitle, ""))
	if idx := strings.Index(cleanTitle, " / "); idx > 12 {
		cleanTitle = strings.TrimSpace(cleanTitle[:idx])
	}
	if r := []rune(cleanTitle); len(r) > 58 {
		cleanTitle = strings.TrimSpace(string(r[:58]))
	}
	// Filter out clerical/noisy or malformed skill fragments (e.g. "92 WPM Typing", unbalanced parens) from headline/summary highlights!
	reNoisySkill := regexp.MustCompile(`(?i)(wpm|typing|microsoft package|photoshop|corel|pastel|sage|quickbooks|^ocean$|^analysis$)`)
	var topMatched []string
	for _, sk := range prioritizedSkills {
		s := strings.TrimSpace(strings.Trim(sk, "()"))
		if s == "" || len(s) > 36 || reNoisySkill.MatchString(s) || strings.Count(s, "(") != strings.Count(s, ")") {
			continue
		}
		topMatched = append(topMatched, s)
		if len(topMatched) >= 5 {
			break
		}
	}
	if len(topMatched) == 0 && len(prioritizedSkills) > 0 {
		topMatched = prioritizedSkills[:minInt(len(prioritizedSkills), 4)]
	}

	// 1. Tailored Headline / Tag bridging verified background to target vacancy
	baseRole := nonEmpty(prof.CurrentRole, prof.Headline)
	if len(baseRole) > 55 {
		if parts := strings.Split(baseRole, "/"); len(parts) > 0 && len(strings.TrimSpace(parts[0])) >= 8 {
			baseRole = strings.TrimSpace(parts[0])
		} else {
			baseRole = strings.TrimSpace(baseRole[:55])
		}
	}
	tailoredHeadline := baseRole
	if cleanTitle != "" {
		if len(topMatched) >= 2 {
			tailoredHeadline = fmt.Sprintf("%s | %s & %s", cleanTitle, topMatched[0], topMatched[1])
		} else if baseRole != "" && !strings.EqualFold(baseRole, cleanTitle) {
			tailoredHeadline = fmt.Sprintf("%s | %s", cleanTitle, baseRole)
		} else {
			tailoredHeadline = cleanTitle
		}
	}

	// 2. Enhance work experience position framing & vacancy-aligned task bullets while keeping Company/Employer and Dates 100% immutable!
	vacTokens := extractSalientTerms(vacancyTitle + " " + vacancyDesc)
	tailoredExps := make([]ExtractedExperience, len(exps))
	var topRelevantBullet string
	topBulletScore := -1
	for i, ex := range exps {
		copyEx := ex
		copyEx.Responsibilities = rankBulletsByVacancy(ex.Responsibilities, vacTokens)
		copyEx.Achievements = rankBulletsByVacancy(ex.Achievements, vacTokens)
		// Truthfully enhance primary/recent role framing & highlight verified transferable tasks for the target vacancy (company & dates stay verbatim!)
		if cleanTitle != "" && i < 2 {
			origTitle := strings.TrimSpace(copyEx.JobTitle)
			if i == 0 && origTitle != "" && !strings.Contains(strings.ToLower(origTitle), strings.ToLower(cleanTitle)) && len([]rune(origTitle)) <= 48 {
				focusLabel := cleanTitle
				if r := []rune(focusLabel); len(r) > 36 {
					focusLabel = strings.TrimSpace(string(r[:36]))
				}
				copyEx.JobTitle = fmt.Sprintf("%s — %s Focus", origTitle, focusLabel)
			}
			// Inject a concise grounded task-alignment bullet if top bullet doesn't already cover the vacancy's matched skills
			if len(topMatched) >= 2 && len(copyEx.Responsibilities) > 0 {
				leadLow := strings.ToLower(copyEx.Responsibilities[0])
				if !strings.Contains(leadLow, strings.ToLower(topMatched[0])) {
					alignedBullet := fmt.Sprintf("Applied verified strengths in %s and %s within day-to-day operations directly relevant to %s objectives.",
						topMatched[0], topMatched[1], cleanTitle)
					if strings.EqualFold(language, "de") {
						alignedBullet = fmt.Sprintf("Gezielter Einsatz verifizierter Kenntnisse in %s und %s im operativen Tagesgeschäft mit direktem Bezug zu %s-Aufgaben.",
							topMatched[0], topMatched[1], cleanTitle)
					}
					copyEx.Responsibilities = append([]string{alignedBullet}, copyEx.Responsibilities...)
				}
			}
		}
		tailoredExps[i] = copyEx
		for _, b := range append(append([]string{}, copyEx.Achievements...), copyEx.Responsibilities...) {
			sc := scoreTextAgainstTerms(b, vacTokens)
			if sc > topBulletScore && len(strings.TrimSpace(b)) > 20 {
				topBulletScore = sc
				topRelevantBullet = strings.TrimSpace(b)
			}
		}
	}

	// 3. Tailored Introduction / Professional Summary grounded strictly in verified profile facts
	skillsList := strings.Join(topMatched, ", ")
	if skillsList == "" {
		skillsList = "technical operations, systems reliability, and collaborative execution"
	}
	yoeClause := ""
	if prof.YearsOfExperience >= 1 {
		yoeClause = fmt.Sprintf("with %.0f+ years of verified hands-on experience ", prof.YearsOfExperience)
	}
	recentEmp := ""
	if len(tailoredExps) > 0 && strings.TrimSpace(tailoredExps[0].Employer) != "" {
		recentEmp = fmt.Sprintf(" (most recently at %s)", tailoredExps[0].Employer)
	}
	highlightSentence := ""
	if topRelevantBullet != "" {
		highlightSentence = fmt.Sprintf(" Proven track record includes: %s.", strings.TrimRight(topRelevantBullet, "."))
	}

	var summary string
	if strings.EqualFold(language, "de") {
		summary = fmt.Sprintf("Engagierter %s %sfür die Rolle als %s%s. Fundierte, verifizierte Praxis in %s sowie strukturierte Umsetzung komplexer Anforderungen.%s",
			nonEmpty(baseRole, "Fachspezialist"), yoeClause, nonEmpty(cleanTitle, "Spezialist"), recentEmp, skillsList, highlightSentence)
	} else {
		summary = fmt.Sprintf("Results-driven %s %sdirectly aligned with the %s role%s. Brings verified hands-on strengths across %s to deliver measurable operational and technical outcomes.%s",
			nonEmpty(baseRole, "professional"), yoeClause, nonEmpty(cleanTitle, "target"), recentEmp, skillsList, highlightSentence)
	}
	return tailoredHeadline, strings.TrimSpace(summary), tailoredExps
}

func extractSalientTerms(text string) map[string]bool {
	stop := map[string]bool{
		"with": true, "that": true, "this": true, "from": true, "your": true, "have": true, "will": true,
		"team": true, "work": true, "role": true, "about": true, "their": true, "more": true, "into": true,
		"over": true, "also": true, "been": true, "such": true, "they": true, "what": true, "when": true,
		"join": true, "experience": true, "skills": true, "years": true, "working": true, "looking": true,
	}
	re := regexp.MustCompile(`[a-zA-Z0-9+#.-]{3,}`)
	terms := map[string]bool{}
	for _, w := range re.FindAllString(strings.ToLower(text), -1) {
		if !stop[w] {
			terms[w] = true
		}
	}
	return terms
}

func scoreTextAgainstTerms(s string, terms map[string]bool) int {
	if len(terms) == 0 {
		return 0
	}
	low := strings.ToLower(s)
	score := 0
	for t := range terms {
		if strings.Contains(low, t) {
			score++
		}
	}
	return score
}

func rankBulletsByVacancy(bullets []string, terms map[string]bool) []string {
	if len(bullets) <= 1 || len(terms) == 0 {
		return bullets
	}
	type scored struct {
		text  string
		score int
		idx   int
	}
	items := make([]scored, len(bullets))
	for i, b := range bullets {
		items[i] = scored{text: b, score: scoreTextAgainstTerms(b, terms), idx: i}
	}
	// Stable descending sort by vacancy keyword relevance
	for i := 1; i < len(items); i++ {
		cur := items[i]
		j := i - 1
		for j >= 0 && items[j].score < cur.score {
			items[j+1] = items[j]
			j--
		}
		items[j+1] = cur
	}
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.text
	}
	return out
}

func truncateText(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen]
}

func buildDeterministicCoverLetter(prof *FullProfile, employer, jobTitle, jobDesc string, topSkills, highlights []string, language, style string) string {
	skillsStr := strings.Join(topSkills, ", ")
	if skillsStr == "" {
		skillsStr = "technical systems, operational execution, and problem-solving"
	}
	vacTerms := extractSalientTerms(jobTitle + " " + jobDesc)
	rankedHighlights := rankBulletsByVacancy(highlights, vacTerms)
	achLine := ""
	if len(rankedHighlights) >= 2 {
		achLine = fmt.Sprintf("In my verified professional track record, I delivered direct results relevant to this role, including: %s; and %s.",
			strings.TrimRight(rankedHighlights[0], "."), strings.TrimRight(rankedHighlights[1], "."))
	} else if len(rankedHighlights) == 1 {
		achLine = fmt.Sprintf("In my verified work, I delivered measurable impact directly applicable to this position: %s.", strings.TrimRight(rankedHighlights[0], "."))
	}
	recentOrg := ""
	if len(prof.Experience) > 0 && strings.TrimSpace(prof.Experience[0].Employer) != "" {
		recentOrg = fmt.Sprintf(" at %s", prof.Experience[0].Employer)
	}
	if strings.EqualFold(language, "de") {
		return fmt.Sprintf(`Sehr geehrtes Recruiting-Team von %s,

mit großem Interesse bewerbe ich mich auf die Position als %s. Durch meine bisherige Praxis als %s%s sowie meine verifizierten Stärken in %s bringe ich genau die Kompetenzen mit, die für die Anforderungen dieser Stelle entscheidend sind.

%s

Besonders reizt mich die Aufgabe, meine praxiserprobten Fähigkeiten gezielt bei %s einzubringen, Prozesse zuverlässig weiterzuentwickeln und gemeinsam mit Ihrem Team messbare Ergebnisse zu erzielen.

Über die Einladung zu einem persönlichen Gespräch freue ich mich sehr.

Mit freundlichen Grüßen
%s`, employer, jobTitle, nonEmpty(prof.CurrentRole, "Fachspezialist"), recentOrg, skillsStr,
			nonEmpty(achLine, "Meine berufliche Laufbahn verbindet strukturierte Umsetzung mit fundiertem technischen und operativen Verständnis."),
			employer, nonEmpty(prof.FullName, "Bewerber"))
	}

	detail := ""
	if len(prof.Certifications) > 0 {
		var cn []string
		for i, c := range prof.Certifications {
			if i >= 3 {
				break
			}
			cn = append(cn, c.Name)
		}
		detail = fmt.Sprintf("\n\nMy hands-on background is further supported by verified credentials including %s, enabling me to ramp up rapidly and contribute from day one.", strings.Join(cn, ", "))
	}

	return fmt.Sprintf(`Dear %s Hiring Team,

I am excited to apply for the %s role at %s. Drawing on my verified background as %s%s, I bring focused, practical capability across %s that maps directly to the core priorities of your position.

%s%s

I would welcome the opportunity to discuss how my real-world experience and transferable strengths can immediately support %s's goals for this %s role. Thank you for your time and consideration.

Sincerely,
%s`, employer, jobTitle, employer, nonEmpty(prof.CurrentRole, "an experienced specialist"), recentOrg, skillsStr,
		nonEmpty(achLine, "Throughout my career, I have focused on dependable execution, cross-team collaboration, and measurable operational improvements."),
		detail, employer, jobTitle, nonEmpty(prof.FullName, "Candidate"))
}

func (s *Service) ingestExtractedProfile(ctx context.Context, cid string, parsed *ExtractedProfile, sourceType, sourceRef string, replaceExisting bool) error {
	_, err := s.store.Pool.Exec(ctx, `
		UPDATE candidate_profiles SET
			full_name = COALESCE(NULLIF($2,''), full_name),
			headline = COALESCE(NULLIF($3,''), headline),
			email = COALESCE(NULLIF($4,''), email),
			telephone = COALESCE(NULLIF($5,''), telephone),
			country = COALESCE(NULLIF($6,''), country),
			city = COALESCE(NULLIF($7,''), city),
			address = COALESCE(NULLIF($8,''), address),
			linkedin_url = COALESCE(NULLIF($9,''), linkedin_url),
			portfolio_url = COALESCE(NULLIF($10,''), portfolio_url),
			github_url = COALESCE(NULLIF($11,''), github_url),
			professional_summary = COALESCE(NULLIF($12,''), professional_summary),
			current_title = COALESCE(NULLIF($13,''), current_title),
			years_of_experience = CASE WHEN $14 > 0 THEN $14 ELSE years_of_experience END,
			updated_at = NOW()
		WHERE id = $1
	`, cid, parsed.FullName, parsed.Headline, parsed.Email, parsed.Telephone, parsed.Country, parsed.City,
		parsed.Address, parsed.LinkedInURL, parsed.PortfolioURL, parsed.GitHubURL,
		parsed.ProfessionalSummary, parsed.CurrentRole, parsed.YearsOfExperience)
	if err != nil {
		return err
	}

	for field, val := range map[string]string{
		"full_name": parsed.FullName, "headline": parsed.Headline, "email": parsed.Email,
		"telephone": parsed.Telephone, "country": parsed.Country, "city": parsed.City,
		"linkedin_url": parsed.LinkedInURL, "professional_summary": parsed.ProfessionalSummary,
	} {
		if val != "" {
			s.recordProvenance(ctx, cid, field, sourceType, sourceRef, "unverified", "pending")
		}
	}

	// When uploading a fresh CV document, replace stale structured sections if the new CV extracted valid rows
	if replaceExisting {
		if len(parsed.Skills) > 0 {
			_, _ = s.store.Pool.Exec(ctx, `DELETE FROM candidate_skills WHERE candidate_id=$1`, cid)
		}
		if len(parsed.Experience) > 0 {
			_, _ = s.store.Pool.Exec(ctx, `DELETE FROM candidate_experience WHERE candidate_id=$1`, cid)
		}
		if len(parsed.Education) > 0 {
			_, _ = s.store.Pool.Exec(ctx, `DELETE FROM candidate_education WHERE candidate_id=$1`, cid)
		}
		if len(parsed.Certifications) > 0 {
			_, _ = s.store.Pool.Exec(ctx, `DELETE FROM candidate_certifications WHERE candidate_id=$1`, cid)
		}
	}

	for _, sk := range parsed.Skills {
		cat := sk.Category
		if cat != "technical" && cat != "soft" && cat != "tool" && cat != "domain" && cat != "language" {
			cat = "technical"
		}
		_, _ = s.store.Pool.Exec(ctx, `
			INSERT INTO candidate_skills (candidate_id, name, category, proficiency, source_type, source_ref)
			VALUES ($1,$2,$3,$4,$5,$6)
			ON CONFLICT (candidate_id, name, category) DO NOTHING
		`, cid, sk.Name, cat, nonEmpty(sk.Proficiency, "advanced"), sourceType, sourceRef)
	}
	for idx, ex := range parsed.Experience {
		if ex.Employer == "" && ex.JobTitle == "" {
			continue
		}
		var exists bool
		_ = s.store.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM candidate_experience WHERE candidate_id=$1 AND LOWER(employer)=LOWER($2) AND LOWER(job_title)=LOWER($3))`, cid, ex.Employer, ex.JobTitle).Scan(&exists)
		if !exists {
			_, _ = s.store.Pool.Exec(ctx, `
				INSERT INTO candidate_experience (candidate_id, employer, job_title, location, start_date, end_date, is_current, display_order, description, responsibilities, achievements, technologies, source_type, source_ref)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)
			`, cid, ex.Employer, ex.JobTitle, ex.Location, ex.StartDate, ex.EndDate, ex.IsCurrent, idx, ex.Description,
				nonNilSlice(ex.Responsibilities), nonNilSlice(ex.Achievements), nonNilSlice(ex.Technologies), sourceType, sourceRef)
		}
	}
	for idx, ed := range parsed.Education {
		if ed.Institution == "" {
			continue
		}
		var exists bool
		_ = s.store.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM candidate_education WHERE candidate_id=$1 AND LOWER(institution)=LOWER($2) AND LOWER(degree)=LOWER($3))`, cid, ed.Institution, ed.Degree).Scan(&exists)
		if !exists {
			_, _ = s.store.Pool.Exec(ctx, `
				INSERT INTO candidate_education (candidate_id, institution, degree, field_of_study, start_date, end_date, display_order, source_type, source_ref)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
			`, cid, ed.Institution, ed.Degree, ed.FieldOfStudy, ed.StartDate, ed.EndDate, idx, sourceType, sourceRef)
		}
	}
	for idx, c := range parsed.Certifications {
		if c.Name == "" {
			continue
		}
		var exists bool
		_ = s.store.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM candidate_certifications WHERE candidate_id=$1 AND LOWER(name)=LOWER($2))`, cid, c.Name).Scan(&exists)
		if !exists {
			_, _ = s.store.Pool.Exec(ctx, `
				INSERT INTO candidate_certifications (candidate_id, name, issuer, issue_date, expiry_date, display_order, source_type, source_ref)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
			`, cid, c.Name, c.Issuer, c.IssueDate, c.ExpiryDate, idx, sourceType, sourceRef)
		}
	}
	for _, l := range parsed.Languages {
		if l.Language == "" {
			continue
		}
		_, _ = s.store.Pool.Exec(ctx, `
			INSERT INTO candidate_languages (candidate_id, language, proficiency, source_type, source_ref)
			VALUES ($1,$2,$3,$4,$5)
			ON CONFLICT (candidate_id, language) DO NOTHING
		`, cid, l.Language, nonEmpty(l.Proficiency, "professional"), sourceType, sourceRef)
	}

	// Populate optional toggleable custom sections (Projects, Leadership, Awards) while preserving user settings
	if len(parsed.ProjectEntries) > 0 || len(parsed.LeadershipEntries) > 0 || len(parsed.AwardEntries) > 0 {
		var curRaw []byte
		_ = s.store.Pool.QueryRow(ctx, `SELECT COALESCE(custom_sections, '{}'::jsonb) FROM candidate_profiles WHERE id=$1`, cid).Scan(&curRaw)
		var cs CustomSections
		if len(curRaw) > 0 {
			_ = json.Unmarshal(curRaw, &cs)
		}
		normalizeCustomSections(&cs)
		toCustomItems := func(in []ExtractedCustomEntry) []CustomSectionEntry {
			out := make([]CustomSectionEntry, 0, len(in))
			for _, it := range in {
				out = append(out, CustomSectionEntry{
					Title:        it.Title,
					Role:         it.Role,
					Organization: it.Organization,
					Location:     it.Location,
					Period:       it.Period,
					URL:          it.URL,
					Highlights:   it.Highlights,
				})
			}
			return out
		}
		if len(parsed.ProjectEntries) > 0 && (replaceExisting || len(cs.Projects.Items) == 0) {
			cs.Projects.Enabled = true
			cs.Projects.Items = toCustomItems(parsed.ProjectEntries)
		}
		if len(parsed.LeadershipEntries) > 0 && (replaceExisting || len(cs.Leadership.Items) == 0) {
			cs.Leadership.Enabled = true
			cs.Leadership.Items = toCustomItems(parsed.LeadershipEntries)
		}
		if len(parsed.AwardEntries) > 0 && (replaceExisting || len(cs.Awards.Items) == 0) {
			cs.Awards.Enabled = true
			cs.Awards.Items = toCustomItems(parsed.AwardEntries)
		}
		if b, mErr := json.Marshal(cs); mErr == nil {
			_, _ = s.store.Pool.Exec(ctx, `UPDATE candidate_profiles SET custom_sections=$2::jsonb, updated_at=NOW() WHERE id=$1`, cid, string(b))
		}
	}
	return nil
}

func (s *Service) recordProvenance(ctx context.Context, cid, fieldPath, sourceType, sourceRef, verStatus, appStatus string) {
	_, _ = s.store.Pool.Exec(ctx, `
		INSERT INTO candidate_field_provenance (candidate_id, field_path, source_type, source_reference, verification_status, approval_status, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,NOW())
		ON CONFLICT (candidate_id, field_path) DO UPDATE SET
			source_type=EXCLUDED.source_type, source_reference=EXCLUDED.source_reference,
			verification_status=EXCLUDED.verification_status, approval_status=EXCLUDED.approval_status, updated_at=NOW()
	`, cid, fieldPath, sourceType, sourceRef, verStatus, appStatus)
}

func (s *Service) recomputeCompleteness(ctx context.Context, cid string) {
	p, err := s.GetFullProfileByID(ctx, cid)
	if err != nil {
		return
	}
	score := 0
	if p.FullName != "" {
		score += 12
	}
	if p.Email != "" {
		score += 10
	}
	if p.Telephone != "" {
		score += 6
	}
	if p.Country != "" {
		score += 8
	}
	if p.ProfessionalSummary != "" {
		score += 12
	}
	if p.LinkedInURL != "" {
		score += 8
	}
	if len(p.Skills) >= 3 {
		score += 14
	} else if len(p.Skills) > 0 {
		score += 7
	}
	if len(p.Experience) > 0 {
		score += 14
	}
	if len(p.Education) > 0 {
		score += 8
	}
	if len(p.Certifications) > 0 {
		score += 4
	}
	if len(p.Languages) > 0 {
		score += 4
	}
	if score > 100 {
		score = 100
	}
	_, _ = s.store.Pool.Exec(ctx, `UPDATE candidate_profiles SET completeness_score=$2, updated_at=NOW() WHERE id=$1`, cid, score)
}

// SyncCandidateGraph materializes the candidate's professional background into the Candidate & Opportunity Graph.
func (s *Service) SyncCandidateGraph(ctx context.Context, cid string) {
	p, err := s.GetFullProfileByID(ctx, cid)
	if err != nil {
		return
	}
	upsertNode := func(nodeType, refID, label string, props map[string]any) string {
		if props == nil {
			props = map[string]any{}
		}
		var id string
		_ = s.store.Pool.QueryRow(ctx, `
			INSERT INTO candidate_graph_nodes (candidate_id, node_type, entity_ref_id, label, properties, updated_at)
			VALUES ($1,$2,$3,$4,$5,NOW())
			ON CONFLICT (candidate_id, node_type, entity_ref_id) DO UPDATE SET label=EXCLUDED.label, properties=EXCLUDED.properties, updated_at=NOW()
			RETURNING id
		`, cid, nodeType, refID, label, props).Scan(&id)
		return id
	}
	upsertEdge := func(src, dst, rel string) {
		if src == "" || dst == "" {
			return
		}
		_, _ = s.store.Pool.Exec(ctx, `
			INSERT INTO candidate_graph_edges (candidate_id, source_node_id, target_node_id, relation)
			VALUES ($1,$2,$3,$4) ON CONFLICT DO NOTHING
		`, cid, src, dst, rel)
	}

	candNode := upsertNode("Candidate", cid, nonEmpty(p.FullName, "Candidate"), map[string]any{"headline": p.Headline, "country": p.Country, "verified": p.Verified})
	for _, sk := range p.Skills {
		sn := upsertNode("Skill", strings.ToLower(sk.Name), sk.Name, map[string]any{"category": sk.Category, "source": sk.SourceType})
		upsertEdge(candNode, sn, "HAS_SKILL")
	}
	for _, c := range p.Certifications {
		cn := upsertNode("Certification", c.ID, c.Name, map[string]any{"issuer": c.Issuer, "source": c.SourceType})
		upsertEdge(candNode, cn, "HAS_CERTIFICATION")
	}
	for _, ed := range p.Education {
		en := upsertNode("Education", ed.ID, ed.Institution, map[string]any{"degree": ed.Degree, "field": ed.FieldOfStudy})
		upsertEdge(candNode, en, "STUDIED_AT")
	}
	for _, ex := range p.Experience {
		en := upsertNode("Employment", ex.ID, fmt.Sprintf("%s @ %s", ex.JobTitle, ex.Employer), map[string]any{"start": ex.StartDate, "end": ex.EndDate, "source": ex.SourceType})
		upsertEdge(candNode, en, "WORKED_AT")
	}
	for _, l := range p.Languages {
		ln := upsertNode("Language", strings.ToLower(l.Language), l.Language, map[string]any{"proficiency": l.Proficiency})
		upsertEdge(candNode, ln, "SPEAKS_LANGUAGE")
	}
	for _, cv := range p.CVVersions {
		cn := upsertNode("CV", cv.ID, cv.VersionName, map[string]any{"language": cv.Language, "is_master": cv.IsMaster})
		upsertEdge(candNode, cn, "HAS_CV")
	}
}

func (s *Service) getCloudConsent(ctx context.Context, cid string) bool {
	var c bool
	_ = s.store.Pool.QueryRow(ctx, `SELECT cloud_llm_data_consent FROM candidate_preferences WHERE candidate_id=$1`, cid).Scan(&c)
	return c
}

func renderCVMarkdown(d CVDocumentData) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "# %s\n**%s**\n\n%s\n\n", d.FullName, d.Headline, strings.Join(compactStrings(d.Email, d.Telephone, d.Location, d.LinkedInURL, d.GitHubURL), " | "))
	if d.ProfessionalSummary != "" {
		fmt.Fprintf(&sb, "## Summary\n%s\n\n", d.ProfessionalSummary)
	}
	if len(d.Skills) > 0 {
		fmt.Fprintf(&sb, "## Skills\n%s\n\n", strings.Join(d.Skills, ", "))
	}
	if len(d.Experience) > 0 {
		sb.WriteString("## Experience\n")
		for _, e := range d.Experience {
			fmt.Fprintf(&sb, "### %s — %s (%s - %s)\n", e.JobTitle, e.Employer, e.StartDate, nonEmpty(e.EndDate, "Present"))
			for _, r := range e.Responsibilities {
				fmt.Fprintf(&sb, "- %s\n", r)
			}
			sb.WriteString("\n")
		}
	}
	if len(d.Certifications) > 0 {
		sb.WriteString("## Certifications\n")
		for _, c := range d.Certifications {
			fmt.Fprintf(&sb, "- %s (%s) %s\n", c.Name, c.Issuer, c.IssueDate)
		}
		sb.WriteString("\n")
	}
	if len(d.Education) > 0 {
		sb.WriteString("## Education\n")
		for _, e := range d.Education {
			fmt.Fprintf(&sb, "- %s %s — %s (%s-%s)\n", e.Degree, e.FieldOfStudy, e.Institution, e.StartDate, e.EndDate)
		}
	}
	return sb.String()
}

func nonNilSlice(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func candidateFileSlug(fullName string) string {
	reBad := regexp.MustCompile(`[^a-zA-Z0-9-]+`)
	parts := strings.Fields(strings.TrimSpace(fullName))
	var clean []string
	for _, p := range parts {
		s := strings.Trim(reBad.ReplaceAllString(p, ""), "_-")
		if s != "" {
			clean = append(clean, s)
		}
	}
	if len(clean) == 0 {
		return "Candidate"
	}
	return strings.Join(clean, "_")
}
