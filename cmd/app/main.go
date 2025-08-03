package main

import (
	"log"

	"github.com/lakshsetia/session-authentication/internal/config"
	"github.com/lakshsetia/session-authentication/internal/web"
)

func main() {
	config, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	app, err := web.NewApp(config)
	if err != nil {
		log.Fatal(err)
	}
	app.Run()
}