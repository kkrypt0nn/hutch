package main

import (
	"log"
	"os"

	"github.com/kkrypt0nn/hutch/internal/config"
	"github.com/kkrypt0nn/hutch/internal/loader"
	"github.com/kkrypt0nn/hutch/internal/loader/fake"
	"github.com/kkrypt0nn/hutch/internal/loader/rabbitmq"
	"github.com/kkrypt0nn/hutch/internal/ui"
)

func main() {
	loadFake := len(os.Args) >= 2 && os.Args[1] == "fake"

	var (
		loader loader.Loader
		err    error
	)
	if loadFake {
		loader, err = fake.New()
	} else {
		cfg := config.Load()
		loader, err = rabbitmq.New(cfg.RabbitMQURL, cfg.RabbitMQUsername, cfg.RabbitMQPassword)
	}
	if err != nil {
		log.Fatal(err)
	}

	app := ui.NewUI(loader)
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
