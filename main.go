package main

import (
	"log"

	"github.com/kkrypt0nn/hutch/internal/loader/fake"
	"github.com/kkrypt0nn/hutch/internal/ui"
)

func main() {
	// loader, err := rabbitmq.New("http://localhost:15672", "admin", "admin")
	loader, err := fake.New()
	if err != nil {
		log.Fatal(err)
	}

	app := ui.NewUI(loader)
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
