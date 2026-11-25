package auth_test

import (
	"context"
	"testing"

	"github.com/jobtex-finder/backend/internal/auth"
	"github.com/jobtex-finder/backend/internal/db"
	"github.com/jobtex-finder/backend/internal/security"
)

func TestSetupLoginAuthenticateLogoutAgainstRealPostgres(t *testing.T) {
	pg, err := db.StartEmbeddedPostgres(t.TempDir(), 55441, "jobtex_auth_test")
	if err != nil {
		t.Fatalf("StartEmbeddedPostgres: %v", err)
	}
	defer func() { _ = pg.Stop() }()

	ctx := context.Background()
	store, err := db.Open(ctx, pg.DSN, "")
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	defer store.Close()

	vault, err := security.NewVault(t.TempDir(), "")
	if err != nil {
		t.Fatalf("NewVault: %v", err)
	}

	svc, err := auth.NewService(ctx, store, vault, "", "")
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	if needs, err := svc.NeedsSetup(ctx); err != nil || !needs {
		t.Fatalf("expected NeedsSetup=true, got %v err=%v", needs, err)
	}
	token := svc.SetupToken()
	if token == "" {
		t.Fatal("expected non-empty one-time setup token")
	}

	if _, _, err := svc.CompleteSetup(ctx, "wrong-token", "admin@jobtex.local", "Admin User", "SecurePass!123", "127.0.0.1", "test"); err == nil {
		t.Fatal("expected wrong setup token to fail")
	}

	user, jwtTok, err := svc.CompleteSetup(ctx, token, "admin@jobtex.local", "Admin User", "SecurePass!123", "127.0.0.1", "test")
	if err != nil {
		t.Fatalf("CompleteSetup: %v", err)
	}
	if user.Role != "admin" || jwtTok == "" {
		t.Fatalf("unexpected setup result: user=%+v", user)
	}

	// Authenticate with session token
	authed, claims, err := svc.Authenticate(ctx, jwtTok)
	if err != nil || authed.ID != user.ID {
		t.Fatalf("Authenticate failed: err=%v", err)
	}

	// Logout revokes session
	if err := svc.Logout(ctx, claims.SID, user.ID, user.Email, "127.0.0.1"); err != nil {
		t.Fatalf("Logout: %v", err)
	}
	if _, _, err := svc.Authenticate(ctx, jwtTok); err == nil {
		t.Fatal("expected revoked token to fail authentication")
	}

	// Login again with valid password
	_, loginTok, err := svc.Login(ctx, "admin@jobtex.local", "SecurePass!123", "127.0.0.1", "test")
	if err != nil || loginTok == "" {
		t.Fatalf("Login failed: %v", err)
	}
}
