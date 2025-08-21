package send_mail

import (
	"context"
	"fmt"
	config "ms_parser_RabbitMQ/internal/configs"
	"net/smtp"
)

type EmailsSMTP struct {
	username string
	auth     smtp.Auth
	addr     string
}

func NewEmailsSMTP(c *config.Config) Emailer {
	// логинимся на сервере
	auth := smtp.PlainAuth("", c.SMTP_email, c.SMTP_Password, c.SMTP_Host)

	addr := c.SMTP_Host + ":" + c.SMTP_Port

	emails := &EmailsSMTP{
		username: c.SMTP_email,
		auth:     auth,
		addr:     addr,
	}

	return emails
}

func (e *EmailsSMTP) Send(ctx context.Context, emails []string, msg []byte) error {
	// шлем письмо
	err := smtp.SendMail(e.addr, e.auth, e.username, emails, msg)
	if err != nil {
		return err
	}
	fmt.Println("Письмо ушло!")

	return nil
}
