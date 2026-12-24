package tcpserver

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testAlert() AlertMsg {
	return AlertMsg{
		NodeName:     "web-01",
		NodeIp:       "203.0.113.10",
		Metric:       "cpu",
		Threshold:    "90%",
		CurrentValue: "98%",
		Timestamp:    time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
	}
}

func TestSendDiscordAlertPostsJSON(t *testing.T) {
	var method, contentType, body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method = r.Method
		contentType = r.Header.Get("Content-Type")
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read request body: %v", err)
		}
		body = string(raw)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	alert := testAlert()
	if err := SendDiscordAlert(srv.URL, alert); err != nil {
		t.Fatalf("SendDiscordAlert() error = %v", err)
	}

	if method != http.MethodPost {
		t.Errorf("method = %q, want %s", method, http.MethodPost)
	}
	if !strings.HasPrefix(contentType, "application/json") {
		t.Errorf("Content-Type = %q, want application/json", contentType)
	}

	var payload map[string]string
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		t.Fatalf("request body is not a JSON object: %v", err)
	}
	content, ok := payload["content"]
	if !ok {
		t.Fatalf("payload has no content field: %s", body)
	}
	for _, want := range []string{alert.NodeName, alert.Metric, alert.CurrentValue} {
		if !strings.Contains(content, want) {
			t.Errorf("content %q does not mention %q", content, want)
		}
	}
}

func TestSendSlackAlertPostsJSON(t *testing.T) {
	var method, contentType, body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method = r.Method
		contentType = r.Header.Get("Content-Type")
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read request body: %v", err)
		}
		body = string(raw)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	alert := testAlert()
	if err := SendSlackAlert(srv.URL, alert); err != nil {
		t.Fatalf("SendSlackAlert() error = %v", err)
	}

	if method != http.MethodPost {
		t.Errorf("method = %q, want %s", method, http.MethodPost)
	}
	if !strings.HasPrefix(contentType, "application/json") {
		t.Errorf("Content-Type = %q, want application/json", contentType)
	}

	var payload map[string]any
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		t.Fatalf("request body is not a JSON object: %v", err)
	}
	text, ok := payload["text"].(string)
	if !ok {
		t.Fatalf("payload has no text field: %s", body)
	}
	for _, want := range []string{alert.NodeName, alert.Metric, alert.CurrentValue} {
		if !strings.Contains(text, want) {
			t.Errorf("text %q does not mention %q", text, want)
		}
	}
	if _, ok := payload["attachments"]; !ok {
		t.Errorf("payload has no attachments field: %s", body)
	}
}

func TestAlertSendersReturnErrorOnNon2xx(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	senders := []struct {
		name string
		send func(string, AlertMsg) error
	}{
		{"discord", SendDiscordAlert},
		{"slack", SendSlackAlert},
	}
	for _, sender := range senders {
		t.Run(sender.name, func(t *testing.T) {
			err := sender.send(srv.URL, testAlert())
			if err == nil {
				t.Fatal("want error for 500 response, got nil")
			}
			if !strings.Contains(err.Error(), "500") {
				t.Errorf("error = %v, want the status code in the message", err)
			}
		})
	}
}

func TestAlertSendersTimeOut(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
	}))
	defer srv.Close()

	previousTimeout := alertWebhookTimeout
	alertWebhookTimeout = 20 * time.Millisecond
	defer func() { alertWebhookTimeout = previousTimeout }()

	senders := []struct {
		name string
		send func(string, AlertMsg) error
	}{
		{"discord", SendDiscordAlert},
		{"slack", SendSlackAlert},
	}
	for _, sender := range senders {
		t.Run(sender.name, func(t *testing.T) {
			start := time.Now()
			err := sender.send(srv.URL, testAlert())
			elapsed := time.Since(start)

			if err == nil {
				t.Fatal("want a timeout error, got nil")
			}
			if elapsed >= 200*time.Millisecond {
				t.Errorf("call took %v, want it bounded by the %v client timeout", elapsed, alertWebhookTimeout)
			}
		})
	}
}

func TestResolvedAlertsSayRecovered(t *testing.T) {
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		body = string(raw)
	}))
	defer srv.Close()

	alert := testAlert()
	for _, resolved := range []bool{false, true} {
		alert.Resolved = resolved
		if err := SendDiscordAlert(srv.URL, alert); err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(body, "RECOVERED"); got != resolved || strings.Contains(body, "ALERT") == resolved {
			t.Errorf("Discord resolved=%v: %s", resolved, body)
		}
		if err := SendSlackAlert(srv.URL, alert); err != nil {
			t.Fatal(err)
		}
		color := map[bool]string{false: `"color":"danger"`, true: `"color":"good"`}[resolved]
		if strings.Contains(body, "RECOVERED") != resolved || !strings.Contains(body, color) {
			t.Errorf("Slack resolved=%v: %s", resolved, body)
		}
	}
}

func TestNotifierSendsByKind(t *testing.T) {
	var bodies []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		bodies = append(bodies, string(raw))
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	msg := testAlert()
	msg.Test = true
	for _, kind := range []string{KindDiscord, KindSlack} {
		if err := (Notifier{}).Send(kind, srv.URL, msg); err != nil {
			t.Fatalf("Send(%s) error = %v", kind, err)
		}
	}
	if len(bodies) != 2 || !strings.Contains(bodies[0], `"content"`) || !strings.Contains(bodies[1], `"attachments"`) {
		t.Fatalf("bodies = %q, want one Discord then one Slack payload", bodies)
	}
	if !strings.Contains(bodies[0], "TEST") || !strings.Contains(bodies[1], "TEST") {
		t.Errorf("test message without a TEST heading: %q", bodies)
	}
	if err := (Notifier{}).Send("sms", "+1", msg); err == nil {
		t.Error("Send(sms) succeeded, want an unknown kind error")
	}
}

func TestEmailConfigured(t *testing.T) {
	for _, k := range []string{"MAIL_HOST", "MAIL_PORT", "MAIL_USERNAME", "MAIL_PASSWORD", "MAIL_FROM_ADDRESS"} {
		t.Setenv(k, "")
	}
	if (Notifier{}).EmailConfigured() {
		t.Error("EmailConfigured() = true with no MAIL_* settings")
	}
	if err := (Notifier{}).Send(KindEmail, "ops@example.com", testAlert()); err == nil || !strings.Contains(err.Error(), "MAIL_HOST") {
		t.Errorf("Send(email) error = %v, want one naming the missing settings", err)
	}
	t.Setenv("MAIL_HOST", "smtp.example.com")
	t.Setenv("MAIL_PORT", "587")
	t.Setenv("MAIL_USERNAME", "u")
	t.Setenv("MAIL_PASSWORD", "p")
	t.Setenv("MAIL_FROM_ADDRESS", "hub@example.com")
	if !(Notifier{}).EmailConfigured() {
		t.Error("EmailConfigured() = false with every MAIL_* setting")
	}
	t.Setenv("MAIL_PORT", "smtp")
	if (Notifier{}).EmailConfigured() {
		t.Error("EmailConfigured() = true with a non-numeric MAIL_PORT")
	}
}

func TestMailSkipVerifySetting(t *testing.T) {
	for _, k := range []string{"MAIL_USERNAME", "MAIL_PASSWORD", "MAIL_FROM_ADDRESS"} {
		t.Setenv(k, "x")
	}
	t.Setenv("MAIL_PORT", "587")
	for _, tc := range []struct {
		host, setting string
		want          bool
	}{
		{"smtp.example.com", "", false},
		{"smtp.example.com", "false", false},
		{"smtp.example.com", "maybe", false},
		{"smtp.example.com", "true", true},
		{"localhost", "", true},
		{"127.0.0.1", "", true},
		{"192.168.1.5", "", false},
	} {
		t.Setenv("MAIL_HOST", tc.host)
		t.Setenv("MAIL_TLS_SKIP_VERIFY", tc.setting)
		cfg, err := mailSettings()
		if err != nil || cfg.skipVerify != tc.want {
			t.Errorf("%s with %q: skipVerify %v, %v; want %v", tc.host, tc.setting, cfg.skipVerify, err, tc.want)
		}
	}
}
