package main

import (
	"log"
	"net/http"
	"os"

	"calculator-api/internal/handler"
	"calculator-api/internal/repository"
	"calculator-api/internal/service"
)

func main() {
	secret := os.Getenv("JWT_SECRET")
	if len(secret) < 32 {
		log.Fatal("JWT_SECRET set karein (kam az kam 32 characters)")
	}

	// password code mein nahi, PGPASSWORD se aata hai
	dbURL := "postgres://aashir@localhost:5432/calculator"

	repo, err := repository.New(dbURL)
	if err != nil {
		log.Fatal(err)
	}

	// layers ko jorna: repository -> service -> handler
	h := handler.New(service.NewAuth(repo, secret), service.NewCalculator(repo))

	log.Println("Server: http://localhost:8080")
	log.Fatal(http.ListenAndServe("localhost:8080", h.Routes()))
}
