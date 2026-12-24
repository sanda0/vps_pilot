package tcpserver

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"net"
	"net/http/httptest"
	"strings"
	"testing"

	"gopkg.in/gomail.v2"
)

// fakeMail is an SMTP server for one connection. It returns its port, a pool
// that trusts its certificate, and a func for the commands it received.
func fakeMail(t *testing.T, starttls bool, mechanism string) (int, *x509.CertPool, func() string) {
	t.Helper()
	web := httptest.NewTLSServer(nil) // for its certificate, valid for 127.0.0.1
	t.Cleanup(web.Close)
	roots := x509.NewCertPool()
	roots.AddCert(web.Certificate())

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	var got strings.Builder
	done := make(chan struct{})
	go func() {
		defer close(done)
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer func() { conn.Close() }()
		in, secure := bufio.NewReader(conn), false
		reply := func(s string) { fmt.Fprintf(conn, "%s\r\n", s) }
		read := func() string {
			line, _ := in.ReadString('\n')
			got.WriteString(line)
			return strings.TrimSpace(line)
		}
		reply("220 fake")
		for {
			line := read()
			switch cmd, _, _ := strings.Cut(line, " "); cmd {
			case "":
				return
			case "EHLO":
				reply("250-fake")
				if starttls && !secure {
					reply("250-STARTTLS")
				}
				reply("250 AUTH " + mechanism)
			case "STARTTLS":
				reply("220 go")
				tlsConn := tls.Server(conn, &tls.Config{Certificates: web.TLS.Certificates})
				if tlsConn.Handshake() != nil {
					return
				}
				conn, in, secure = tlsConn, bufio.NewReader(tlsConn), true
			case "AUTH":
				if mechanism == "LOGIN" {
					for _, ask := range []string{"Username:", "Password:"} {
						reply("334 " + base64.StdEncoding.EncodeToString([]byte(ask)))
						read()
					}
				}
				reply("235 ok")
			case "DATA":
				reply("354 go")
				for read() != "." {
				}
				reply("250 ok")
			default:
				reply("250 ok")
			}
		}
	}()
	return ln.Addr().(*net.TCPAddr).Port, roots, func() string { ln.Close(); <-done; return got.String() }
}

func TestSendMailTLS(t *testing.T) {
	secret := base64.StdEncoding.EncodeToString([]byte("pw"))
	plain := base64.StdEncoding.EncodeToString([]byte("\x00user\x00pw"))
	for _, tc := range []struct {
		name                   string
		starttls, trust, skip  bool
		mechanism, wantErr, pw string
	}{
		{"valid certificate", true, true, false, "PLAIN", "", plain},
		{"valid certificate, LOGIN", true, true, false, "LOGIN", "", secret},
		{"unknown certificate", true, false, false, "PLAIN", "MAIL_TLS_SKIP_VERIFY", ""},
		{"unknown certificate, skipped", true, false, true, "PLAIN", "", plain},
		{"no encryption", false, true, false, "LOGIN", "doesn't offer encryption", ""},
		{"no encryption, skipped", false, true, true, "LOGIN", "", secret},
	} {
		t.Run(tc.name, func(t *testing.T) {
			port, roots, received := fakeMail(t, tc.starttls, tc.mechanism)
			cfg := mailConfig{host: "127.0.0.1", port: port, username: "user", password: "pw", skipVerify: tc.skip, roots: roots}
			if !tc.trust {
				cfg.roots = x509.NewCertPool()
			}
			m := gomail.NewMessage()
			m.SetHeader("From", "hub@example.com")
			m.SetHeader("To", "ops@example.com")
			m.SetBody("text/plain", "disk is full")
			err := sendMail(cfg, m)
			got := received()
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Errorf("error %v, want %q", err, tc.wantErr)
				}
				if strings.Contains(got, "AUTH") || strings.Contains(got, "MAIL") {
					t.Errorf("went on after the failure: %q", got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(got, tc.pw) || !strings.Contains(got, "disk is full") {
				t.Errorf("server received %q", got)
			}
		})
	}
}
