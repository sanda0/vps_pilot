package services

import (
	"context"
	"database/sql"
	"errors"
	"net/mail"
	"net/url"
	"strings"
	"time"

	"github.com/sanda0/vps_pilot/internal/db"
	"github.com/sanda0/vps_pilot/internal/dto"
	"github.com/sanda0/vps_pilot/internal/tcpserver"
)

var (
	ErrDestinationNotFound = errors.New("notification destination not found")
	ErrDestinationExists   = errors.New("this destination is already in the list")
)

// ErrInvalidDestination wraps a validation message for a destination.
type ErrInvalidDestination struct{ Msg string }

func (e ErrInvalidDestination) Error() string { return e.Msg }

// ErrTestFailed is a test message the destination didn't accept.
type ErrTestFailed struct{ Err error }

func (e ErrTestFailed) Error() string { return "test message not sent: " + e.Err.Error() }
func (e ErrTestFailed) Unwrap() error { return e.Err }

// NotificationSender delivers messages (implemented by tcpserver.Notifier).
type NotificationSender interface {
	Send(kind, target string, msg tcpserver.AlertMsg) error
	EmailConfigured() bool
}

// NotificationService manages where alerts are sent. The routes are
// admin-only.
type NotificationService interface {
	List() (dto.NotificationListDto, error)
	Create(req dto.CreateNotificationRequest) (*dto.NotificationDestinationDto, error)
	Update(id int64, req dto.UpdateNotificationRequest) (*dto.NotificationDestinationDto, error)
	Delete(id int64) error
	// Test sends a test message, whether or not the destination is enabled.
	Test(id int64) error
}

type notificationService struct {
	ctx    context.Context
	repo   *db.Repo
	sender NotificationSender
}

func NewNotificationService(ctx context.Context, repo *db.Repo, sender NotificationSender) NotificationService {
	return &notificationService{ctx: ctx, repo: repo, sender: sender}
}

func toDestinationDto(d db.NotificationDestination) dto.NotificationDestinationDto {
	return dto.NotificationDestinationDto{ID: d.ID, Kind: d.Kind, Target: d.Target, Enabled: d.Enabled != 0, CreatedAt: d.CreatedAt}
}

func (s *notificationService) List() (dto.NotificationListDto, error) {
	rows, err := s.repo.Queries.ListNotificationDestinations(s.ctx)
	if err != nil {
		return dto.NotificationListDto{}, err
	}
	out := dto.NotificationListDto{Data: make([]dto.NotificationDestinationDto, 0, len(rows)), EmailConfigured: s.sender.EmailConfigured()}
	for _, r := range rows {
		out.Data = append(out.Data, toDestinationDto(r))
	}
	return out, nil
}

// checkTarget trims target and checks it suits kind.
func checkTarget(kind, target string) (string, error) {
	target = strings.TrimSpace(target)
	switch kind {
	case tcpserver.KindEmail:
		if addr, err := mail.ParseAddress(target); err != nil || addr.Address != target {
			return "", ErrInvalidDestination{"email must be a valid address, e.g. ops@example.com"}
		}
	case tcpserver.KindDiscord, tcpserver.KindSlack:
		u, err := url.Parse(target)
		if err != nil || u.Scheme != "https" || u.Host == "" || len(target) > 2048 {
			return "", ErrInvalidDestination{"webhook must be an https:// URL"}
		}
	default:
		return "", ErrInvalidDestination{"kind must be email, discord or slack"}
	}
	return target, nil
}

var boolInt = map[bool]int64{false: 0, true: 1}

func destinationError(err error) error {
	if err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed") {
		return ErrDestinationExists
	}
	if errors.Is(err, sql.ErrNoRows) {
		return ErrDestinationNotFound
	}
	return err
}

func (s *notificationService) Create(req dto.CreateNotificationRequest) (*dto.NotificationDestinationDto, error) {
	target, err := checkTarget(req.Kind, req.Target)
	if err != nil {
		return nil, err
	}
	enabled := req.Enabled == nil || *req.Enabled
	d, err := s.repo.Queries.CreateNotificationDestination(s.ctx, db.CreateNotificationDestinationParams{
		Kind: req.Kind, Target: target, Enabled: boolInt[enabled],
	})
	if err != nil {
		return nil, destinationError(err)
	}
	out := toDestinationDto(d)
	return &out, nil
}

func (s *notificationService) Update(id int64, req dto.UpdateNotificationRequest) (*dto.NotificationDestinationDto, error) {
	cur, err := s.repo.Queries.GetNotificationDestination(s.ctx, id)
	if err != nil {
		return nil, destinationError(err)
	}
	params := db.UpdateNotificationDestinationParams{ID: id, Target: cur.Target, Enabled: cur.Enabled}
	if req.Target != nil {
		if params.Target, err = checkTarget(cur.Kind, *req.Target); err != nil {
			return nil, err
		}
	}
	if req.Enabled != nil {
		params.Enabled = boolInt[*req.Enabled]
	}
	d, err := s.repo.Queries.UpdateNotificationDestination(s.ctx, params)
	if err != nil {
		return nil, destinationError(err)
	}
	out := toDestinationDto(d)
	return &out, nil
}

func (s *notificationService) Delete(id int64) error {
	n, err := s.repo.Queries.DeleteNotificationDestination(s.ctx, id)
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrDestinationNotFound
	}
	return nil
}

func (s *notificationService) Test(id int64) error {
	d, err := s.repo.Queries.GetNotificationDestination(s.ctx, id)
	if err != nil {
		return destinationError(err)
	}
	msg := tcpserver.AlertMsg{NodeName: "VPS Pilot hub", NodeIp: "-", Metric: "test", Threshold: "-",
		CurrentValue: "This is a test from Settings → Notifications. No action needed.", Timestamp: time.Now(), Test: true}
	if err := s.sender.Send(d.Kind, d.Target, msg); err != nil {
		return ErrTestFailed{err}
	}
	return nil
}
