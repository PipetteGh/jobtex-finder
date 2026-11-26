package candidate

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// DeduplicateReport summarizes duplicates detected and removed across CV & LinkedIn reconciliation records.
type DeduplicateReport struct {
	SkillsRemoved         int    `json:"skills_removed"`
	EducationRemoved      int    `json:"education_removed"`
	ExperienceRemoved     int    `json:"experience_removed"`
	CertificationsRemoved int    `json:"certifications_removed"`
	ReconciliationCleaned int    `json:"reconciliation_cleaned"`
	CustomItemsRemoved    int    `json:"custom_items_removed"`
	TotalRemoved          int    `json:"total_removed"`
	Summary               string `json:"summary"`
}

var nonAlphaNumRe = regexp.MustCompile(`[^a-z0-9]+`)

func normDedupKey(parts ...string) string {
	var cleaned []string
	for _, p := range parts {
		s := strings.ToLower(strings.TrimSpace(p))
		s = nonAlphaNumRe.ReplaceAllString(s, " ")
		s = strings.TrimSpace(s)
		if s != "" {
			cleaned = append(cleaned, s)
		}
	}
	return strings.Join(cleaned, "|")
}

func normalizeCustomSections(cs *CustomSections) {
	if cs == nil {
		return
	}
	if cs.Projects.Items == nil {
		cs.Projects.Items = []CustomSectionEntry{}
	}
	if cs.Leadership.Items == nil {
		cs.Leadership.Items = []CustomSectionEntry{}
	}
	if cs.Volunteering.Items == nil {
		cs.Volunteering.Items = []CustomSectionEntry{}
	}
	if cs.Publications.Items == nil {
		cs.Publications.Items = []CustomSectionEntry{}
	}
	if cs.Awards.Items == nil {
		cs.Awards.Items = []CustomSectionEntry{}
	}
}

// DeduplicateProfile detects and removes duplicate skills, education, work experience, certifications,
// custom section entries, and redundant LinkedIn-vs-CV reconciliation items for userID.
func (s *Service) DeduplicateProfile(ctx context.Context, userID string) (*DeduplicateReport, error) {
	cid, err := s.EnsureProfileForUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.deduplicateCandidateByID(ctx, cid)
}

func (s *Service) deduplicateCandidateByID(ctx context.Context, cid string) (*DeduplicateReport, error) {
	rep := &DeduplicateReport{}

	// 1. Deduplicate Skills (case/punctuation-insensitive)
	if rows, err := s.store.Pool.Query(ctx, `
		SELECT id, name, verified FROM candidate_skills WHERE candidate_id=$1
		ORDER BY verified DESC, approved DESC, id ASC
	`, cid); err == nil {
		type skRow struct {
			id, name string
			verified bool
		}
		var list []skRow
		for rows.Next() {
			var r skRow
			if rows.Scan(&r.id, &r.name, &r.verified) == nil {
				list = append(list, r)
			}
		}
		rows.Close()
		seen := map[string]bool{}
		for _, r := range list {
			k := normDedupKey(r.name)
			if k == "" || seen[k] {
				if _, delErr := s.store.Pool.Exec(ctx, `DELETE FROM candidate_skills WHERE id=$1`, r.id); delErr == nil {
					rep.SkillsRemoved++
				}
				continue
			}
			seen[k] = true
		}
	}

	// 2. Deduplicate Education (merge richer degree/field/dates into kept record, preserve display_order)
	if rows, err := s.store.Pool.Query(ctx, `
		SELECT id, institution, degree, field_of_study, start_date, end_date, display_order
		FROM candidate_education WHERE candidate_id=$1
		ORDER BY display_order ASC, verified DESC, end_date DESC, id ASC
	`, cid); err == nil {
		type edRow struct {
			id, inst, deg, fos, sd, ed string
			order                      int
		}
		var list []edRow
		for rows.Next() {
			var r edRow
			if rows.Scan(&r.id, &r.inst, &r.deg, &r.fos, &r.sd, &r.ed, &r.order) == nil {
				list = append(list, r)
			}
		}
		rows.Close()

		seenFull := map[string]edRow{}
		seenInst := map[string]edRow{}
		var keptIDs []string
		for _, r := range list {
			kInst := normDedupKey(r.inst)
			kFull := normDedupKey(r.inst, r.deg, r.fos)
			if kInst == "" {
				_, _ = s.store.Pool.Exec(ctx, `DELETE FROM candidate_education WHERE id=$1`, r.id)
				rep.EducationRemoved++
				continue
			}
			// Exact duplicate on institution + degree + field OR same institution when one lacks degree/field
			var dupOf *edRow
			if prev, ok := seenFull[kFull]; ok {
				dupOf = &prev
			} else if prev, ok := seenInst[kInst]; ok && (normDedupKey(r.deg, r.fos) == "" || normDedupKey(prev.deg, prev.fos) == "") {
				dupOf = &prev
			}
			if dupOf != nil {
				// Merge any richer metadata into the kept row before removing duplicate
				newDeg := nonEmpty(dupOf.deg, r.deg)
				newFos := nonEmpty(dupOf.fos, r.fos)
				newSD := nonEmpty(dupOf.sd, r.sd)
				newED := nonEmpty(dupOf.ed, r.ed)
				_, _ = s.store.Pool.Exec(ctx, `
					UPDATE candidate_education SET degree=$2, field_of_study=$3, start_date=$4, end_date=$5 WHERE id=$1
				`, dupOf.id, newDeg, newFos, newSD, newED)
				if _, delErr := s.store.Pool.Exec(ctx, `DELETE FROM candidate_education WHERE id=$1`, r.id); delErr == nil {
					rep.EducationRemoved++
				}
				continue
			}
			seenFull[kFull] = r
			seenInst[kInst] = r
			keptIDs = append(keptIDs, r.id)
		}
		// Normalize contiguous display_order
		for idx, id := range keptIDs {
			_, _ = s.store.Pool.Exec(ctx, `UPDATE candidate_education SET display_order=$2 WHERE id=$1`, id, idx)
		}
	}

	// 3. Deduplicate Work Experience (same normalized employer + job_title, merging bullets)
	if rows, err := s.store.Pool.Query(ctx, `
		SELECT id, employer, job_title, location, start_date, end_date, responsibilities, achievements
		FROM candidate_experience WHERE candidate_id=$1
		ORDER BY verified DESC, is_current DESC, start_date DESC, id ASC
	`, cid); err == nil {
		type expRow struct {
			id, emp, title, loc, sd, ed string
			resps, achs                 []string
		}
		var list []expRow
		for rows.Next() {
			var r expRow
			if rows.Scan(&r.id, &r.emp, &r.title, &r.loc, &r.sd, &r.ed, &r.resps, &r.achs) == nil {
				list = append(list, r)
			}
		}
		rows.Close()
		seen := map[string]*expRow{}
		for i := range list {
			r := list[i]
			k := normDedupKey(r.emp, r.title)
			if k == "" {
				_, _ = s.store.Pool.Exec(ctx, `DELETE FROM candidate_experience WHERE id=$1`, r.id)
				rep.ExperienceRemoved++
				continue
			}
			if prev, ok := seen[k]; ok {
				mergedResp := mergeUniqueStrings(prev.resps, r.resps)
				mergedAch := mergeUniqueStrings(prev.achs, r.achs)
				prev.resps, prev.achs = mergedResp, mergedAch
				_, _ = s.store.Pool.Exec(ctx, `
					UPDATE candidate_experience
					SET location=$2, start_date=$3, end_date=$4, responsibilities=$5, achievements=$6
					WHERE id=$1
				`, prev.id, nonEmpty(prev.loc, r.loc), nonEmpty(prev.sd, r.sd), nonEmpty(prev.ed, r.ed), nonNilSlice(mergedResp), nonNilSlice(mergedAch))
				if _, delErr := s.store.Pool.Exec(ctx, `DELETE FROM candidate_experience WHERE id=$1`, r.id); delErr == nil {
					rep.ExperienceRemoved++
				}
				continue
			}
			cp := r
			seen[k] = &cp
		}
	}

	// 4. Deduplicate Certifications (same normalized certificate name)
	if rows, err := s.store.Pool.Query(ctx, `
		SELECT id, name, issuer, issue_date FROM candidate_certifications WHERE candidate_id=$1
		ORDER BY verified DESC, CASE WHEN issuer <> '' THEN 0 ELSE 1 END, id ASC
	`, cid); err == nil {
		type certRow struct{ id, name, issuer, date string }
		var list []certRow
		for rows.Next() {
			var r certRow
			if rows.Scan(&r.id, &r.name, &r.issuer, &r.date) == nil {
				list = append(list, r)
			}
		}
		rows.Close()
		seen := map[string]certRow{}
		for _, r := range list {
			k := normDedupKey(r.name)
			if k == "" {
				_, _ = s.store.Pool.Exec(ctx, `DELETE FROM candidate_certifications WHERE id=$1`, r.id)
				rep.CertificationsRemoved++
				continue
			}
			if prev, ok := seen[k]; ok {
				_, _ = s.store.Pool.Exec(ctx, `UPDATE candidate_certifications SET issuer=$2, issue_date=$3 WHERE id=$1`,
					prev.id, nonEmpty(prev.issuer, r.issuer), nonEmpty(prev.date, r.date))
				if _, delErr := s.store.Pool.Exec(ctx, `DELETE FROM candidate_certifications WHERE id=$1`, r.id); delErr == nil {
					rep.CertificationsRemoved++
				}
				continue
			}
			seen[k] = r
		}
	}

	// 5. Deduplicate & auto-clean redundant LinkedIn vs CV reconciliation items
	if rows, err := s.store.Pool.Query(ctx, `
		SELECT id, field_category, field_name, existing_cv_value, linkedin_value
		FROM profile_reconciliation_items
		WHERE candidate_id=$1 AND approval_status='pending'
		ORDER BY created_at DESC
	`, cid); err == nil {
		type recRow struct {
			id, cat, name string
			cvVal, liVal  any
		}
		var list []recRow
		for rows.Next() {
			var r recRow
			if rows.Scan(&r.id, &r.cat, &r.name, &r.cvVal, &r.liVal) == nil {
				list = append(list, r)
			}
		}
		rows.Close()
		seen := map[string]bool{}
		for _, r := range list {
			cvStr := normDedupKey(fmt.Sprint(r.cvVal))
			liStr := normDedupKey(fmt.Sprint(r.liVal))
			itemKey := normDedupKey(r.cat, r.name, liStr)
			// Remove if identical to CV or duplicate pending reconciliation item
			if (cvStr != "" && cvStr == liStr) || seen[itemKey] {
				if _, delErr := s.store.Pool.Exec(ctx, `DELETE FROM profile_reconciliation_items WHERE id=$1`, r.id); delErr == nil {
					rep.ReconciliationCleaned++
				}
				continue
			}
			seen[itemKey] = true
		}
	}

	// 6. Deduplicate Custom Sections (Projects, Leadership, Volunteering, Publications, Awards)
	var customRaw []byte
	if err := s.store.Pool.QueryRow(ctx, `SELECT COALESCE(custom_sections, '{}'::jsonb) FROM candidate_profiles WHERE id=$1`, cid).Scan(&customRaw); err == nil && len(customRaw) > 0 {
		var cs CustomSections
		if json.Unmarshal(customRaw, &cs) == nil {
			dedupGroup := func(g *CustomSectionGroup) int {
				seen := map[string]bool{}
				var out []CustomSectionEntry
				removed := 0
				for _, it := range g.Items {
					k := normDedupKey(it.Title, it.Organization)
					if k == "" || seen[k] {
						removed++
						continue
					}
					seen[k] = true
					out = append(out, it)
				}
				g.Items = out
				return removed
			}
			removed := dedupGroup(&cs.Projects) + dedupGroup(&cs.Leadership) + dedupGroup(&cs.Volunteering) + dedupGroup(&cs.Publications) + dedupGroup(&cs.Awards)
			if removed > 0 {
				rep.CustomItemsRemoved = removed
				if cleanB, err := json.Marshal(cs); err == nil {
					_, _ = s.store.Pool.Exec(ctx, `UPDATE candidate_profiles SET custom_sections=$2::jsonb, updated_at=NOW() WHERE id=$1`, cid, string(cleanB))
				}
			}
		}
	}

	rep.TotalRemoved = rep.SkillsRemoved + rep.EducationRemoved + rep.ExperienceRemoved + rep.CertificationsRemoved + rep.ReconciliationCleaned + rep.CustomItemsRemoved
	if rep.TotalRemoved == 0 {
		rep.Summary = "No duplicate entries detected — your CV & LinkedIn profile is already clean."
	} else {
		rep.Summary = fmt.Sprintf("Removed %d duplicate(s): %d education, %d experience, %d certifications, %d skills, %d custom items, %d redundant reconciliation items.",
			rep.TotalRemoved, rep.EducationRemoved, rep.ExperienceRemoved, rep.CertificationsRemoved, rep.SkillsRemoved, rep.CustomItemsRemoved, rep.ReconciliationCleaned)
	}
	s.recomputeCompleteness(ctx, cid)
	s.SyncCandidateGraph(ctx, cid)
	return rep, nil
}

func mergeUniqueStrings(a, b []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, list := range [][]string{a, b} {
		for _, item := range list {
			k := normDedupKey(item)
			if k == "" || seen[k] {
				continue
			}
			seen[k] = true
			out = append(out, strings.TrimSpace(item))
		}
	}
	return out
}
