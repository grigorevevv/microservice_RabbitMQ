package rabbit_mq

import (
	"fmt"
	config "ms_parser_RabbitMQ/internal/configs"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Rabbit struct {
	login    string
	password string
	port     string
	Conn     *amqp.Connection
}

func Newconnection(c *config.Config) (*Rabbit, error) {
	url := fmt.Sprintf("amqp://%s:%s@%s/", c.RMQLogin, c.RMQPassword, c.RMQPort)

	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}
	fmt.Println("Go Consumer")

	r := &Rabbit{
		login:    c.RMQLogin,
		password: c.RMQPassword,
		port:     c.RMQPort,
		Conn:     conn,
	}
	return r, nil
}
