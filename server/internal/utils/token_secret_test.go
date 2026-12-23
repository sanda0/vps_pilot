package utils

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/golang-jwt/jwt/v5"
)

func initSecret(t *testing.T, env, dir string) string {
	t.Helper()
	t.Setenv("TOKEN_SECRET", env)
	generatedTokenSecret = ""
	t.Cleanup(func() { generatedTokenSecret = "" })
	if err := InitTokenSecret(dir); err != nil {
		t.Fatal(err)
	}
	secret, err := tokenSecret()
	if err != nil {
		t.Fatal(err)
	}
	return string(secret)
}

func TestInitTokenSecretGeneratesAndKeeps(t *testing.T) {
	dir := t.TempDir()
	first := initSecret(t, "", dir)
	if len(first) != 64 {
		t.Fatalf("generated secret has %d characters, want 64", len(first))
	}
	info, err := os.Stat(filepath.Join(dir, tokenSecretFile))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Errorf("secret file mode %v, want 0600", info.Mode().Perm())
	}
	if again := initSecret(t, "", dir); again != first {
		t.Error("secret changed after a restart")
	}
	if other := initSecret(t, "", t.TempDir()); other == first {
		t.Error("two hubs got the same secret")
	}
	if files, _ := os.ReadDir(dir); len(files) != 1 {
		t.Errorf("%d files left in the data directory, want 1", len(files))
	}
}

func TestInitTokenSecretPrefersEnv(t *testing.T) {
	dir := t.TempDir()
	if got := initSecret(t, "my-own-secret", dir); got != "my-own-secret" {
		t.Errorf("got %q, want TOKEN_SECRET", got)
	}
	if files, _ := os.ReadDir(dir); len(files) != 0 {
		t.Error("wrote a secret although TOKEN_SECRET is set")
	}
}

func TestPublicSecretsAreNotUsed(t *testing.T) {
	for public := range publicTokenSecrets {
		initSecret(t, public, t.TempDir())
		forged := sign(t, jwt.SigningMethodHS256, jwt.MapClaims{"user_id": 1}, []byte(public))
		if TokenValid(contextWithToken(forged)) == nil {
			t.Errorf("accepted a session signed with %q", public)
		}
	}
}

func TestInitTokenSecretDamagedFile(t *testing.T) {
	t.Setenv("TOKEN_SECRET", "")
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, tokenSecretFile), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if InitTokenSecret(dir) == nil {
		t.Error("accepted an empty secret file")
	}
}

// Without a secret, nothing is signed and nothing is accepted, not even a
// token signed with an empty key.
func TestNoSecretFailsClosed(t *testing.T) {
	t.Setenv("TOKEN_SECRET", "")
	if _, err := GenerateToken(1, 0); err == nil {
		t.Error("signed a session without a secret")
	}
	forged := sign(t, jwt.SigningMethodHS256, jwt.MapClaims{"user_id": 1}, []byte(""))
	c := contextWithToken(forged)
	if TokenValid(c) == nil {
		t.Error("TokenValid accepted a session without a secret")
	}
	if _, _, err := ExtractTokenID(c); err == nil {
		t.Error("ExtractTokenID accepted a session without a secret")
	}
}
