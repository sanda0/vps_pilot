package tcpserver

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/smtp"
	"strconv"
	"strings"
	"time"

	"gopkg.in/gomail.v2"
)

// mailTimeout bounds sending one email, so a mail server that stops answering
// can't block the alerting goroutine.
const mailTimeout = time.Minute

const skipVerifyHint = "if you trust this server, set MAIL_TLS_SKIP_VERIFY=true"

// sendMail sends m through the configured server. Unless skipVerify is set,
// the connection must be encrypted with a valid certificate: gomail's own
// dialer continues in plain text when a server doesn't offer STARTTLS, which
// would let anyone on the path ask for the password.
func sendMail(cfg mailConfig, m *gomail.Message) error {
	c, err := dialMail(cfg)
	if err != nil {
		var invalid *tls.CertificateVerificationError
		if errors.As(err, &invalid) {
			return fmt.Errorf("%w; %s", err, skipVerifyHint)
		}
		return err
	}
	defer c.Close()

	err = gomail.Send(gomail.SendFunc(func(from string, to []string, msg io.WriterTo) error {
		if err := c.Mail(from); err != nil {
			return err
		}
		for _, addr := range to {
			if err := c.Rcpt(addr); err != nil {
				return err
			}
		}
		w, err := c.Data()
		if err != nil {
			return err
		}
		if _, err := msg.WriteTo(w); err != nil {
			return err // closing w would send the message cut short
		}
		return w.Close()
	}), m)
	if err != nil {
		return err
	}
	_ = c.Quit() // the message is already accepted
	return nil
}

func dialMail(cfg mailConfig) (*smtp.Client, error) {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(cfg.host, strconv.Itoa(cfg.port)), 10*time.Second)
	if err != nil {
		return nil, err
	}
	_ = conn.SetDeadline(time.Now().Add(mailTimeout))
	tlsConfig := &tls.Config{ServerName: cfg.host, InsecureSkipVerify: cfg.skipVerify, RootCAs: cfg.roots}
	if cfg.port == 465 {
		conn = tls.Client(conn, tlsConfig)
	}
	c, err := smtp.NewClient(conn, cfg.host)
	if err != nil {
		conn.Close()
		return nil, err
	}
	if err := secureAndLogin(c, cfg, tlsConfig); err != nil {
		c.Close()
		return nil, err
	}
	return c, nil
}

func secureAndLogin(c *smtp.Client, cfg mailConfig, tlsConfig *tls.Config) error {
	if cfg.port != 465 {
		if ok, _ := c.Extension("STARTTLS"); ok {
			if err := c.StartTLS(tlsConfig); err != nil {
				return err
			}
		} else if !cfg.skipVerify {
			return errors.New("the mail server doesn't offer encryption (STARTTLS); " + skipVerifyHint)
		}
	}
	ok, mechanisms := c.Extension("AUTH")
	if !ok {
		return nil
	}
	var auth smtp.Auth
	switch {
	case strings.Contains(mechanisms, "CRAM-MD5"):
		auth = smtp.CRAMMD5Auth(cfg.username, cfg.password)
	case strings.Contains(mechanisms, "LOGIN") && !strings.Contains(mechanisms, "PLAIN"):
		auth = loginAuth{cfg.username, cfg.password}
	default:
		auth = smtp.PlainAuth("", cfg.username, cfg.password, cfg.host)
	}
	return c.Auth(auth)
}

// loginAuth is the LOGIN mechanism, which net/smtp lacks. secureAndLogin has
// checked the connection before it is used.
type loginAuth struct{ username, password string }

func (a loginAuth) Start(*smtp.ServerInfo) (string, []byte, error) { return "LOGIN", nil, nil }

func (a loginAuth) Next(challenge []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil
	}
	switch strings.ToLower(string(challenge)) {
	case "username:":
		return []byte(a.username), nil
	case "password:":
		return []byte(a.password), nil
	}
	return nil, fmt.Errorf("unexpected login challenge %q", challenge)
}

// isLoopback reports whether host is this machine, where nobody is on the
// path and mail servers usually have a self-signed certificate.
func isLoopback(host string) bool {
	ip := net.ParseIP(host)
	return strings.EqualFold(host, "localhost") || ip != nil && ip.IsLoopback()
}

// mailConfig is the MAIL_* settings.
type mailConfig struct {
	host, username, password, from string
	port                           int
	skipVerify                     bool
	roots                          *x509.CertPool // nil: the system's
}
