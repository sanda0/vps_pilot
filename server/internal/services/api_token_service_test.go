package services

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/sanda0/vps_pilot/internal/db"
	"github.com/sanda0/vps_pilot/internal/dto"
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
