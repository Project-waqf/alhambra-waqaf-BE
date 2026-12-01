package email

import (
	"bytes"
	"crypto/tls"
	"embed"
	"errors"
	"html/template"
	"os"
	"strconv"

	"gopkg.in/gomail.v2"
)

// templatesFS embeds the email templates directly into the compiled binary.
// @vercel/go only bundles the Go source needed to build the function, not
// arbitrary static files such as templates/*.html, so reading them from disk
// at runtime fails with "no such file or directory" on Vercel even though
// the file exists in the repo. Embedding removes that dependency on however
// a given platform copies (or doesn't copy) static files into the deployed
// artifact.
//
//go:embed templates
var templatesFS embed.FS

const (
	SmtpApiCall       = "MAILER_SMTP_API_CALL"
	SmtpHost          = "MAILER_SMTP_HOST"
	SmtpPort          = "MAILER_SMTP_PORT"
	SmtpUsername      = "MAILER_SMTP_USERNAME"
	SmtpPassword      = "MAILER_SMTP_PASSWORD"
	SmtpDefaultSender = "MAILER_DEFAULT_SENDER"
	SmtpSkipTlsVerify = "MAILER_SKIP_TLS_VERIFY"
	SmtpHeaderFrom    = "From"
	SmtpHeaderTo      = "To"
)

type (
	IMailer interface {
		SendEmailMessage(subject string, body any, template string, fileName string) error
		AddRecipient(email string)
	}

	Mailer struct {
		apiCall bool

		host string
		port int

		username      string
		password      string
		defaultSender string

		to []string
		dl *gomail.Dialer
	}
)

func (m *Mailer) SendEmailMessage(subject string, data any, templateName string, fileName string) error {
	if len(m.to) == 0 {
		return errors.New("please add least one recipient")
	}

	var buff bytes.Buffer
	tmpl, err := template.New(templateName).ParseFS(templatesFS, fileName)
	if err != nil {
		return err
	}

	if err := tmpl.Execute(&buff, data); err != nil {
		return err
	}

	msg := gomail.NewMessage()
	msg.SetHeader(SmtpHeaderFrom, m.defaultSender)
	msg.SetHeader(SmtpHeaderTo, m.to...)
	msg.SetBody("text/html", buff.String())
	msg.SetHeader("Subject", subject)

	return m.dl.DialAndSend(msg)
}

func (m *Mailer) AddRecipient(email string) {
	if len(m.to) == 0 {
		m.to = []string{}
	}
	m.to = append(m.to, email)
}

func New() (IMailer, error) {
	ml := new(Mailer)
	ml.to = []string{}
	ml.apiCall = false

	if apiCall, exist := os.LookupEnv(SmtpApiCall); exist && apiCall == "1" {
		ml.apiCall = true

		ml.host = os.Getenv(SmtpHost)
		if ml.host == "" {
			return nil, errors.New(`SMTP Host is required, please define "MAILER_SMTP_HOST" inside your environment`)
		}

		if port, exists := os.LookupEnv(SmtpPort); exists && port != "" {
			iPort, err := strconv.Atoi(port)
			if err != nil {
				return nil, errors.New(`please provide a valid SMTP port inside "MAILER_SMTP_PORT" environment`)
			}

			ml.port = iPort
		} else {
			ml.port = 587
		}

		ml.username = os.Getenv(SmtpUsername)
		ml.password = os.Getenv(SmtpPassword)
		ml.defaultSender = os.Getenv(SmtpDefaultSender)
		if ml.defaultSender == "" {
			return nil, errors.New(`default sender is required, please define "MAILER_DEFAULT_SENDER" inside your environment`)
		}

		skipVerify := false
		if value, exists := os.LookupEnv(SmtpSkipTlsVerify); value == "1" && exists {
			skipVerify = true
		}

		// initialize mailer
		// ServerName must be set whenever InsecureSkipVerify is false, or the
		// TLS handshake is rejected outright with "either ServerName or
		// InsecureSkipVerify must be specified" before it ever reaches the
		// SMTP server.
		ml.dl = gomail.NewDialer(ml.host, ml.port, ml.username, ml.password)
		ml.dl.TLSConfig = &tls.Config{ServerName: ml.host, InsecureSkipVerify: skipVerify}
	}

	return ml, nil
}
