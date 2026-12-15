package handlers

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/sanda0/vps_pilot/internal/dto"
	"github.com/sanda0/vps_pilot/internal/services"
	"golang.org/x/crypto/bcrypt"
)

func TestLogoutClearsSessionCookie(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/auth/logout", NewAuthHandler(nil).Logout)

	for name, cookieHeader := range map[string]string{
		"without a session cookie": "",
		"with a session cookie":    "__tkn__=stale-token; theme=dark",
	} {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/auth/logout", nil)
			if cookieHeader != "" {
				req.Header.Set("Cookie", cookieHeader)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != 200 {
				t.Fatalf("status = %d, want 200 (body %s)", w.Code, w.Body.String())
			}
			if !strings.Contains(w.Body.String(), "logged out") {
				t.Fatalf("body = %s, want it to mention logged out", w.Body.String())
			}

			var cleared bool
			for _, c := range w.Result().Cookies() {
				if c.Name != "__tkn__" {
					continue
				}
				cleared = true
				if c.Value != "" {
					t.Fatalf("__tkn__ = %q, want it emptied", c.Value)
				}
				if !c.HttpOnly {
					t.Fatal("__tkn__ must stay HttpOnly")
				}
				if c.Path != "/" {
					t.Fatalf("__tkn__ path = %q, want /", c.Path)
				}
				if c.MaxAge > 0 {
					t.Fatalf("__tkn__ MaxAge = %d, want an immediate clear", c.MaxAge)
				}
			}
			if !cleared {
				t.Fatalf("response did not set __tkn__: %v", w.Result().Header.Get("Set-Cookie"))
			}
		})
	}
}

type failingLoginService struct {
	services.UserService
	err error
}

func (s failingLoginService) Login(dto.UserLoginDto) (*dto.UserLoginResponseDto, error) {
	return nil, s.err
}

func TestLoginRejectsInvalidCredentialsUniformly(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for name, serviceError := range map[string]error{
		"unknown email":  sql.ErrNoRows,
		"wrong password": bcrypt.ErrMismatchedHashAndPassword,
	} {
		t.Run(name, func(t *testing.T) {
			router := gin.New()
			router.POST("/auth/login", NewAuthHandler(failingLoginService{err: serviceError}).Login)
			request := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(`{"email":"test@example.org","password":"test-password"}`))
			request.Header.Set("Content-Type", "application/json")
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			if response.Code != http.StatusUnauthorized || response.Body.String() != `{"error":"Invalid email or password"}` {
				t.Fatalf("got status %d with body %s, want uniform unauthorized response", response.Code, response.Body)
			}
			cookies := response.Result().Cookies()
			if len(cookies) != 1 || cookies[0].Name != "__tkn__" || cookies[0].Value != "" || !cookies[0].HttpOnly {
				t.Fatalf("expected a cleared session cookie, got %v", cookies)
			}
		})
	}
}
