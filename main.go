package main

import (
	"log/slog"
	"os"

	"meli-simple-api/service"
)

func main() {
	if err := service.Start(); err != nil {
		slog.Error(err.Error())
		os.Exit(1)
	}
}
