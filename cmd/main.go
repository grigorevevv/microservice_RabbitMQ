package main

import (
	"context"
	config "ms_parser_RabbitMQ/internal/configs"
	"ms_parser_RabbitMQ/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	ctx := context.Background()

	//Создаем поключение
	connect := service.NewMsService(cfg)

	// Отправляем  подписчикам
	connect.Send(ctx)
}
