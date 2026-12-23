package services

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/sanda0/vps_pilot/internal/db"
	"github.com/sanda0/vps_pilot/internal/dto"
	"github.com/sanda0/vps_pilot/internal/roles"
)

// newApiTokens returns the service on a hub with users 1 (admin) and 2
// (operator).
func newApiTokens(t *testing.T) (ApiTokenService, *db.Repo) {
	t.Helper()
	op, ts, err := db.InitializeDatabases(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { op.Close(); ts.Close() })
	if _, err := op.Exec(`INSERT INTO users (id, username, email, password_hash, role) VALUES
		(1, 'root', 'root@example.com', 'x', 'admin'), (2, 'ops', 'ops@example.com', 'x', 'operator')`); err != nil {
		t.Fatal(err)
	}
	repo := db.NewRepo(op, ts)
	return NewApiTokenService(context.Background(), repo), repo
}

func mustCreateToken(t *testing.T, s ApiTokenService, userID int64, name, role string) *dto.CreatedApiTokenDto {
	t.Helper()
	tok, err := s.Create(userID, dto.CreateApiTokenRequest{Name: name, Role: role})
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func TestApiTokenCreate(t *testing.T) {
	s, repo := newApiTokens(t)
	never, tooLong := 0, 366
	tok := mustCreateToken(t, s, 2, " laptop ", "")
	if tok.Name != "laptop" || tok.Role != "viewer" || !strings.HasPrefix(tok.Token, "vpspat_") {
		t.Fatalf("created %+v", tok)
	}
	if tok.ExpiresAt == nil || *tok.ExpiresAt-tok.CreatedAt < 89*86400 || *tok.ExpiresAt-tok.CreatedAt > 91*86400 {
		t.Errorf("default expiry = %v, want about 90 days", tok.ExpiresAt)
	}
	if tok, err := s.Create(2, dto.CreateApiTokenRequest{Name: "ci", ExpiresInDays: &never}); err != nil || tok.ExpiresAt != nil {
		t.Errorf("never expiring = %+v, %v", tok, err)
	}
	var stored int
	repo.OperationalDB.QueryRow(`SELECT COUNT(*) FROM api_tokens WHERE token_hash LIKE '%vpspat_%'`).Scan(&stored)
	if stored != 0 {
		t.Error("the token itself is stored")
	}

	var invalid ErrInvalidApiToken
	for name, req := range map[string]dto.CreateApiTokenRequest{
		"no name":     {Name: " "},
		"long name":   {Name: strings.Repeat("a", 65)},
		"control":     {Name: "a\nb"},
		"bad role":    {Name: "x", Role: "root"},
		"above own":   {Name: "x", Role: "admin"},
		"long expiry": {Name: "x", ExpiresInDays: &tooLong},
	} {
		if _, err := s.Create(2, req); !errors.As(err, &invalid) {
			t.Errorf("%s: err = %v, want ErrInvalidApiToken", name, err)
		}
	}
	if _, err := s.Create(2, dto.CreateApiTokenRequest{Name: "laptop"}); !errors.Is(err, ErrApiTokenExists) {
		t.Errorf("same name: err = %v, want ErrApiTokenExists", err)
	}
	mustCreateToken(t, s, 1, "laptop", "admin") // names are per user
	if list, err := s.List(2); err != nil || len(list) != 2 {
		t.Errorf("List = %+v, %v, want the user's own 2", list, err)
	}
}

func TestApiTokenAuthenticate(t *testing.T) {
	s, repo := newApiTokens(t)
	ctx := context.Background()
	tok := mustCreateToken(t, s, 2, "laptop", "operator")

	who, err := s.Authenticate(ctx, tok.Token)
	want := ApiTokenUser{TokenID: tok.ID, TokenName: "laptop", UserID: 2, Username: "ops", Role: roles.Operator}
	if err != nil || who != want {
		t.Fatalf("Authenticate = %+v, %v, want %+v", who, err, want)
	}
	if list, _ := s.List(2); len(list) != 1 || list[0].LastUsedAt == nil {
		t.Errorf("last use not recorded: %+v", list)
	}

	exec := func(query string) {
		t.Helper()
		if _, err := repo.OperationalDB.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	for userRole, want := range map[string]roles.Role{"viewer": roles.Viewer, "admin": roles.Operator} {
		exec(`UPDATE users SET role = '` + userRole + `' WHERE id = 2`)
		if who, err := s.Authenticate(ctx, tok.Token); err != nil || who.Role != want {
			t.Errorf("user is %s: role = %q, %v, want %q", userRole, who.Role, err, want)
		}
	}

	refused := func(why, token string) {
		t.Helper()
		if _, err := s.Authenticate(ctx, token); !errors.Is(err, ErrBadApiToken) {
			t.Errorf("%s: err = %v, want ErrBadApiToken", why, err)
		}
	}
	refused("empty", "")
	refused("unknown", tok.Token+"x")
	exec(`UPDATE api_tokens SET expires_at = strftime('%s', 'now') - 1`)
	refused("expired", tok.Token)
}

func TestApiTokenRevoke(t *testing.T) {
	s, repo := newApiTokens(t)
	gone := func(why string, tok *dto.CreatedApiTokenDto) {
		t.Helper()
		if _, err := s.Authenticate(context.Background(), tok.Token); !errors.Is(err, ErrBadApiToken) {
			t.Errorf("%s: err = %v, want ErrBadApiToken", why, err)
		}
	}
	tok := mustCreateToken(t, s, 2, "laptop", "")
	if err := s.Revoke(1, tok.ID); !errors.Is(err, ErrApiTokenNotFound) {
		t.Errorf("revoke another user's: err = %v, want ErrApiTokenNotFound", err)
	}
	if err := s.Revoke(2, tok.ID); err != nil {
		t.Fatal(err)
	}
	gone("revoked", tok)

	users := NewUserManagementService(context.Background(), repo)
	admins := mustCreateToken(t, s, 1, "desk", "")
	tok = mustCreateToken(t, s, 2, "laptop", "")
	if err := users.ResetPassword(2, "longenough"); err != nil {
		t.Fatal(err)
	}
	gone("password reset", tok)
	tok = mustCreateToken(t, s, 2, "laptop", "")
	if err := users.Delete(1, 2); err != nil {
		t.Fatal(err)
	}
	gone("user removed", tok)
	if _, err := s.Authenticate(context.Background(), admins.Token); err != nil {
		t.Errorf("another user's token stopped working: %v", err)
	}
}
