package main

import (
	"log"
	"os"
	"strings"

	"go-proxyauth/internal/api"
	"go-proxyauth/internal/data"
)

func main() {
	if err := data.LoadEnv(); err != nil {
		log.Fatalf("Load env failed: %v", err)
	}
	store, err := data.NewSQLiteStore(data.GetEnvPointer("DB_PATH"))
	if err != nil {
		log.Fatalf("Init store failed: %v", err)
	}
	defer store.Close()
	adr := os.Getenv("PORT")
	if adr == "" {
		adr = "8080"
	}
	adminKey := strings.TrimSpace(os.Getenv("ADMIN_KEY"))
	if adminKey == "" {
		log.Fatal("ADMIN_KEY is empty")
	}
	data.AdminKey = adminKey

	router, err := api.Router()
	if err != nil {
		log.Fatalf("Router setup failed: %v", err)
	}
	if err := router.Run(":" + adr); err != nil {
		log.Fatal("Router run failed: ", err)
	}
}
