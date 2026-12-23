package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"strings"

	"github.com/sanda0/vps_pilot/internal/db"
	"github.com/sanda0/vps_pilot/internal/dto"
	"github.com/sanda0/vps_pilot/internal/roles"
	"github.com/sanda0/vps_pilot/internal/utils"
)

var (
	ErrUserNotFound = errors.New("user not found")
	ErrUserExists   = errors.New("a user with this username or email already exists")
	ErrLastAdmin    = errors.New("the hub must keep at least one admin")
	ErrSelfChange   = errors.New("you can't change your own role or remove yourself; ask another admin")
)

// ErrInvalidUser wraps a validation message for a user field.
type ErrInvalidUser struct{ Msg string }

func (e ErrInvalidUser) Error() string { return e.Msg }

const (
	minPasswordLen = 8
	maxPasswordLen = 72 // bcrypt ignores bytes past 72
)

var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

// UserManagementService lets admins list, add, change and remove dashboard
// users. The routes are admin-only; actorID is the admin making the change.
type UserManagementService interface {
	List() ([]dto.UserDto, error)
	Create(req dto.CreateUserRequest) (*dto.UserDto, error)
	UpdateRole(actorID, id int64, role string) (*dto.UserDto, error)
	Delete(actorID, id int64) error
	ResetPassword(id int64, password string) error
}

type userManagementService struct {
	ctx  context.Context
	repo *db.Repo
}

func NewUserManagementService(ctx context.Context, repo *db.Repo) UserManagementService {
	return &userManagementService{ctx: ctx, repo: repo}
}

func toUserDto(u db.User) dto.UserDto {
	return dto.UserDto{ID: u.ID, Username: u.Username, Email: u.Email, Role: u.Role, CreatedAt: u.CreatedAt.Int64}
}

func (s *userManagementService) List() ([]dto.UserDto, error) {
	users, err := s.repo.Queries.ListUsers(s.ctx)
	if err != nil {
		return nil, err
	}
	out := make([]dto.UserDto, 0, len(users))
	for _, u := range users {
		out = append(out, toUserDto(u))
	}
	return out, nil
}

func (s *userManagementService) Create(req dto.CreateUserRequest) (*dto.UserDto, error) {
	username := strings.TrimSpace(req.Username)
	email := strings.TrimSpace(req.Email)
	if !usernamePattern.MatchString(username) {
		return nil, ErrInvalidUser{"username must be 1 to 64 letters, digits, dots, dashes or underscores"}
	}
	if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email {
		return nil, ErrInvalidUser{"email must be a valid address, e.g. ops@example.com"}
	}
	if err := checkPassword(req.Password); err != nil {
		return nil, err
	}
	if !roles.Role(req.Role).Valid() {
		return nil, errInvalidRole
	}
	hash, err := utils.HashString(req.Password)
	if err != nil {
		return nil, err
	}
	u, err := s.repo.Queries.CreateUser(s.ctx, db.CreateUserParams{
		Username: username, Email: email, PasswordHash: string(hash), Role: req.Role,
	})
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return nil, ErrUserExists
		}
		return nil, err
	}
	d := toUserDto(u)
	return &d, nil
}

var errInvalidRole = ErrInvalidUser{"role must be admin, operator or viewer"}

func checkPassword(p string) error {
	if len(p) < minPasswordLen || len(p) > maxPasswordLen {
		return ErrInvalidUser{fmt.Sprintf("password must be %d to %d characters", minPasswordLen, maxPasswordLen)}
	}
	return nil
}

func (s *userManagementService) find(id int64) (db.User, error) {
	u, err := s.repo.Queries.FindUserById(s.ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return u, ErrUserNotFound
	}
	return u, err
}

func (s *userManagementService) UpdateRole(actorID, id int64, role string) (*dto.UserDto, error) {
	if !roles.Role(role).Valid() {
		return nil, errInvalidRole
	}
	if actorID == id {
		return nil, ErrSelfChange
	}
	if _, err := s.find(id); err != nil {
		return nil, err
	}
	n, err := s.repo.Queries.UpdateUserRole(s.ctx, db.UpdateUserRoleParams{Role: role, ID: id})
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, ErrLastAdmin
	}
	u, err := s.find(id)
	if err != nil {
		return nil, err
	}
	d := toUserDto(u)
	return &d, nil
}

func (s *userManagementService) Delete(actorID, id int64) error {
	if actorID == id {
		return ErrSelfChange
	}
	if _, err := s.find(id); err != nil {
		return err
	}
	n, err := s.repo.Queries.DeleteUser(s.ctx, id)
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrLastAdmin
	}
	return nil
}

// ResetPassword sets a new password, ends every session the user has and
// deletes their API tokens, so a reset also locks out anyone holding a stolen
// session or a token made with one.
func (s *userManagementService) ResetPassword(id int64, password string) error {
	if err := checkPassword(password); err != nil {
		return err
	}
	hash, err := utils.HashString(password)
	if err != nil {
		return err
	}
	tx, err := s.repo.OperationalDB.BeginTx(s.ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	q := s.repo.Queries.WithTx(tx)
	n, err := q.UpdateUserPassword(s.ctx, db.UpdateUserPasswordParams{PasswordHash: string(hash), ID: id})
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrUserNotFound
	}
	if _, err := q.DeleteApiTokensByUser(s.ctx, id); err != nil {
		return err
	}
	return tx.Commit()
}
