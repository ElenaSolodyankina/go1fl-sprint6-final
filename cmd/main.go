package main

import (
	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
	"log"
	"os"
)

func main() {
	logger := log.New(os.Stdout, "http: ", log.LstdFlags)

	server := server.NewRouter(logger)

	logger.Println("Starting server")
	if err := server.HTTP.ListenAndServe(); err != nil {
		logger.Fatal(err)
	}
}
