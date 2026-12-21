package main

import (
	"flag"
	"log"

	"github.com/kkrypt0nn/hutch/internal/config"
	"github.com/kkrypt0nn/hutch/internal/loader"
	"github.com/kkrypt0nn/hutch/internal/loader/fake"
	"github.com/kkrypt0nn/hutch/internal/loader/rabbitmq"
	"github.com/kkrypt0nn/hutch/internal/ui"
)

func main() {
	clusterName := flag.String("cluster", "", "Cluster to connect to")
	loadFake := flag.Bool("fake", false, "Use fake data")
	flag.Parse()

	var (
		loader        loader.Loader
		cfg           *config.Config
		activeCluster string
		err           error
	)

	if *loadFake {
		loader, err = fake.New()
	} else {
		if err := config.CreateDefault(); err != nil {
			log.Fatal(err)
		}

		cfg, err = config.Load()
		if err != nil {
			log.Fatal(err)
		}

		var cluster *config.Cluster
		cluster, err = cfg.GetCluster(*clusterName)
		if err == nil {
			activeCluster = cluster.Name
			loader, err = rabbitmq.New(cluster.URL, cluster.Username, cluster.Password)
		}
	}
	if err != nil {
		log.Fatal(err)
	}

	app := ui.NewUI(loader, cfg, activeCluster)
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
