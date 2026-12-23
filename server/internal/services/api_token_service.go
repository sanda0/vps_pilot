package services

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/sanda0/vps_pilot/internal/agentauth"
	"github.com/sanda0/vps_pilot/internal/db"
	"github.com/sanda0/vps_pilot/internal/dto"
	"github.com/sanda0/vps_pilot/internal/roles"
)

var (
	ErrApiTokenNotFound = errors.New("API token not found")
	ErrApiTokenExists   = errors.New("you already have an API token with this name")
	// ErrBadApiToken doesn't say whether the token is unknown, revoked or
	// expired.
	ErrBadApiToken = errors.New("invalid API token")
)

// ErrInvalidApiToken wraps a validation message for a new token's field.
type ErrInvalidApiToken struct{ Msg string }

func (e ErrInvalidApiToken) Error() string { return e.Msg }

const (
	apiTokenPrefix      = "vpspat_"
	defaultApiTokenDays = 90
	maxApiTokenDays     = 365
	maxApiTokenName     = 64
	// apiTokenTouchEvery limits how often a token's last use is written.
	apiTokenTouchEvery = 60 // seconds
)

// ApiTokenUser is who a valid token acts as.
type ApiTokenUser struct {
	TokenID   int64
	TokenName string
	UserID    int64
	Username  string
	// Role is the lower of the token's role and the user's current one.
	Role roles.Role
}

// ApiTokenService manages the tokens MCP clients sign in with; see
// docs/MCP.md. Users see and revoke only their own.
type ApiTokenService interface {
	List(userID int64) ([]dto.ApiTokenDto, error)
	Create(userID int64, req dto.CreateApiTokenRequest) (*dto.CreatedApiTokenDto, error)
	Revoke(userID, id int64) error
	// Authenticate returns ErrBadApiToken unless token is valid now.
	Authenticate(ctx context.Context, token string) (ApiTokenUser, error)
}

type apiTokenService struct {
	ctx  context.Context
	repo *db.Repo
}

func NewApiTokenService(ctx context.Context, repo *db.Repo) ApiTokenService {
	return &apiTokenService{ctx: ctx, repo: repo}
}

func toApiTokenDto(t db.ApiToken) dto.ApiTokenDto {
	out := dto.ApiTokenDto{ID: t.ID, Name: t.Name, Role: t.Role, CreatedAt: t.CreatedAt}
	if t.ExpiresAt.Valid {
		out.ExpiresAt = &t.ExpiresAt.Int64
	}
	if t.LastUsedAt.Valid {
		out.LastUsedAt = &t.LastUsedAt.Int64
	}
	return out
}

func (s *apiTokenService) List(userID int64) ([]dto.ApiTokenDto, error) {
	tokens, err := s.repo.Queries.ListApiTokensByUser(s.ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.ApiTokenDto, 0, len(tokens))
	for _, t := range tokens {
		out = append(out, toApiTokenDto(t))
	}
	return out, nil
}

// checkApiToken validates req and returns its name, role and expiry.
func checkApiToken(req dto.CreateApiTokenRequest) (name string, role roles.Role, expires sql.NullInt64, err error) {
	name = strings.TrimSpace(req.Name)
	if name == "" || utf8.RuneCountInString(name) > maxApiTokenName || strings.ContainsFunc(name, unicode.IsControl) {
		return "", "", expires, ErrInvalidApiToken{fmt.Sprintf("name must be 1 to %d characters", maxApiTokenName)}
	}
	role = roles.Role(req.Role)
	if role == "" {
		role = roles.Viewer
	}
	if !role.Valid() {
		return "", "", expires, ErrInvalidApiToken{"role must be admin, operator or viewer"}
	}
	days := defaultApiTokenDays
	if req.ExpiresInDays != nil {
		days = *req.ExpiresInDays
	}
	if days < 0 || days > maxApiTokenDays {
		return "", "", expires, ErrInvalidApiToken{fmt.Sprintf("expiry must be 1 to %d days, or 0 for never", maxApiTokenDays)}
	}
	if days > 0 {
		expires = sql.NullInt64{Int64: time.Now().AddDate(0, 0, days).Unix(), Valid: true}
	}
	return name, role, expires, nil
}

func (s *apiTokenService) Create(userID int64, req dto.CreateApiTokenRequest) (*dto.CreatedApiTokenDto, error) {
	name, role, expires, err := checkApiToken(req)
	if err != nil {
		return nil, err
	}
	user, err := s.repo.Queries.FindUserById(s.ctx, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	if !roles.Role(user.Role).Allows(role) {
		return nil, ErrInvalidApiToken{"a token's role can't be higher than your own"}
	}
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return nil, err
	}
	token := apiTokenPrefix + base64.RawURLEncoding.EncodeToString(secret)
	t, err := s.repo.Queries.CreateApiToken(s.ctx, db.CreateApiTokenParams{
		UserID: userID, Name: name, TokenHash: agentauth.Hash(token), Role: string(role), ExpiresAt: expires,
	})
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return nil, ErrApiTokenExists
		}
		return nil, err
	}
	return &dto.CreatedApiTokenDto{ApiTokenDto: toApiTokenDto(t), Token: token}, nil
}

func (s *apiTokenService) Revoke(userID, id int64) error {
	n, err := s.repo.Queries.DeleteApiToken(s.ctx, db.DeleteApiTokenParams{ID: id, UserID: userID})
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrApiTokenNotFound
	}
	return nil
}

func (s *apiTokenService) Authenticate(ctx context.Context, token string) (ApiTokenUser, error) {
	if !strings.HasPrefix(token, apiTokenPrefix) {
		return ApiTokenUser{}, ErrBadApiToken
	}
	t, err := s.repo.Queries.GetValidApiToken(ctx, agentauth.Hash(token))
	if errors.Is(err, sql.ErrNoRows) {
		return ApiTokenUser{}, ErrBadApiToken
	}
	if err != nil {
		return ApiTokenUser{}, err
	}
	if time.Now().Unix()-t.LastUsedAt.Int64 >= apiTokenTouchEvery {
		if err := s.repo.Queries.TouchApiToken(ctx, t.ID); err != nil {
			log.Printf("record API token use: %v", err)
		}
	}
	return ApiTokenUser{
		TokenID: t.ID, TokenName: t.Name, UserID: t.UserID, Username: t.Username,
		Role: roles.Lowest(roles.Role(t.Role), roles.Role(t.UserRole)),
	}, nil
}
