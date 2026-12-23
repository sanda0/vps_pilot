package utils

import (
	"os"
	"path/filepath"
	"testing"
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
