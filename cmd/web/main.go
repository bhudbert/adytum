package main

import (
	"log/slog"
	"os"

	"adytum/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		slog.Error("adytum: fatal error", "error", err)
		os.Exit(1)
	}
}
