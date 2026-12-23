package app

import (
	"bytes"
	"log"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/sanda0/vps_pilot/internal/utils"
)

// WarnTokenConfig runs once at hub startup and reports each fallback once.
func TestWarnTokenConfigLogsFallbacks(t *testing.T) {
	t.Setenv("TOKEN_LIFESPAN", "soon")
	t.Setenv("TOKEN_SECRET", "")
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(prev) })

	utils.WarnTokenConfig()
	out := buf.String()
	for _, want := range []string{
		"Invalid TOKEN_LIFESPAN value 'soon', using default 60 minutes",
		"TOKEN_SECRET not set, using default",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("startup log %q missing %q", out, want)
		}
	}
}

func TestWarnTokenConfigSilentWhenSet(t *testing.T) {
	t.Setenv("TOKEN_LIFESPAN", "120")
	t.Setenv("TOKEN_SECRET", "s3cret")
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(prev) })

	utils.WarnTokenConfig()
	if buf.Len() > 0 {
		t.Errorf("WarnTokenConfig logged with valid config: %q", buf.String())
	}
}

// Unknown pages get the dashboard, but not paths whose clients expect JSON.
func TestUnknownPaths(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	serveEmbeddedFiles(r)
	for path, wantJSON404 := range map[string]bool{
		"/nodes/1": false, // a 500 where the UI isn't built, as in CI
		"/.well-known/oauth-protected-resource/mcp": true,
		"/.well-known/oauth-authorization-server":   true,
		"/api/v1/nope": true,
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		got := w.Code == 404 && strings.HasPrefix(w.Header().Get("Content-Type"), "application/json")
		if got != wantJSON404 {
			t.Errorf("GET %s = %d %s, want a JSON 404: %v", path, w.Code, w.Header().Get("Content-Type"), wantJSON404)
		}
	}
}
