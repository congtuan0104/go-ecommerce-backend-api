package main

import (
	"github.com/congtuan0104/go-ecommerce-backend-api/internal/initialize"
	"log"
)

func main() {
	if err := initialize.Run(); err != nil {
		log.Fatal(err)
	}
}
