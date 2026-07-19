package main

import (
	"log"

	"adytum/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatalf("adytum: %v", err)
	}
}
