package main

import (
	"log"
	"payment-service/internal/bootstrap"
)

func main() {
	log.Println("Starting the Payment Service...")
	router := bootstrap.InitializeApp()
	router.Run(":8080")
}
