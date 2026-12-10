package services

import (
	"context"
	"errors"
	"testing"

	"github.com/sanda0/vps_pilot/internal/db"
	"github.com/sanda0/vps_pilot/internal/dto"
	"github.com/sanda0/vps_pilot/internal/utils"
)

func newUserManagement(t *testing.T) UserManagementService {
	t.Helper()
	op, ts, err := db.InitializeDatabases(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { op.Close(); ts.Close() })
	return NewUserManagementService(context.Background(), db.NewRepo(op, ts))
}

func TestUserManagementCreate(t *testing.T) {
	s := newUserManagement(t)
	u, err := s.Create(dto.CreateUserRequest{Username: " ops ", Email: "ops@example.com", Password: "longenough", Role: "operator"})
	if err != nil {
		t.Fatal(err)
	}
	if u.Username != "ops" || u.Role != "operator" || u.CreatedAt == 0 {
		t.Fatalf("created %+v", u)
	}

	var invalid ErrInvalidUser
	for name, req := range map[string]dto.CreateUserRequest{
		"bad username": {Username: "a b", Email: "x@example.com", Password: "longenough", Role: "viewer"},
		"bad email":    {Username: "x", Email: "Ops <x@example.com>", Password: "longenough", Role: "viewer"},
		"short pass":   {Username: "x", Email: "x@example.com", Password: "short", Role: "viewer"},
		"bad role":     {Username: "x", Email: "x@example.com", Password: "longenough", Role: "root"},
	} {
		if _, err := s.Create(req); !errors.As(err, &invalid) {
			t.Errorf("%s: err = %v, want ErrInvalidUser", name, err)
		}
	}
	dup := dto.CreateUserRequest{Username: "ops", Email: "other@example.com", Password: "longenough", Role: "viewer"}
	if _, err := s.Create(dup); !errors.Is(err, ErrUserExists) {
		t.Errorf("duplicate username: err = %v, want ErrUserExists", err)
	}

	users, err := s.List()
	if err != nil || len(users) != 1 {
		t.Fatalf("List = %v, %v", users, err)
	}
	stored, _ := s.(*userManagementService).repo.Queries.FindUserById(context.Background(), u.ID)
	if utils.VerifyPassword("longenough", stored.PasswordHash) != nil {
		t.Error("password not stored as a bcrypt hash of the input")
	}
}

func TestUserManagementRoleAndDelete(t *testing.T) {
	s := newUserManagement(t)
	mk := func(name, role string) int64 {
		u, err := s.Create(dto.CreateUserRequest{Username: name, Email: name + "@example.com", Password: "longenough", Role: role})
		if err != nil {
			t.Fatal(err)
		}
		return u.ID
	}
	admin, viewer := mk("admin", "admin"), mk("viewer", "viewer")

	if u, err := s.UpdateRole(admin, viewer, "operator"); err != nil || u.Role != "operator" {
		t.Fatalf("UpdateRole = %+v, %v", u, err)
	}
	if _, err := s.UpdateRole(admin, admin, "viewer"); !errors.Is(err, ErrSelfChange) {
		t.Errorf("self demote: err = %v, want ErrSelfChange", err)
	}
	if err := s.Delete(admin, admin); !errors.Is(err, ErrSelfChange) {
		t.Errorf("self delete: err = %v, want ErrSelfChange", err)
	}
	if _, err := s.UpdateRole(admin, 99, "viewer"); !errors.Is(err, ErrUserNotFound) {
		t.Errorf("missing user: err = %v, want ErrUserNotFound", err)
	}
	if _, err := s.UpdateRole(admin, viewer, "root"); err != errInvalidRole {
		t.Errorf("bad role: err = %v", err)
	}

	// The routes only let admins in, so the last-admin guard is for races
	// (an admin demoted while acting); call the service as a non-admin.
	if _, err := s.UpdateRole(viewer, admin, "viewer"); !errors.Is(err, ErrLastAdmin) {
		t.Errorf("demote last admin: err = %v, want ErrLastAdmin", err)
	}
	if err := s.Delete(viewer, admin); !errors.Is(err, ErrLastAdmin) {
		t.Errorf("delete last admin: err = %v, want ErrLastAdmin", err)
	}

	second := mk("admin2", "admin")
	if _, err := s.UpdateRole(admin, second, "viewer"); err != nil {
		t.Errorf("demote one of two admins: %v", err)
	}
	if err := s.Delete(admin, viewer); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(admin, viewer); !errors.Is(err, ErrUserNotFound) {
		t.Errorf("delete twice: err = %v, want ErrUserNotFound", err)
	}
}
