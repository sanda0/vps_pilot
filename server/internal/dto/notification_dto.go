package dto

// NotificationDestinationDto is a place alerts are sent: an email address,
// or a Discord or Slack webhook URL.
type NotificationDestinationDto struct {
	ID        int64  `json:"id"`
	Kind      string `json:"kind"`
	Target    string `json:"target"`
	Enabled   bool   `json:"enabled"`
	CreatedAt int64  `json:"created_at"`
}

// NotificationListDto is GET /notifications. EmailConfigured is false when
// the hub's MAIL_* settings are missing, so email destinations can't send.
type NotificationListDto struct {
	Data            []NotificationDestinationDto `json:"data"`
	EmailConfigured bool                         `json:"email_configured"`
}

type CreateNotificationRequest struct {
	Kind    string `json:"kind"`
	Target  string `json:"target"`
	Enabled *bool  `json:"enabled"` // default true
}

// UpdateNotificationRequest changes only the fields it sets.
type UpdateNotificationRequest struct {
	Target  *string `json:"target"`
	Enabled *bool   `json:"enabled"`
}
