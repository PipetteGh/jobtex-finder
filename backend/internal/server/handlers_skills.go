package server

import (
	"io"
	"net/http"
	"strings"

	"github.com/jobtex-finder/backend/internal/skills"
)

func (s *Server) handleSkillStats(w http.ResponseWriter, r *http.Request) {
	stats, recent, err := s.Skills.GetUsageStats(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"stats":       stats,
		"recent":      recent,
		"agent_roles": skills.AllAgentRoles,
	})
}

func (s *Server) handleSkillGaps(w http.ResponseWriter, r *http.Request) {
	gaps, err := s.Skills.GetSkillGaps(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"gaps": gaps})
}

func (s *Server) handleCreateSkill(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Slug        string `json:"slug"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Content     string `json:"content"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}
	rec, err := s.Skills.CreateCustomSkill(r.Context(), body.Slug, body.Name, body.Description, body.Content)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	u := currentUser(r)
	s.Store.RecordAudit(r.Context(), &u.ID, u.Email, "skill.create", "skill", rec.ID, clientIP(r), "success", map[string]any{"slug": rec.Slug})
	writeJSON(w, http.StatusCreated, map[string]any{"skill": rec})
}

func (s *Server) handleUploadSkill(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(12 << 20); err != nil {
		writeErr(w, http.StatusBadRequest, "multipart upload required")
		return
	}
	file, hdr, err := r.FormFile("file")
	if err != nil {
		writeErr(w, http.StatusBadRequest, "file field is required (.md or .zip)")
		return
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, 11*1024*1024))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "failed reading uploaded file")
		return
	}
	rec, err := s.Skills.UploadSkillArchive(r.Context(), hdr.Filename, raw)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	u := currentUser(r)
	s.Store.RecordAudit(r.Context(), &u.ID, u.Email, "skill.upload", "skill", rec.ID, clientIP(r), "success", map[string]any{"filename": hdr.Filename, "slug": rec.Slug})
	writeJSON(w, http.StatusCreated, map[string]any{"skill": rec})
}

func (s *Server) handleListSkillFiles(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	files, err := s.Skills.ListFiles(slug)
	if err != nil {
		writeErr(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"slug": slug, "files": files})
}

func (s *Server) handleGetSkillFile(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	rel := r.URL.Query().Get("path")
	if strings.TrimSpace(rel) == "" {
		rel = "SKILL.md"
	}
	content, err := s.Skills.ReadFile(slug, rel)
	if err != nil {
		writeErr(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"slug": slug, "path": rel, "content": content})
}

func (s *Server) handlePutSkillFile(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	var body struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if strings.TrimSpace(body.Path) == "" {
		body.Path = "SKILL.md"
	}
	rec, err := s.Skills.WriteFile(r.Context(), slug, body.Path, body.Content)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"skill": rec, "saved": true})
}

func (s *Server) handleGetSkillVisibility(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	vis, err := s.Skills.GetVisibility(r.Context(), slug)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"slug": slug, "visibility": vis})
}

func (s *Server) handleSetSkillVisibility(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	var body struct {
		Visibility map[string]bool `json:"visibility"`
	}
	if err := decodeJSON(r, &body); err != nil || body.Visibility == nil {
		writeErr(w, http.StatusBadRequest, "visibility map is required")
		return
	}
	if err := s.Skills.SetVisibility(r.Context(), slug, body.Visibility); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	vis, _ := s.Skills.GetVisibility(r.Context(), slug)
	writeJSON(w, http.StatusOK, map[string]any{"slug": slug, "visibility": vis})
}

func (s *Server) handleInvokeSkill(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	var body struct {
		AgentRole string `json:"agent_role"`
		Args      string `json:"args"`
	}
	_ = decodeJSON(r, &body)
	if strings.TrimSpace(body.AgentRole) == "" {
		body.AgentRole = "main_brain"
	}
	res, err := s.Skills.InvokeSkill(r.Context(), slug, body.AgentRole, nil, nil, body.Args)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error(), "result": res})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": res})
}

func (s *Server) handleDeleteSkill(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if err := s.Skills.DeleteSkill(r.Context(), slug); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true, "slug": slug})
}
