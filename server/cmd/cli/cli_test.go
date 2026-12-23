package cli

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/sanda0/vps_pilot/internal/db"
)

func TestCreateSuperuser(t *testing.T) {
	operational, timeseries, err := db.InitializeDatabases(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { operational.Close(); timeseries.Close() })
	repo := db.NewRepo(operational, timeseries)
	stdin := os.Stdin
	t.Cleanup(func() { os.Stdin = stdin })

	for _, tc := range []struct{ in, want string }{
		{"ops@example.com\nshort\n", "password must be 8 to 72"},
		{"ops\nlongenough\n", "email must be a valid address"},
		{"ops@example.com\nlongenough\n", ""},
		{"ops@example.com\nlongenough\n", "already exists"},
	} {
		os.Stdin = pipe(t, tc.in)
		err := CreateSuperuser(context.Background(), repo)
		if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
			t.Errorf("%q: error %v, want %q", tc.in, err, tc.want)
		}
	}
	user, err := repo.Queries.FindUserByEmail(context.Background(), "ops@example.com")
	if err != nil || user.Role != "admin" {
		t.Errorf("user %+v, %v; want an admin", user, err)
	}
}
