package mail

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"aipath/backend/internal/auth/service"
)

// Sender delivers short-lived account links through the configured SMTP relay.
type Sender struct {
	host, port, mode   string
	username, password string
	from, publicOrigin string
}

// FromEnvironment validates SMTP settings for an enabled auth service.
func FromEnvironment(origin string, secure bool) (*Sender, error) {
	sender := &Sender{
		host: strings.TrimSpace(os.Getenv("SMTP_HOST")), port: strings.TrimSpace(os.Getenv("SMTP_PORT")),
		mode:     strings.TrimSpace(os.Getenv("SMTP_TLS_MODE")),
		username: os.Getenv("SMTP_USERNAME"), password: os.Getenv("SMTP_PASSWORD"),
		from: strings.TrimSpace(os.Getenv("SMTP_FROM")), publicOrigin: origin,
	}
	if sender.mode == "" {
		sender.mode = "starttls"
	}
	if sender.port == "" {
		sender.port = "587"
		if sender.mode == "tls" {
			sender.port = "465"
		}
	}
	port, err := strconv.Atoi(sender.port)
	if err != nil || port < 1 || port > 65535 || sender.host == "" {
		return nil, errors.New("invalid SMTP host or port")
	}
	from, err := mail.ParseAddress(sender.from)
	if err != nil || from.Address != sender.from {
		return nil, errors.New("SMTP_FROM must be a plain email address")
	}
	if (sender.username == "") != (sender.password == "") {
		return nil, errors.New("SMTP_USERNAME and SMTP_PASSWORD must be supplied together")
	}
	if sender.mode != "starttls" && sender.mode != "tls" {
		ip := net.ParseIP(sender.host)
		loopback := sender.host == "localhost" || ip != nil && ip.IsLoopback()
		if sender.mode != "plain" || secure || !loopback || sender.username != "" {
			return nil, errors.New("plaintext SMTP requires a loopback development relay without credentials")
		}
	}
	return sender, nil
}

// SendAuthToken sends the token in a URL fragment, which stays out of HTTP requests and proxy logs.
func (s *Sender) SendAuthToken(ctx context.Context, recipient, purpose, token, locale string) error {
	address, err := mail.ParseAddress(recipient)
	if err != nil || address.Address != recipient {
		return errors.New("invalid SMTP recipient")
	}

	text, path, err := localizedMessage(purpose, locale)
	if err != nil {
		return err
	}
	link, err := url.Parse(s.publicOrigin)
	if err != nil {
		return errors.New("invalid public origin for mail")
	}
	link.Path = "/" + path
	link.Fragment = url.Values{"token": {token}}.Encode()
	if err := s.deliver(ctx, recipient, text, link.String()); err != nil {
		return errors.New("account mail delivery failed")
	}
	return nil
}

func (s *Sender) deliver(ctx context.Context, recipient string, text message, link string) error {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	raw, err := (&net.Dialer{}).DialContext(ctx, "tcp", net.JoinHostPort(s.host, s.port))
	if err != nil {
		return err
	}
	defer raw.Close()
	stop := context.AfterFunc(ctx, func() { raw.Close() })
	defer stop()

	socket := raw
	deadline, _ := ctx.Deadline()
	if err := socket.SetDeadline(deadline); err != nil {
		return err
	}
	tlsConfig := &tls.Config{ServerName: s.host, MinVersion: tls.VersionTLS12}
	if s.mode == "tls" {
		encrypted := tls.Client(socket, tlsConfig)
		if err := encrypted.HandshakeContext(ctx); err != nil {
			return err
		}
		socket = encrypted
	}
	client, err := smtp.NewClient(socket, s.host)
	if err != nil {
		return err
	}
	defer client.Close()
	if s.mode == "starttls" {
		if err := client.StartTLS(tlsConfig); err != nil {
			return err
		}
	}
	if s.username != "" {
		if err := client.Auth(smtp.PlainAuth("", s.username, s.password, s.host)); err != nil {
			return err
		}
	}
	if err := client.Mail(s.from); err != nil {
		return err
	}
	if err := client.Rcpt(recipient); err != nil {
		return err
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}

	rendered, err := render(s.from, recipient, text, link)
	if err != nil {
		return err
	}
	if _, err := writer.Write(rendered); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	return client.Quit()
}

func render(from, recipient string, text message, link string) ([]byte, error) {
	var body bytes.Buffer
	subject := mime.QEncoding.Encode("utf-8", text.subject)
	fmt.Fprintf(&body, "From: %s\r\nTo: %s\r\nSubject: %s\r\n", from, recipient, subject)
	body.WriteString("MIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\n")
	body.WriteString("Content-Transfer-Encoding: quoted-printable\r\n\r\n")
	encoding := quotedprintable.NewWriter(&body)
	if _, err := fmt.Fprintf(encoding, "%s\r\n\r\n%s\r\n", text.body, link); err != nil {
		return nil, err
	}
	if err := encoding.Close(); err != nil {
		return nil, err
	}
	return body.Bytes(), nil
}

type message struct{ subject, body string }

func localizedMessage(purpose, locale string) (message, string, error) {
	path, messages := "", map[string]message{}
	switch purpose {
	case service.VerificationPurpose:
		path = "verify-email"
		messages = map[string]message{
			"en": {"Verify your AIPath email", "Open this link and enter the password you chose when registering."},
			"km": {
				"ផ្ទៀងផ្ទាត់អ៊ីមែល AIPath",
				"បើកតំណនេះ ហើយបញ្ចូលពាក្យសម្ងាត់ដែលអ្នកបានជ្រើសពេលចុះឈ្មោះ។",
			},
			"ms": {"Sahkan e-mel AIPath anda", "Buka pautan ini dan masukkan kata laluan yang anda pilih semasa mendaftar."},
			"ar": {
				"تحقق من بريدك الإلكتروني في AIPath",
				"افتح الرابط وأدخل كلمة المرور التي اخترتها عند التسجيل.",
			},
		}
	case service.ResetPurpose:
		path = "reset-password"
		messages = map[string]message{
			"en": {"Reset your AIPath password", "Open this link to choose a new password."},
			"km": {
				"កំណត់ពាក្យសម្ងាត់ AIPath ឡើងវិញ",
				"បើកតំណនេះដើម្បីជ្រើសពាក្យសម្ងាត់ថ្មី។",
			},
			"ms": {"Tetapkan semula kata laluan AIPath", "Buka pautan ini untuk memilih kata laluan baharu."},
			"ar": {
				"أعد تعيين كلمة مرور AIPath",
				"افتح الرابط لاختيار كلمة مرور جديدة.",
			},
		}
	default:
		return message{}, "", errors.New("unknown account mail purpose")
	}
	text, ok := messages[locale]
	if !ok {
		locale = "en"
		text = messages[locale]
	}
	return text, locale + "/" + path, nil
}
