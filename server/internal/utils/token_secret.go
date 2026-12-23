package utils

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

// tokenSecretFile holds the generated secret, in the data directory.
const tokenSecretFile = "token-secret"

// publicTokenSecrets were the hub's built-in default and the examples in its
// docs. Anyone can look them up, so they count as unset.
var publicTokenSecrets = map[string]bool{
	"default-secret-change-in-production":       true,
	"change-me-to-a-random-string-32-chars-min": true,
	"your-secret-key-min-32-chars":              true,
}

// generatedTokenSecret signs sessions when TOKEN_SECRET is unset. It is set
// once, by InitTokenSecret, before the hub serves requests.
var generatedTokenSecret string

func envTokenSecret() string {
	if s := os.Getenv("TOKEN_SECRET"); !publicTokenSecrets[s] {
		return s
	}
	return ""
}

// InitTokenSecret makes sure there is a private secret to sign sessions with:
// TOKEN_SECRET, or else a random one kept in dir so that logins survive a
// restart.
func InitTokenSecret(dir string) error {
	if envTokenSecret() != "" {
		return nil
	}
	if os.Getenv("TOKEN_SECRET") != "" {
		log.Println("Warning: TOKEN_SECRET is a published example value, ignoring it")
	}
	path := filepath.Join(dir, tokenSecretFile)
	secret, err := loadOrCreateTokenSecret(path)
	if err != nil {
		return fmt.Errorf("token secret: %w", err)
	}
	generatedTokenSecret = secret
	log.Printf("TOKEN_SECRET not set, using the generated one in %s\n", path)
	return nil
}

func loadOrCreateTokenSecret(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err == nil {
		secret := strings.TrimSpace(string(b))
		if len(secret) < 32 {
			return "", fmt.Errorf("%s is damaged; delete it to get a new one, which signs everyone out", path)
		}
		return secret, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}

	random := make([]byte, 32)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}
	secret := hex.EncodeToString(random)
	// Rename into place, so a crash can't leave half a secret behind.
	// CreateTemp makes the file readable by its owner only.
	tmp, err := os.CreateTemp(filepath.Dir(path), tokenSecretFile+"-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.WriteString(secret + "\n")
	if err := errors.Join(err, tmp.Sync(), tmp.Close()); err != nil {
		return "", err
	}
	return secret, os.Rename(tmp.Name(), path)
}

// tokenSecret returns the key sessions are signed with. It fails rather than
// fall back to a guessable key.
func tokenSecret() ([]byte, error) {
	if s := envTokenSecret(); s != "" {
		return []byte(s), nil
	}
	if generatedTokenSecret == "" {
		return nil, errors.New("no token secret: InitTokenSecret was not called")
	}
	return []byte(generatedTokenSecret), nil
}
