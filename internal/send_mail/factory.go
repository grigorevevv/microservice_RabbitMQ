package send_mail

import (
	"fmt"
	config "ms_parser_RabbitMQ/internal/configs"
)

func Factory(c *config.Config) (Emailer, error) {
	provide := c.Provider

	switch provide {
	case "SMTP":
		return NewEmailsSMTP(c), nil
	case "Ya":
		return NewEmailsYa(c), nil
	default:
		return nil, fmt.Errorf("unsupported type : %s", provide)
	}
}
