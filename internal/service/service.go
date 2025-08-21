package service

import (
	"context"
	"fmt"
	"log"
	config "ms_parser_RabbitMQ/internal/configs"
	"ms_parser_RabbitMQ/internal/rabbit_mq"
	"ms_parser_RabbitMQ/internal/send_mail"
)

type MsService struct {
	Mail   send_mail.Emailer
	Rabbit *rabbit_mq.Rabbit
}

func NewMsService(cfg *config.Config) *MsService {
	//Создаем полкючение к подписчикам
	mail, err := send_mail.Factory(cfg)
	if err != nil {
		panic(err)
	}

	// Подключаемся к rabbitMQ
	rabbit, err := rabbit_mq.Newconnection(cfg)
	if err != nil {
		panic(err)
	}
	return &MsService{
		Mail:   mail,
		Rabbit: rabbit,
	}
}

func (s *MsService) Send(ctx context.Context) {
	// Список получателей
	emails := listEmails()

	// Создаем канал
	ch, err := s.Rabbit.Conn.Channel()
	if err != nil {
		panic(err)
	}
	defer ch.Close()

	// В канал пишем данные по имени Очереди
	chEmails, err := ch.Consume(
		"ms_parser",
		"email_SMTP",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		panic(err)
	}

	// Читаем из канала и отправляем данные подписчикам
	go func() {
		for email := range chEmails {
			if err := email.Ack(false); err != nil {
				log.Printf("ack error: %+v", err)
			}

			if err := s.Mail.Send(ctx, emails, email.Body); err != nil {
				log.Println(err)
			}

			fmt.Printf("Recieved Message: %s\n", email.Headers)
		}
	}()

	select {}
}

// Получаем список куда отправлять отчет
// Пока это захардкорено
func listEmails() []string {
	emails := []string{
		"Reidenshi152@yandex.ru",
	}
	return emails
}
