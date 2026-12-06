package auth

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/jobtex-finder/backend/internal/db"
	"github.com/jobtex-finder/backend/internal/security"
)

// User represents an authenticated Jobtex-Finder user.
type User struct {
	ID          string     `json:"id"`
	Username    string     `json:"username,omitempty"`
	Email       string     `json:"email"`
	FullName    string     `json:"full_name"`
	Role        string     `json:"role"`
	IsActive    bool       `json:"is_active"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

// Service manages first-run setup tokens, authentication, sessions, and RBAC.
type Service struct {
	store      *db.Store
	vault      *security.Vault
	mu         sync.RWMutex
	setupToken string
	sessionTTL time.Duration
}

// NewService constructs an Auth Service and ensures a one-time setup token exists if no admin is configured.
func NewService(ctx context.Context, store *db.Store, vault *security.Vault, initEmail, initPassword string) (*Service, error) {
	s := &Service{
		store:      store,
		vault:      vault,
		sessionTTL: 7 * 24 * time.Hour,
	}

	hasUsers, err := s.HasAnyUsers(ctx)
	if err != nil {
		return nil, err
	}
	if !hasUsers {
		if strings.TrimSpace(initEmail) != "" && len(initPassword) >= 8 {
			if _, err := s.createAdminInternal(ctx, initEmail, "Administrator", initPassword); err != nil {
				return nil, fmt.Errorf("bootstrap initial admin: %w", err)
			}
			log.Printf("[auth] Bootstrapped initial administrator account (%s) from environment", initEmail)
		} else {
			tok, err := security.RandomToken(24)
			if err != nil {
				return nil, err
			}
			s.setupToken = tok
			log.Printf("[auth] No administrator exists. One-time Setup token for /setup: %s", tok)
		}
	}
	return s, nil
}

// EnsureSuperAdmin idempotently guarantees the default Super Admin account exists (username: admin).
func (s *Service) EnsureSuperAdmin(ctx context.Context) error {
	var existingID string
	err := s.store.Pool.QueryRow(ctx, `
		SELECT id FROM users
		WHERE LOWER(COALESCE(username,'')) = 'admin' OR role = 'superadmin'
		LIMIT 1
	`).Scan(&existingID)
	if err == nil && existingID != "" {
		// Ensure existing superadmin has username='admin' and role='superadmin'
		_, _ = s.store.Pool.Exec(ctx, `
			UPDATE users SET role='superadmin', username=COALESCE(NULLIF(username,''), 'admin'), is_active=TRUE, updated_at=NOW()
			WHERE id=$1
		`, existingID)
		return nil
	}

	const defaultSuperUser = "admin"
	const defaultSuperEmail = "admin@jobtex.local"
	const defaultSuperPass = "Pa$$@w0rd"

	hash, err := security.HashPassword(defaultSuperPass)
	if err != nil {
		return fmt.Errorf("hash superadmin password: %w", err)
	}
	sealedPass, _ := s.vault.Seal(defaultSuperPass, "users.password_enc")

	err = s.store.WithTx(ctx, func(tx pgx.Tx) error {
		var uid string
		if err := tx.QueryRow(ctx, `
			INSERT INTO users (username, email, full_name, password_hash, password_enc, role, is_active)
			VALUES ($1, $2, $3, $4, $5, 'superadmin', TRUE)
			ON CONFLICT (email) DO UPDATE
				SET username = EXCLUDED.username,
				    password_enc = COALESCE(NULLIF(users.password_enc,''), EXCLUDED.password_enc),
				    role = 'superadmin',
				    is_active = TRUE,
				    updated_at = NOW()
			RETURNING id
		`, defaultSuperUser, defaultSuperEmail, "Super Administrator", hash, sealedPass).Scan(&uid); err != nil {
			return err
		}
		var candID string
		if err := tx.QueryRow(ctx, `
			INSERT INTO candidate_profiles (user_id, full_name, email)
			VALUES ($1, $2, $3)
			ON CONFLICT (user_id) DO UPDATE SET updated_at = NOW()
			RETURNING id
		`, uid, "Super Administrator", defaultSuperEmail).Scan(&candID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO candidate_preferences (candidate_id) VALUES ($1)
			ON CONFLICT (candidate_id) DO NOTHING
		`, candID)
		return err
	})
	if err != nil {
		return fmt.Errorf("seed superadmin: %w", err)
	}
	log.Printf("==================================================================")
	log.Printf("[auth] SUPER ADMIN ACCOUNT INITIALIZED")
	log.Printf("[auth]   Username : %s (or %s)", defaultSuperUser, defaultSuperEmail)
	log.Printf("[auth]   Password : %s", defaultSuperPass)
	log.Printf("[auth]   Dashboard: /superadmin (restricted to Super Admin only)")
	log.Printf("==================================================================")
	return nil
}

// SetupToken returns the active one-time setup token (empty once setup completes).
func (s *Service) SetupToken() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.setupToken
}

// NeedsSetup returns true when no user account has been initialized yet.
func (s *Service) NeedsSetup(ctx context.Context) (bool, error) {
	has, err := s.HasAnyUsers(ctx)
	return !has, err
}

// HasAnyUsers returns true if at least one row exists in users.
func (s *Service) HasAnyUsers(ctx context.Context) (bool, error) {
	var count int
	if err := s.store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

// CompleteSetup validates the one-time setup token and creates the first administrator account.
func (s *Service) CompleteSetup(ctx context.Context, token, email, fullName, password, ip, ua string) (*User, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	hasUsers, err := s.HasAnyUsers(ctx)
	if err != nil {
		return nil, "", err
	}
	if hasUsers {
		return nil, "", errors.New("system is already initialized")
	}
	if s.setupToken == "" || subtle.ConstantTimeCompare([]byte(strings.TrimSpace(token)), []byte(s.setupToken)) != 1 {
		return nil, "", errors.New("invalid one-time setup token")
	}

	user, err := s.createAdminInternal(ctx, email, fullName, password)
	if err != nil {
		return nil, "", err
	}
	s.setupToken = ""
	jwtToken, err := s.createSession(ctx, user, ip, ua)
	if err != nil {
		return nil, "", err
	}
	s.store.RecordAudit(ctx, &user.ID, user.Email, "system.setup", "user", user.ID, ip, "success", map[string]any{"role": "admin"})
	return user, jwtToken, nil
}

func (s *Service) createAdminInternal(ctx context.Context, email, fullName, password string) (*User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || !strings.Contains(email, "@") {
		return nil, errors.New("valid email address is required")
	}
	hash, err := security.HashPassword(password)
	if err != nil {
		return nil, err
	}
	sealedPass, _ := s.vault.Seal(password, "users.password_enc")
	if strings.TrimSpace(fullName) == "" {
		fullName = "Administrator"
	}

	var u User
	err = s.store.WithTx(ctx, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			INSERT INTO users (email, full_name, password_hash, password_enc, role, is_active)
			VALUES ($1, $2, $3, $4, 'admin', TRUE)
			RETURNING id, email, full_name, role, is_active, last_login_at, created_at
		`, email, fullName, hash, sealedPass).Scan(&u.ID, &u.Email, &u.FullName, &u.Role, &u.IsActive, &u.LastLoginAt, &u.CreatedAt); err != nil {
			return err
		}
		var candID string
		if err := tx.QueryRow(ctx, `
			INSERT INTO candidate_profiles (user_id, full_name, email)
			VALUES ($1, $2, $3)
			RETURNING id
		`, u.ID, fullName, email).Scan(&candID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO candidate_preferences (candidate_id) VALUES ($1)`, candID)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("create admin: %w", err)
	}
	return &u, nil
}

// CreateUser allows an admin to provision additional operator/viewer/admin users.
func (s *Service) CreateUser(ctx context.Context, email, fullName, password, role string) (*User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || !strings.Contains(email, "@") {
		return nil, errors.New("valid email address is required")
	}
	if role != "admin" && role != "operator" && role != "viewer" {
		return nil, errors.New("role must be admin, operator, or viewer")
	}
	hash, err := security.HashPassword(password)
	if err != nil {
		return nil, err
	}
	sealedPass, _ := s.vault.Seal(password, "users.password_enc")
	var u User
	err = s.store.WithTx(ctx, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			INSERT INTO users (email, full_name, password_hash, password_enc, role, is_active)
			VALUES ($1, $2, $3, $4, $5, TRUE)
			RETURNING id, email, full_name, role, is_active, last_login_at, created_at
		`, email, fullName, hash, sealedPass, role).Scan(&u.ID, &u.Email, &u.FullName, &u.Role, &u.IsActive, &u.LastLoginAt, &u.CreatedAt); err != nil {
			return err
		}
		var candID string
		if err := tx.QueryRow(ctx, `
			INSERT INTO candidate_profiles (user_id, full_name, email)
			VALUES ($1, $2, $3)
			RETURNING id
		`, u.ID, fullName, email).Scan(&candID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO candidate_preferences (candidate_id) VALUES ($1)`, candID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// Login authenticates email or username + password and issues a tracked JWT session.
func (s *Service) Login(ctx context.Context, identifier, password, ip, ua string) (*User, string, error) {
	identifier = strings.ToLower(strings.TrimSpace(identifier))
	var u User
	var hash string
	err := s.store.Pool.QueryRow(ctx, `
		SELECT id, COALESCE(username,''), email, full_name, password_hash, role, is_active, last_login_at, created_at
		FROM users
		WHERE LOWER(email) = $1 OR LOWER(COALESCE(username,'')) = $1
		LIMIT 1
	`, identifier).Scan(&u.ID, &u.Username, &u.Email, &u.FullName, &hash, &u.Role, &u.IsActive, &u.LastLoginAt, &u.CreatedAt)
	if err != nil {
		s.store.RecordAudit(ctx, nil, identifier, "auth.login", "user", "", ip, "failure", map[string]any{"reason": "not_found"})
		return nil, "", errors.New("invalid username/email or password")
	}
	if !u.IsActive || !security.VerifyPassword(password, hash) {
		s.store.RecordAudit(ctx, &u.ID, u.Email, "auth.login", "user", u.ID, ip, "failure", map[string]any{"reason": "bad_credentials"})
		return nil, "", errors.New("invalid username/email or password")
	}
	if sealed, sErr := s.vault.Seal(password, "users.password_enc"); sErr == nil && sealed != "" {
		_, _ = s.store.Pool.Exec(ctx, `UPDATE users SET last_login_at = NOW(), password_enc = $2, updated_at = NOW() WHERE id=$1`, u.ID, sealed)
	} else {
		_, _ = s.store.Pool.Exec(ctx, `UPDATE users SET last_login_at = NOW(), updated_at = NOW() WHERE id=$1`, u.ID)
	}
	tok, err := s.createSession(ctx, &u, ip, ua)
	if err != nil {
		return nil, "", err
	}
	s.store.RecordAudit(ctx, &u.ID, u.Email, "auth.login", "user", u.ID, ip, "success", nil)
	return &u, tok, nil
}

func (s *Service) createSession(ctx context.Context, u *User, ip, ua string) (string, error) {
	sid := uuid.NewString()
	tok, err := s.vault.IssueToken(u.ID, u.Email, u.Role, sid, s.sessionTTL)
	if err != nil {
		return "", err
	}
	th := sha256Hex(tok)
	expires := time.Now().UTC().Add(s.sessionTTL)
	_, err = s.store.Pool.Exec(ctx, `
		INSERT INTO user_sessions (id, user_id, token_hash, ip_address, user_agent, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, sid, u.ID, th, ip, ua, expires)
	if err != nil {
		return "", err
	}
	return tok, nil
}

// Authenticate verifies a bearer/cookie JWT against both cryptographic signature and active session table.
func (s *Service) Authenticate(ctx context.Context, tokenStr string) (*User, *security.Claims, error) {
	claims, err := s.vault.ParseToken(tokenStr)
	if err != nil {
		return nil, nil, errors.New("invalid or expired token")
	}
	th := sha256Hex(tokenStr)
	var u User
	err = s.store.Pool.QueryRow(ctx, `
		SELECT u.id, COALESCE(u.username,''), u.email, u.full_name, u.role, u.is_active, u.last_login_at, u.created_at
		FROM user_sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.id = $1 AND s.token_hash = $2 AND s.revoked_at IS NULL AND s.expires_at > NOW() AND u.is_active = TRUE
	`, claims.SID, th).Scan(&u.ID, &u.Username, &u.Email, &u.FullName, &u.Role, &u.IsActive, &u.LastLoginAt, &u.CreatedAt)
	if err != nil {
		return nil, nil, errors.New("session expired or revoked")
	}
	return &u, claims, nil
}

// Logout revokes the active session token.
func (s *Service) Logout(ctx context.Context, sessionID string, userID, email, ip string) error {
	_, err := s.store.Pool.Exec(ctx, `UPDATE user_sessions SET revoked_at = NOW() WHERE id=$1`, sessionID)
	s.store.RecordAudit(ctx, &userID, email, "auth.logout", "session", sessionID, ip, "success", nil)
	return err
}

// ListUsers returns all users (admin-only endpoint).
func (s *Service) ListUsers(ctx context.Context) ([]User, error) {
	rows, err := s.store.Pool.Query(ctx, `
		SELECT id, COALESCE(username,''), email, full_name, role, is_active, last_login_at, created_at
		FROM users ORDER BY created_at ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.FullName, &u.Role, &u.IsActive, &u.LastLoginAt, &u.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
