package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jobtex-finder/backend/internal/agents"
	"github.com/jobtex-finder/backend/internal/auth"
	"github.com/jobtex-finder/backend/internal/browserclient"
	"github.com/jobtex-finder/backend/internal/candidate"
	"github.com/jobtex-finder/backend/internal/config"
	"github.com/jobtex-finder/backend/internal/db"
	"github.com/jobtex-finder/backend/internal/egress"
	"github.com/jobtex-finder/backend/internal/llm"
	"github.com/jobtex-finder/backend/internal/logsink"
	"github.com/jobtex-finder/backend/internal/mcp"
	"github.com/jobtex-finder/backend/internal/notify"
	"github.com/jobtex-finder/backend/internal/portals"
	"github.com/jobtex-finder/backend/internal/security"
	"github.com/jobtex-finder/backend/internal/skills"
)

type ctxKey string

const (
	ctxUser   ctxKey = "jobtex_user"
	ctxClaims ctxKey = "jobtex_claims"
)

// Server wires all Jobtex-Finder subsystems into a documented REST + SSE HTTP server.
type Server struct {
	Cfg       *config.Config
	Store     *db.Store
	Vault     *security.Vault
	Egress    *security.EgressGuard
	Governor  *egress.Governor
	LogSink   *logsink.Sink
	Auth      *auth.Service
	LLM       *llm.Router
	Candidate *candidate.Service
	Portals   *portals.Service
	Browser   *browserclient.Client
	Graphs    *agents.GraphService
	Hub       *agents.EventHub
	Notify    *notify.Service
	Engine    *agents.Engine
	Skills    *skills.Service
	MCP       *mcp.Service

	loginLimiter *security.RateLimiter
	apiLimiter   *security.RateLimiter
	mux          *http.ServeMux
}

func New(cfg *config.Config, store *db.Store, vault *security.Vault, egressGuard *security.EgressGuard) (*Server, error) {
	ctx := context.Background()
	authSvc, err := auth.NewService(ctx, store, vault, cfg.InitialAdminEmail, cfg.InitialAdminPassword)
	if err != nil {
		return nil, err
	}
	if err := authSvc.EnsureSuperAdmin(ctx); err != nil {
		fmt.Printf("[auth] Warning: EnsureSuperAdmin failed: %v\n", err)
	}
	llmRouter := llm.NewRouter(store, vault, egressGuard)
	llmRouter.SeedDefaultOllama(ctx, cfg.OllamaDefaultURL)

	gov := egress.NewGovernor(cfg.EgressProfile)
	var savedProfile string
	if err := store.Pool.QueryRow(ctx, `SELECT value_json #>> '{}' FROM system_settings WHERE setting_key='egress_profile'`).Scan(&savedProfile); err == nil && savedProfile != "" {
		_, _ = gov.SetProfile(savedProfile)
	}

	candSvc := candidate.NewService(store, llmRouter, egressGuard, cfg.DataDir, cfg.MaxUploadBytes, cfg.ClamAVAddr)
	browserCl := browserclient.NewClient(cfg.BrowserServiceURL, cfg.BrowserServiceToken, store)
	portalSvc := portals.NewService(store, egressGuard, browserCl)
	portalSvc.WrapTransport(gov.WrapTransport)
	_, _ = portals.SeedRegistry(ctx, store)

	graphs := agents.NewGraphService(store)
	hub := agents.NewEventHub(store)
	notifySvc := notify.NewService(store, vault, egressGuard, hub)
	engine := agents.NewEngine(store, llmRouter, candSvc, portalSvc, browserCl, graphs, hub, notifySvc)
	engine.SetVault(vault)
	agents.SeedBuiltinAgentsAndTools(ctx, store)
	skillSvc := skills.NewService(store, egressGuard, cfg.DataDir, cfg.SkillDir)
	skillSvc.SeedCoreSkills(ctx)
	engine.SetSkills(skillSvc)
	mcpSvc := mcp.NewService(store, vault, egressGuard)

	s := &Server{
		Cfg:          cfg,
		Store:        store,
		Vault:        vault,
		Egress:       egressGuard,
		Governor:     gov,
		LogSink:      logsink.New(nil, 400),
		Auth:         authSvc,
		LLM:          llmRouter,
		Candidate:    candSvc,
		Portals:      portalSvc,
		Browser:      browserCl,
		Graphs:       graphs,
		Hub:          hub,
		Notify:       notifySvc,
		Engine:       engine,
		Skills:       skillSvc,
		MCP:          mcpSvc,
		loginLimiter: security.NewRateLimiter(60, time.Minute),
		apiLimiter:   security.NewRateLimiter(3000, time.Minute),
		mux:          http.NewServeMux(),
	}
	s.seedDefaultTaskTemplates(ctx)
	s.registerRoutes()
	return s, nil
}

func (s *Server) Handler() http.Handler {
	return s.corsMiddleware(s.securityHeaders(s.mux))
}

func (s *Server) registerRoutes() {
	// Public health, setup & auth
	s.mux.HandleFunc("GET /api/health", s.handleHealth)
	s.mux.HandleFunc("GET /api/setup/status", s.handleSetupStatus)
	s.mux.HandleFunc("POST /api/setup/complete", s.handleSetupComplete)
	s.mux.HandleFunc("GET /api/auth/registration-status", s.handleRegistrationStatus)
	s.mux.HandleFunc("POST /api/auth/register/send-otp", s.handleSendRegistrationOTP)
	s.mux.HandleFunc("POST /api/auth/register/verify-otp", s.handleRegister)
	s.mux.HandleFunc("POST /api/auth/register", s.handleRegister)
	s.mux.HandleFunc("POST /api/auth/login", s.handleLogin)
	s.mux.HandleFunc("POST /api/auth/logout", s.requireAuth(s.handleLogout))
	s.mux.HandleFunc("GET /api/auth/me", s.requireAuth(s.handleMe))
	s.mux.HandleFunc("POST /api/auth/change-password", s.requireAuth(s.handleChangePassword))
	s.mux.HandleFunc("POST /api/visitors/track", s.handleTrackVisitor)
	s.mux.HandleFunc("GET /api/superadmin/overview", s.requireSuperAdmin(s.handleSuperAdminOverview))
	s.mux.HandleFunc("GET /api/superadmin/users/{id}/stats", s.requireSuperAdmin(s.handleSuperAdminUserStats))
	s.mux.HandleFunc("GET /api/superadmin/users/{id}/password", s.requireSuperAdmin(s.handleSuperAdminGetUserPassword))
	s.mux.HandleFunc("POST /api/superadmin/users/{id}/reset-password", s.requireSuperAdmin(s.handleSuperAdminResetUserPassword))
	s.mux.HandleFunc("POST /api/superadmin/users/{id}/token-quota", s.requireSuperAdmin(s.handleSuperAdminUpdateTokenQuota))
	s.mux.HandleFunc("GET /api/superadmin/llm-providers/{id}/key", s.requireSuperAdmin(s.handleSuperAdminGetLLMAPIKey))
	s.mux.HandleFunc("GET /api/superadmin/documents/view", s.requireSuperAdmin(s.handleSuperAdminViewDocument))
	s.mux.HandleFunc("GET /api/superadmin/visitors", s.requireSuperAdmin(s.handleSuperAdminVisitors))
	s.mux.HandleFunc("GET /api/superadmin/visitors/activity", s.requireSuperAdmin(s.handleSuperAdminVisitorActivity))
	s.mux.HandleFunc("GET /api/superadmin/smtp", s.requireSuperAdmin(s.handleSuperAdminGetSMTP))
	s.mux.HandleFunc("PUT /api/superadmin/smtp", s.requireSuperAdmin(s.handleSuperAdminUpdateSMTP))
	s.mux.HandleFunc("POST /api/superadmin/smtp/test", s.requireSuperAdmin(s.handleSuperAdminTestSMTP))
	s.mux.HandleFunc("GET /api/users", s.requireRole("admin", s.handleListUsers))
	s.mux.HandleFunc("POST /api/users", s.requireRole("admin", s.handleCreateUser))

	// Overview & Performance Analytics
	s.mux.HandleFunc("GET /api/overview", s.requireAuth(s.handleOverview))

	// Autonomous Tasks
	s.mux.HandleFunc("POST /api/tasks", s.requireAuth(s.handleCreateTask))
	s.mux.HandleFunc("GET /api/tasks", s.requireAuth(s.handleListTasks))
	s.mux.HandleFunc("GET /api/tasks/{id}", s.requireAuth(s.handleGetTask))
	s.mux.HandleFunc("PUT /api/tasks/{id}", s.requireAuth(s.handleUpdateTask))
	s.mux.HandleFunc("DELETE /api/tasks/{id}", s.requireAuth(s.handleDeleteTask))
	s.mux.HandleFunc("POST /api/tasks/{id}/start", s.requireAuth(s.handleStartTask))
	s.mux.HandleFunc("POST /api/tasks/{id}/pause", s.requireAuth(s.handlePauseTask))
	s.mux.HandleFunc("POST /api/tasks/{id}/resume", s.requireAuth(s.handleStartTask))
	s.mux.HandleFunc("POST /api/tasks/{id}/cancel", s.requireAuth(s.handleCancelTask))
	s.mux.HandleFunc("POST /api/tasks/{id}/archive", s.requireAuth(s.handleArchiveTask))
	s.mux.HandleFunc("GET /api/tasks/{id}/approaches", s.requireAuth(s.handleListTaskApproaches))
	s.mux.HandleFunc("POST /api/tasks/{id}/spawn-worker", s.requireAuth(s.handleSpawnTaskWorker))
	s.mux.HandleFunc("POST /api/tasks/{id}/intents/{iid}/{action}", s.requireAuth(s.handleIntentAction))
	s.mux.HandleFunc("GET /api/tasks/{id}/side-questions", s.requireAuth(s.handleListSideQuestions))
	s.mux.HandleFunc("POST /api/tasks/{id}/side-questions", s.requireAuth(s.handleAskSideQuestion))
	s.mux.HandleFunc("DELETE /api/tasks/{id}/side-questions", s.requireAuth(s.handleClearSideQuestions))

	// Agent Definitions (Built-in, Custom & Auto-Spawned Workers) & Multi-Conversation Chat
	s.mux.HandleFunc("GET /api/agent-definitions", s.requireAuth(s.handleListAgentDefinitions))
	s.mux.HandleFunc("POST /api/agent-definitions", s.requireRole("admin", s.handleCreateAgentDefinition))
	s.mux.HandleFunc("PUT /api/agent-definitions/{key}", s.requireRole("admin", s.handleUpdateAgentDefinition))
	s.mux.HandleFunc("DELETE /api/agent-definitions/{key}", s.requireRole("admin", s.handleDeleteAgentDefinition))
	s.mux.HandleFunc("GET /api/chat/conversations", s.requireAuth(s.handleListChatConversations))
	s.mux.HandleFunc("POST /api/chat/conversations", s.requireAuth(s.handleCreateChatConversation))
	s.mux.HandleFunc("DELETE /api/chat/conversations/{id}", s.requireAuth(s.handleDeleteChatConversation))
	s.mux.HandleFunc("GET /api/chat/conversations/{id}/messages", s.requireAuth(s.handleListChatMessages))
	s.mux.HandleFunc("POST /api/chat/conversations/{id}/messages", s.requireAuth(s.handleSendChatMessage))

	// Tool Executions, Tool Policies, Guardrail Rules & Workspace Explorer
	s.mux.HandleFunc("GET /api/executions", s.requireAuth(s.handleListExecutions))
	s.mux.HandleFunc("GET /api/tools", s.requireAuth(s.handleListTools))
	s.mux.HandleFunc("PUT /api/tools/{key}", s.requireRole("admin", s.handleUpdateToolPolicy))
	s.mux.HandleFunc("GET /api/guardrails", s.requireAuth(s.handleListGuardrails))
	s.mux.HandleFunc("POST /api/guardrails", s.requireRole("admin", s.handleCreateGuardrail))
	s.mux.HandleFunc("PUT /api/guardrails/{id}", s.requireRole("admin", s.handleUpdateGuardrail))
	s.mux.HandleFunc("DELETE /api/guardrails/{id}", s.requireRole("admin", s.handleDeleteGuardrail))
	s.mux.HandleFunc("GET /api/workspace/files", s.requireAuth(s.handleListWorkspaceFiles))

	// Task Templates & Verification Report Exports
	s.mux.HandleFunc("GET /api/task-templates", s.requireAuth(s.handleListTaskTemplates))
	s.mux.HandleFunc("POST /api/task-templates", s.requireAuth(s.handleCreateTaskTemplate))
	s.mux.HandleFunc("DELETE /api/task-templates/{id}", s.requireAuth(s.handleDeleteTaskTemplate))
	s.mux.HandleFunc("GET /api/reports/export", s.requireAuth(s.handleExportReport))

	// Agents, Traces & SSE Live Activity
	s.mux.HandleFunc("GET /api/agents", s.requireAuth(s.handleListAgents))
	s.mux.HandleFunc("GET /api/agents/{id}", s.requireAuth(s.handleGetAgent))
	s.mux.HandleFunc("GET /api/agents/{id}/traces", s.requireAuth(s.handleAgentTraces))
	s.mux.HandleFunc("GET /api/traces/search", s.requireAuth(s.handleSearchTraces))
	s.mux.HandleFunc("GET /api/events/recent", s.requireAuth(s.handleRecentEvents))
	s.mux.HandleFunc("GET /api/events/stream", s.requireAuth(s.handleEventStream))

	// Jobs / Vacancies
	s.mux.HandleFunc("GET /api/jobs", s.requireAuth(s.handleListJobs))
	s.mux.HandleFunc("GET /api/jobs/{id}", s.requireAuth(s.handleGetJob))
	s.mux.HandleFunc("POST /api/jobs/search", s.requireAuth(s.handleSearchJobs))
	s.mux.HandleFunc("POST /api/jobs/{id}/analyze", s.requireAuth(s.handleAnalyzeJob))

	// Applications, Approvals & Interview Prep
	s.mux.HandleFunc("GET /api/applications", s.requireAuth(s.handleListApplications))
	s.mux.HandleFunc("POST /api/applications/retry-uncertain", s.requireAuth(s.handleRetryUncertainApplications))
	s.mux.HandleFunc("POST /api/applications/bulk", s.requireAuth(s.handleBulkApplicationsAction))
	s.mux.HandleFunc("GET /api/applications/{id}", s.requireAuth(s.handleGetApplication))
	s.mux.HandleFunc("PUT /api/applications/{id}", s.requireAuth(s.handleUpdateApplication))
	s.mux.HandleFunc("DELETE /api/applications/{id}", s.requireAuth(s.handleDeleteApplication))
	s.mux.HandleFunc("POST /api/applications/{id}/prepare", s.requireAuth(s.handlePrepareApplication))
	s.mux.HandleFunc("POST /api/applications/{id}/approve", s.requireAuth(s.handleApproveApplication))
	s.mux.HandleFunc("POST /api/applications/{id}/submit", s.requireAuth(s.handleApproveApplication))
	s.mux.HandleFunc("POST /api/applications/{id}/submit-otp", s.requireAuth(s.handleSubmitApplicationOTP))
	s.mux.HandleFunc("POST /api/tools/web-search", s.requireAuth(s.handleWebSearch))
	s.mux.HandleFunc("POST /api/applications/{id}/interview-prep", s.requireAuth(s.handleGenerateInterviewPrep))
	s.mux.HandleFunc("GET /api/applications/{id}/interview-prep", s.requireAuth(s.handleGetInterviewPrep))
	s.mux.HandleFunc("GET /api/approvals", s.requireAuth(s.handleListApprovals))
	s.mux.HandleFunc("POST /api/approvals/decide-all", s.requireAuth(s.handleDecideAllApprovals))
	s.mux.HandleFunc("POST /api/approvals/{id}/decide", s.requireAuth(s.handleDecideApproval))

	// Candidate Profile, CV Upload, LinkedIn Intelligence & Reconciliation
	s.mux.HandleFunc("GET /api/candidate", s.requireAuth(s.handleGetCandidate))
	s.mux.HandleFunc("PUT /api/candidate", s.requireAuth(s.handleUpdateCandidate))
	s.mux.HandleFunc("POST /api/candidate/cv/upload", s.requireAuth(s.handleUploadCV))
	s.mux.HandleFunc("GET /api/candidate/cv", s.requireAuth(s.handleListCVs))
	s.mux.HandleFunc("POST /api/candidate/cv/generate", s.requireAuth(s.handleGenerateCV))
	s.mux.HandleFunc("POST /api/candidate/linkedin/connect", s.requireAuth(s.handleConnectLinkedIn))
	s.mux.HandleFunc("POST /api/candidate/linkedin/generate-cv", s.requireAuth(s.handleGenerateCVFromLinkedIn))
	s.mux.HandleFunc("DELETE /api/candidate/linkedin", s.requireAuth(s.handleDisconnectLinkedIn))
	s.mux.HandleFunc("POST /api/candidate/linkedin/import", s.requireAuth(s.handleImportLinkedIn))
	s.mux.HandleFunc("POST /api/candidate/linkedin/refresh", s.requireAuth(s.handleRefreshLinkedIn))
	s.mux.HandleFunc("POST /api/candidate/reconciliation/{id}/resolve", s.requireAuth(s.handleResolveReconciliation))
	s.mux.HandleFunc("POST /api/candidate/deduplicate", s.requireAuth(s.handleDeduplicateCandidate))
	s.mux.HandleFunc("GET /api/candidate/onboarding", s.requireAuth(s.handleGetOnboardingStatus))
	s.mux.HandleFunc("POST /api/candidate/onboarding/complete", s.requireAuth(s.handleCompleteOnboarding))

	// Documents (Cover Letters + Download)
	s.mux.HandleFunc("GET /api/documents", s.requireAuth(s.handleListDocuments))
	s.mux.HandleFunc("POST /api/documents/cover-letter", s.requireAuth(s.handleGenerateCoverLetter))
	s.mux.HandleFunc("PUT /api/documents/{id}", s.requireAuth(s.handleUpdateDocument))
	s.mux.HandleFunc("GET /api/documents/download", s.requireAuth(s.handleDownloadDocument))

	// Portals
	s.mux.HandleFunc("GET /api/portals", s.requireAuth(s.handleListPortals))
	s.mux.HandleFunc("POST /api/portals", s.requireRole("admin", s.handleCreatePortal))
	s.mux.HandleFunc("PUT /api/portals/{id}", s.requireRole("admin", s.handleUpdatePortal))
	s.mux.HandleFunc("POST /api/portals/discover", s.requireAuth(s.handleDiscoverPortals))

	// Multi-LLM Providers
	s.mux.HandleFunc("GET /api/llm/providers", s.requireAuth(s.handleListLLMProviders))
	s.mux.HandleFunc("POST /api/llm/providers", s.requireAuth(s.handleCreateLLMProvider))
	s.mux.HandleFunc("PUT /api/llm/providers/{id}", s.requireAuth(s.handleUpdateLLMProvider))
	s.mux.HandleFunc("DELETE /api/llm/providers/{id}", s.requireAuth(s.handleDeleteLLMProvider))
	s.mux.HandleFunc("POST /api/llm/providers/{id}/test", s.requireAuth(s.handleTestLLMProvider))
	s.mux.HandleFunc("GET /api/llm/roles", s.requireAuth(s.handleListLLMRoles))
	s.mux.HandleFunc("PUT /api/llm/roles", s.requireRole("admin", s.handleSetLLMRole))
	s.mux.HandleFunc("GET /api/llm/usage", s.requireAuth(s.handleLLMUsage))
	s.mux.HandleFunc("GET /api/llm/usage/analytics", s.requireAuth(s.handleLLMUsageAnalytics))
	s.mux.HandleFunc("GET /api/llm/records", s.requireAuth(s.handleListLLMRecords))

	// Skills & MCP
	s.mux.HandleFunc("GET /api/skills", s.requireAuth(s.handleListSkills))
	s.mux.HandleFunc("GET /api/skills/stats", s.requireAuth(s.handleSkillStats))
	s.mux.HandleFunc("GET /api/skills/gaps", s.requireAuth(s.handleSkillGaps))
	s.mux.HandleFunc("POST /api/skills/discover", s.requireAuth(s.handleDiscoverSkills))
	s.mux.HandleFunc("POST /api/skills/create", s.requireRole("admin", s.handleCreateSkill))
	s.mux.HandleFunc("POST /api/skills/upload", s.requireRole("admin", s.handleUploadSkill))
	s.mux.HandleFunc("POST /api/skills/{id}/review", s.requireAuth(s.handleReviewSkill))
	s.mux.HandleFunc("POST /api/skills/{id}/install", s.requireRole("admin", s.handleInstallSkill))
	s.mux.HandleFunc("GET /api/skills/{slug}/files", s.requireAuth(s.handleListSkillFiles))
	s.mux.HandleFunc("GET /api/skills/{slug}/file", s.requireAuth(s.handleGetSkillFile))
	s.mux.HandleFunc("PUT /api/skills/{slug}/file", s.requireRole("admin", s.handlePutSkillFile))
	s.mux.HandleFunc("GET /api/skills/{slug}/visibility", s.requireAuth(s.handleGetSkillVisibility))
	s.mux.HandleFunc("PUT /api/skills/{slug}/visibility", s.requireRole("admin", s.handleSetSkillVisibility))
	s.mux.HandleFunc("POST /api/skills/{slug}/invoke", s.requireAuth(s.handleInvokeSkill))
	s.mux.HandleFunc("DELETE /api/skills/{slug}", s.requireRole("admin", s.handleDeleteSkill))
	s.mux.HandleFunc("GET /api/mcp/servers", s.requireAuth(s.handleListMCPServers))
	s.mux.HandleFunc("POST /api/mcp/servers", s.requireRole("admin", s.handleCreateMCPServer))
	s.mux.HandleFunc("PUT /api/mcp/servers/{id}", s.requireRole("admin", s.handleToggleMCPServer))
	s.mux.HandleFunc("DELETE /api/mcp/servers/{id}", s.requireRole("admin", s.handleDeleteMCPServer))
	s.mux.HandleFunc("POST /api/mcp/servers/{id}/discover", s.requireRole("admin", s.handleDiscoverMCPTools))
	s.mux.HandleFunc("POST /api/mcp/servers/{id}/call", s.requireRole("admin", s.handleCallMCPTool))
	s.mux.HandleFunc("GET /api/mcp/executions", s.requireAuth(s.handleListMCPExecutions))

	// Dual-Graph Memory Explorer & Pattern Recognition Recall
	s.mux.HandleFunc("GET /api/memory/graph", s.requireAuth(s.handleMemoryGraph))
	s.mux.HandleFunc("GET /api/memory/overview", s.requireAuth(s.handleMemoryOverview))
	s.mux.HandleFunc("GET /api/memory/recall", s.requireAuth(s.handleMemoryRecall))

	// Browser Sessions & Action History
	s.mux.HandleFunc("GET /api/browser/sessions", s.requireAuth(s.handleListBrowserSessions))
	s.mux.HandleFunc("POST /api/browser/sessions", s.requireAuth(s.handleStartBrowserSession))
	s.mux.HandleFunc("POST /api/browser/sessions/{id}/capture", s.requireAuth(s.handleCaptureBrowserSession))
	s.mux.HandleFunc("GET /api/browser/actions", s.requireAuth(s.handleListBrowserActions))
	s.mux.HandleFunc("GET /api/browser/screenshot", s.requireAuth(s.handleBrowserScreenshot))

	// Notifications, Settings, Audit Logs & Backups
	s.mux.HandleFunc("GET /api/notifications", s.requireAuth(s.handleListNotifications))
	s.mux.HandleFunc("POST /api/notifications/{id}/read", s.requireAuth(s.handleReadNotification))
	s.mux.HandleFunc("GET /api/notifications/channels", s.requireAuth(s.handleListNotificationChannels))
	s.mux.HandleFunc("POST /api/notifications/channels", s.requireAuth(s.handleSaveNotificationChannel))
	s.mux.HandleFunc("POST /api/notifications/classify-email", s.requireAuth(s.handleClassifyEmail))
	s.mux.HandleFunc("GET /api/settings", s.requireRole("admin", s.handleGetSettings))
	s.mux.HandleFunc("PUT /api/settings", s.requireRole("admin", s.handleUpdateSettings))
	s.mux.HandleFunc("GET /api/settings/preferences", s.requireAuth(s.handleGetSettingsPreferences))
	s.mux.HandleFunc("PUT /api/settings/preferences", s.requireAuth(s.handleUpdateSettingsPreferences))
	s.mux.HandleFunc("POST /api/settings/gmail/test", s.requireAuth(s.handleTestGmailIMAP))
	s.mux.HandleFunc("POST /api/settings/gmail/process-followups", s.requireAuth(s.handleProcessGmailFollowUps))
	s.mux.HandleFunc("GET /api/egress/profile", s.requireAuth(s.handleGetEgressProfile))
	s.mux.HandleFunc("PUT /api/egress/profile", s.requireRole("admin", s.handleSetEgressProfile))
	s.mux.HandleFunc("GET /api/logs", s.requireSuperAdmin(s.handleListLogs))
	s.mux.HandleFunc("GET /api/logs/stream", s.requireSuperAdmin(s.handleLogStream))
	s.mux.HandleFunc("GET /api/audit-logs", s.requireAuth(s.handleAuditLogs))
	s.mux.HandleFunc("POST /api/system/backup", s.requireRole("admin", s.handleTriggerBackup))

	// Frontend proxy or static asset fallback on root
	if s.Cfg.FrontendProxyURL != "" {
		if target, err := url.Parse(s.Cfg.FrontendProxyURL); err == nil {
			proxy := httputil.NewSingleHostReverseProxy(target)
			s.mux.Handle("/", proxy)
			return
		}
	}
	if s.Cfg.FrontendStaticDir != "" {
		if st, err := os.Stat(s.Cfg.FrontendStaticDir); err == nil && st.IsDir() {
			s.mux.Handle("/", spaFileServer(s.Cfg.FrontendStaticDir))
			return
		}
	}
	s.mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"service": "Jobtex-Finder API",
			"status":  "running",
			"docs":    "/api/health",
		})
	})
}

func spaFileServer(dir string) http.Handler {
	fs := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clean := filepath.Clean(r.URL.Path)
		full := filepath.Join(dir, clean)
		if info, err := os.Stat(full); err == nil && !info.IsDir() {
			fs.ServeHTTP(w, r)
			return
		}
		if _, err := os.Stat(full + ".html"); err == nil {
			http.ServeFile(w, r, full+".html")
			return
		}
		http.ServeFile(w, r, filepath.Join(dir, "index.html"))
	})
}

func (s *Server) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ip := clientIP(r)
		if !s.apiLimiter.Allow(ip) {
			writeErr(w, http.StatusTooManyRequests, "rate limit exceeded")
			return
		}
		tok := extractToken(r)
		if tok == "" {
			writeErr(w, http.StatusUnauthorized, "authentication required")
			return
		}
		user, claims, err := s.Auth.Authenticate(r.Context(), tok)
		if err != nil {
			writeErr(w, http.StatusUnauthorized, err.Error())
			return
		}
		ctx := context.WithValue(r.Context(), ctxUser, user)
		ctx = context.WithValue(ctx, ctxClaims, claims)
		ctx = llm.WithUserID(ctx, user.ID)
		next(w, r.WithContext(ctx))
	}
}

func (s *Server) requireRole(role string, next http.HandlerFunc) http.HandlerFunc {
	return s.requireAuth(func(w http.ResponseWriter, r *http.Request) {
		u := currentUser(r)
		if u == nil || (u.Role != role && u.Role != "admin" && u.Role != "superadmin") {
			writeErr(w, http.StatusForbidden, "insufficient permissions")
			return
		}
		next(w, r)
	})
}

func (s *Server) corsMiddleware(next http.Handler) http.Handler {
	allowed := map[string]bool{}
	for _, o := range s.Cfg.CORSAllowedOrigins {
		allowed[o] = true
	}
	isLocalOrigin := func(origin string) bool {
		u, err := url.Parse(origin)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
			return false
		}
		h := strings.ToLower(u.Hostname())
		return h == "localhost" || h == "127.0.0.1"
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && (allowed[origin] || isLocalOrigin(origin)) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-CSRF-Token")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
		w.Header().Set("X-Permitted-Cross-Domain-Policies", "none")
		if s.Cfg.CookieSecure || r.TLS != nil {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		next.ServeHTTP(w, r)
	})
}

func extractToken(r *http.Request) string {
	if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
	}
	if c, err := r.Cookie("jobtex_session"); err == nil && c.Value != "" {
		return c.Value
	}
	// Support SSE EventSource token query param
	if q := r.URL.Query().Get("token"); q != "" {
		return q
	}
	return ""
}

func currentUser(r *http.Request) *auth.User {
	u, _ := r.Context().Value(ctxUser).(*auth.User)
	return u
}

func currentClaims(r *http.Request) *security.Claims {
	c, _ := r.Context().Value(ctxClaims).(*security.Claims)
	return c
}

func clientIP(r *http.Request) string {
	if h := r.RemoteAddr; h != "" {
		if idx := strings.LastIndex(h, ":"); idx > 0 {
			return h[:idx]
		}
		return h
	}
	return "unknown"
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"error": msg})
}

func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 4*1024*1024))
	return dec.Decode(dst)
}

func (s *Server) setSessionCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "jobtex_session",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   s.Cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int((7 * 24 * time.Hour).Seconds()),
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	pgOK := s.Store.Pool.Ping(ctx) == nil
	redisOK := false
	if s.Store.Redis != nil {
		redisOK = s.Store.Redis.Ping(ctx).Err() == nil
	}
	browserStatus := "offline"
	if _, err := s.Browser.Health(ctx); err == nil {
		browserStatus = "healthy"
	}
	needsSetup, _ := s.Auth.NeedsSetup(ctx)
	egressProfile := "balanced"
	if s.Governor != nil {
		if st := s.Governor.Status(); st != nil {
			if p, ok := st["profile"].(egress.Profile); ok && p.Name != "" {
				egressProfile = p.Name
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":          "ok",
		"version":         "1.0.0",
		"postgres":        pgOK,
		"pgvector":        s.Store.HasPgVector,
		"redis":           redisOK,
		"browser_service": browserStatus,
		"egress_profile":  egressProfile,
		"needs_setup":     needsSetup,
		"timestamp":       time.Now().UTC().Format(time.RFC3339),
	})
}

func (s *Server) handleSetupStatus(w http.ResponseWriter, r *http.Request) {
	needs, err := s.Auth.NeedsSetup(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"needs_setup": needs})
}

func (s *Server) handleSetupComplete(w http.ResponseWriter, r *http.Request) {
	var body struct {
		SetupToken string `json:"setup_token"`
		Email      string `json:"email"`
		FullName   string `json:"full_name"`
		Password   string `json:"password"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	u, tok, err := s.Auth.CompleteSetup(r.Context(), body.SetupToken, body.Email, body.FullName, body.Password, clientIP(r), r.UserAgent())
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	s.setSessionCookie(w, tok)
	writeJSON(w, http.StatusCreated, map[string]any{"user": u, "token": tok})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r)
	if !s.loginLimiter.Allow(ip) {
		writeErr(w, http.StatusTooManyRequests, "too many login attempts; try again shortly")
		return
	}
	var body struct {
		Email    string `json:"email"`
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	identifier := strings.TrimSpace(body.Email)
	if identifier == "" {
		identifier = strings.TrimSpace(body.Username)
	}
	u, tok, err := s.Auth.Login(r.Context(), identifier, body.Password, ip, r.UserAgent())
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	s.setSessionCookie(w, tok)
	writeJSON(w, http.StatusOK, map[string]any{"user": u, "token": tok})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	c := currentClaims(r)
	_ = s.Auth.Logout(r.Context(), c.SID, u.ID, u.Email, clientIP(r))
	http.SetCookie(w, &http.Cookie{Name: "jobtex_session", Value: "", Path: "/", MaxAge: -1, HttpOnly: true})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"user": currentUser(r)})
}

// handleChangePassword allows ANY authenticated user (Super Admin, Admin, or normal user)
// to update their own password after verifying their current password, or retain their existing password.
func (s *Server) handleChangePassword(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if !s.loginLimiter.Allow(clientIP(r)) {
		writeErr(w, http.StatusTooManyRequests, "too many password change attempts; please try again shortly")
		return
	}
	u := currentUser(r)
	claims := currentClaims(r)
	if u == nil {
		writeErr(w, http.StatusUnauthorized, "authentication required")
		return
	}
	var body struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
		ConfirmPassword string `json:"confirm_password"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}
	newPass := strings.TrimSpace(body.NewPassword)
	if newPass == "" {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":      true,
			"changed": false,
			"message": "Your existing password was kept unchanged.",
		})
		return
	}
	if body.CurrentPassword == "" {
		writeErr(w, http.StatusBadRequest, "Current password is required to set a new password.")
		return
	}
	if body.ConfirmPassword != "" && newPass != strings.TrimSpace(body.ConfirmPassword) {
		writeErr(w, http.StatusBadRequest, "New password and confirm password do not match.")
		return
	}
	if err := security.ValidatePasswordStrength(newPass); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}

	var currentHash string
	if err := s.Store.Pool.QueryRow(ctx, `SELECT password_hash FROM users WHERE id=$1`, u.ID).Scan(&currentHash); err != nil {
		writeErr(w, http.StatusNotFound, "account not found")
		return
	}
	if !security.VerifyPassword(body.CurrentPassword, currentHash) {
		writeErr(w, http.StatusUnauthorized, "Current password is incorrect.")
		return
	}
	if body.CurrentPassword == newPass {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":      true,
			"changed": false,
			"message": "New password matches your current password — existing password retained.",
		})
		return
	}

	newHash, err := security.HashPassword(newPass)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "failed to hash new password")
		return
	}
	sealedPass := ""
	if s.Vault != nil {
		sealedPass, _ = s.Vault.Seal(newPass, "users.password_enc")
	}
	if _, err := s.Store.Pool.Exec(ctx, `
		UPDATE users SET password_hash=$2, password_enc=$3, updated_at=NOW() WHERE id=$1
	`, u.ID, newHash, sealedPass); err != nil {
		writeErr(w, http.StatusInternalServerError, "failed to update password: "+err.Error())
		return
	}
	// Revoke other sessions while keeping the current session active
	if claims != nil && claims.SID != "" {
		_, _ = s.Store.Pool.Exec(ctx, `UPDATE user_sessions SET revoked_at=NOW() WHERE user_id=$1 AND id<>$2 AND revoked_at IS NULL`, u.ID, claims.SID)
	}
	s.Store.RecordAudit(ctx, &u.ID, u.Email, "auth.change_password", "user", u.ID, clientIP(r), "success", map[string]any{"role": u.Role})
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"changed": true,
		"message": "Password updated successfully. Other active sessions have been signed out.",
	})
}

func (s *Server) handleListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := s.Auth.ListUsers(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"users": users})
}

func (s *Server) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email    string `json:"email"`
		FullName string `json:"full_name"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}
	u, err := s.Auth.CreateUser(r.Context(), body.Email, body.FullName, body.Password, body.Role)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	actor := currentUser(r)
	s.Store.RecordAudit(r.Context(), &actor.ID, actor.Email, "user.create", "user", u.ID, clientIP(r), "success", map[string]any{"role": u.Role})
	writeJSON(w, http.StatusCreated, map[string]any{"user": u})
}

func (s *Server) handleEventStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeErr(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}
	u := currentUser(r)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	// Send ONLY this user's recent task events (strict multi-tenant isolation)
	for _, ev := range s.filterEventsForUser(r.Context(), u.ID, 30) {
		b, _ := json.Marshal(ev)
		fmt.Fprintf(w, "event: activity\ndata: %s\n\n", b)
	}
	flusher.Flush()

	ch, unsub := s.Hub.Subscribe()
	defer unsub()
	keepalive := time.NewTicker(20 * time.Second)
	defer keepalive.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-keepalive.C:
			fmt.Fprint(w, ": ping\n\n")
			flusher.Flush()
		case ev, ok := <-ch:
			if !ok {
				return
			}
			if ev.TaskID == "" || !s.userTaskIDSet(r.Context(), u.ID)[ev.TaskID] {
				continue
			}
			b, _ := json.Marshal(ev)
			fmt.Fprintf(w, "event: activity\ndata: %s\n\n", b)
			flusher.Flush()
		}
	}
}
