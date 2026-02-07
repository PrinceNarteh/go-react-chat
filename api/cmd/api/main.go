package main

import (
	"go-react-app/internal/config"
	"log"
)

func main() {
	app := Run()

	log.Fatal(app.Listen(config.Envs.App.Port))
}
