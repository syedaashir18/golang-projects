package main

import (
	"log"
	"net/http"

	"calculator-api/internal/config"
	"calculator-api/internal/database"
	"calculator-api/internal/handler"
	"calculator-api/internal/repository"
	"calculator-api/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	repo := repository.New(db)
	h := handler.New(service.NewAuth(repo, cfg.JWTSecret), service.NewCalculator(repo))

	log.Println("Server: http://localhost:" + cfg.Port)
	log.Fatal(http.ListenAndServe("localhost:"+cfg.Port, h.Routes()))
}
