package main

import (
	"log"
	"net/http"

	"subscription-service/config"
	"subscription-service/crud"
	"subscription-service/db"
	"subscription-service/routes"
)

func main() {
	cfg := config.Load()

	database, err := db.Connect(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	if err := db.RunMigrations(database, "migrations"); err != nil {
		log.Fatal("❌ Migration failed:", err)
	}

	repo := crud.NewRepository(database)
	handler := crud.NewHandler(repo)

	router := routes.InitRoutes(handler)

	log.Printf("🚀 Server running on :%s", cfg.AppPort)
	if err := http.ListenAndServe(":"+cfg.AppPort, router); err != nil {
		log.Fatal(err)
	}
}
