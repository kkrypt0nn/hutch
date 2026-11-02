package main

import (
	"log"
	"os"

	"github.com/kkrypt0nn/hutch/internal/loader"
	"github.com/kkrypt0nn/hutch/internal/loader/fake"
	"github.com/kkrypt0nn/hutch/internal/loader/rabbitmq"
	"github.com/kkrypt0nn/hutch/internal/ui"
)

func main() {
	loadFake := len(os.Args) >= 2 && os.Args[1] == "fake"

	var loader loader.Loader
	var err error
	if loadFake {
		loader, err = fake.New()
	} else {
		loader, err = rabbitmq.New("http://localhost:15672", "admin", "admin")
	}
	if err != nil {
		log.Fatal(err)
	}

	app := ui.NewUI(loader)
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
