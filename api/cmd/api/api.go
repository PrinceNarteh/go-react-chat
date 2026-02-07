package main

import (
	"go-react-app/internal/config"

	"github.com/gofiber/fiber/v3"
)

func Run() *fiber.App {
	srv := fiber.Config{
		AppName:      "Chat API",
		ServerHeader: "Go React Chat API",
		ReadTimeout:  config.Envs.App.ReadTimeout,
		WriteTimeout: config.Envs.App.WriteTimeout,
	}

	app := fiber.New(srv)

	return app
}
