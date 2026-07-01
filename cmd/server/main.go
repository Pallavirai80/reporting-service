package main

import (
	"log"
	"net/http"

	"reporting-service/internal/config"
	"reporting-service/internal/database"
	handler "reporting-service/internal/handlers"
	"reporting-service/internal/logger"
	"reporting-service/internal/repository"
	"reporting-service/internal/router"
	"reporting-service/internal/service"
)

func main() {

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	logg := logger.New()

	db, err := database.NewPostgres(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	repo := repository.NewReportRepository(db)

	reportService := service.NewReportService(repo)

	reportHandler := handler.NewReportHandler(reportService)

	r := router.NewRouter(reportHandler)

	logg.Info("Server started on :" + cfg.AppPort)

	log.Fatal(http.ListenAndServe(":"+cfg.AppPort, r))
}
