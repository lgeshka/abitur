package main

import (
	"site/internal/config"
	"site/internal/handler"
	"site/internal/storage"
)

func main() {
	cfg := config.LoadSet()
	db, _ := storage.ConnectToDB(cfg.DB_DSN)
	defer db.Close()
	handler.Run(cfg.Addr, db)
}
