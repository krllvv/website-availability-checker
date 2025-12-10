package main

import (
	"log"
	"website-availability-checker/internal/app"
)

func main() {
	service, err := app.New()
	if err != nil {
		log.Fatal("init service error: %w", err)
	}
	log.Println("app started")
	if err := service.Run(); err != nil {
		log.Fatal("run service error: %w", err)
	}
}
