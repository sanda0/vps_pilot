package services

import (
	"context"
	"errors"
	"testing"

	"github.com/sanda0/vps_pilot/internal/db"
	"github.com/sanda0/vps_pilot/internal/dto"
	"github.com/sanda0/vps_pilot/internal/tcpserver"
)

type fakeSender struct {
	sent  []string
	err   error
	email bool
}

func (f *fakeSender) Send(kind, target string, msg tcpserver.AlertMsg) error {
	if !msg.Test {
		return errors.New("not a test message")
	}
	f.sent = append(f.sent, kind+" "+target)
	return f.err
}

func (f *fakeSender) EmailConfigured() bool { return f.email }

func newNotifications(t *testing.T) (NotificationService, *fakeSender) {
	t.Helper()
	op, ts, err := db.InitializeDatabases(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { op.Close(); ts.Close() })
	f := &fakeSender{email: true}
	return NewNotificationService(context.Background(), db.NewRepo(op, ts), f), f
}

func TestNotificationCreateAndUpdate(t *testing.T) {
	s, _ := newNotifications(t)
	off := false
	d, err := s.Create(dto.CreateNotificationRequest{Kind: "email", Target: " ops@example.com ", Enabled: &off})
	if err != nil {
		t.Fatal(err)
	}
	if d.Target != "ops@example.com" || d.Enabled || d.CreatedAt == 0 {
		t.Fatalf("created %+v", d)
	}
	hook, err := s.Create(dto.CreateNotificationRequest{Kind: "discord", Target: "https://discord.com/api/webhooks/1/x"})
	if err != nil || !hook.Enabled {
		t.Fatalf("Create discord = %+v, %v; want enabled by default", hook, err)
	}

	var invalid ErrInvalidDestination
	for name, req := range map[string]dto.CreateNotificationRequest{
		"bad kind":      {Kind: "sms", Target: "+1"},
		"named address": {Kind: "email", Target: "Ops <ops@example.com>"},
		"http webhook":  {Kind: "slack", Target: "http://hooks.slack.com/x"},
		"no host":       {Kind: "slack", Target: "https://"},
		"email as hook": {Kind: "discord", Target: "ops@example.com"},
		"empty target":  {Kind: "email", Target: ""},
	} {
		if _, err := s.Create(req); !errors.As(err, &invalid) {
			t.Errorf("%s: err = %v, want ErrInvalidDestination", name, err)
		}
	}
	if _, err := s.Create(dto.CreateNotificationRequest{Kind: "email", Target: "ops@example.com"}); !errors.Is(err, ErrDestinationExists) {
		t.Errorf("duplicate: err = %v, want ErrDestinationExists", err)
	}

	// Only the fields sent change; the target is checked against the kind.
	on := true
	if u, err := s.Update(d.ID, dto.UpdateNotificationRequest{Enabled: &on}); err != nil || !u.Enabled || u.Target != "ops@example.com" {
		t.Fatalf("Update enabled = %+v, %v", u, err)
	}
	bad := "https://example.com/hook"
	if _, err := s.Update(d.ID, dto.UpdateNotificationRequest{Target: &bad}); !errors.As(err, &invalid) {
		t.Errorf("email target set to a URL: err = %v, want ErrInvalidDestination", err)
	}
	if _, err := s.Update(99, dto.UpdateNotificationRequest{Enabled: &on}); !errors.Is(err, ErrDestinationNotFound) {
		t.Errorf("Update unknown: err = %v, want ErrDestinationNotFound", err)
	}

	list, err := s.List()
	if err != nil || len(list.Data) != 2 || !list.EmailConfigured {
		t.Fatalf("List = %+v, %v", list, err)
	}
	if err := s.Delete(d.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(d.ID); !errors.Is(err, ErrDestinationNotFound) {
		t.Errorf("second Delete: err = %v, want ErrDestinationNotFound", err)
	}
}

func TestNotificationTest(t *testing.T) {
	s, f := newNotifications(t)
	off := false
	d, err := s.Create(dto.CreateNotificationRequest{Kind: "slack", Target: "https://hooks.slack.com/x", Enabled: &off})
	if err != nil {
		t.Fatal(err)
	}
	// A disabled destination can still be tested before it is turned on.
	if err := s.Test(d.ID); err != nil || len(f.sent) != 1 || f.sent[0] != "slack https://hooks.slack.com/x" {
		t.Fatalf("Test = %v, sent %v", err, f.sent)
	}
	f.err = errors.New("status code: 404")
	var failed ErrTestFailed
	if err := s.Test(d.ID); !errors.As(err, &failed) {
		t.Errorf("Test with a failing sender: err = %v, want ErrTestFailed", err)
	}
	if err := s.Test(99); !errors.Is(err, ErrDestinationNotFound) {
		t.Errorf("Test unknown: err = %v, want ErrDestinationNotFound", err)
	}
}
