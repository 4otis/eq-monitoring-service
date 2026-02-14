package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/4otis/eq-parsing-service/config"
	"github.com/4otis/eq-parsing-service/internal/app"
)

// @title eq-parsing-service
// @version 1.0
// @description парсер .tsv, составления отчетов, REST (единственный endpoint с пагинацией для получ. данных по unit_guid)
// @host localhost:8081
// @BasePath /

func main() {
	cfg := config.Load()

	application, err := app.New(cfg)
	if err != nil {
		log.Fatalf("failed to create application: %v", err)
	}

	err = application.Run()
	if err != nil {
		log.Fatalf("error while running app: %v", err)
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	application.Stop()
}
