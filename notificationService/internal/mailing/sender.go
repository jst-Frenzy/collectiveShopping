package mailing

import (
	"crypto/tls"
	"fmt"
	"net/smtp"
)

type Sender interface {
	SendMail(to []string, subject, body string) error
}

type sender struct {
	from     string
	smtpHost string
	smtpPort string
	userName string
	password string
}

func NewSender(email, password string) *sender {
	return &sender{
		from:     email,
		smtpHost: "smtp.mail.ru",
		smtpPort: "465",
		userName: email,
		password: password,
	}
}

func (s *sender) SendMail(to []string, subject, body string) error {
	auth := smtp.PlainAuth("", s.userName, s.password, s.smtpHost)

	tlsConf := &tls.Config{
		InsecureSkipVerify: true,
		ServerName:         s.smtpHost,
	}

	conn, err := tls.Dial("tcp", fmt.Sprintf("%s:%s", s.smtpHost, s.smtpPort), tlsConf)
	if err != nil {
		return err
	}

	defer conn.Close()

	client, err := smtp.NewClient(conn, s.smtpHost)
	if err != nil {
		return err
	}

	defer client.Close()

	if err = client.Auth(auth); err != nil {
		return err
	}
	if err = client.Mail(s.from); err != nil {
		return err
	}
	for _, addr := range to {
		if err = client.Rcpt(addr); err != nil {
			return err
		}
	}

	w, err := client.Data()
	if err != nil {
		return err
	}

	msg := fmt.Sprintf("From: %s\r\n"+
		"To: %s\r\n"+
		"Subject: %s\r\n"+
		"MIME-version: 1.0;\r\n"+
		"Content-Type: text/plain; charset=\"UTF-8\";\r\n\r\n"+
		"%s\r\n",
		s.from, to[0], subject, body)

	if _, err = w.Write([]byte(msg)); err != nil {
		return err
	}

	if err = w.Close(); err != nil {
		return err
	}

	return client.Quit()
}
