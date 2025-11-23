package main

import (
	"PR_service/internal/config"
	"PR_service/internal/database"
	"PR_service/internal/server"
	"log/slog"
)

func main() {
	config := config.Load()

	db := database.NewDB(config)
	if db.Err != nil {
		slog.Error(db.Err.Error())
		return
	}

	server := server.InitServer(db, config)

	if err := server.Start(); err != nil {
		slog.Error(err.Error())
	}
}
