package send_mail

import (
	"context"
	config "ms_parser_RabbitMQ/internal/configs"
)

type EmailsYa struct {
	username string
}

func NewEmailsYa(c *config.Config) Emailer {
	emails := &EmailsYa{
		username: c.SMTP_email,
	}
	return emails
}

func (y *EmailsYa) Send(ctx context.Context, emails []string, msg []byte) error {
	// отправка сообщения через яндекс систему
	return nil
}
