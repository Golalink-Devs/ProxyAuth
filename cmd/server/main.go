package main

import (
	"log"
	"os"

	"go-proxyauth/internal/api"
	"go-proxyauth/internal/data"
)

func main() {
	data.NewSQLiteStore(nil)
	if err := data.LoadEnv(); err != nil {
		log.Fatalf("Load env failed: %v", err)
	}
	adr := os.Getenv("PORT")
	if adr == "" {
		adr = "8080"
	}
	adminKey := os.Getenv("ADMIN_KEY")
	if adminKey == "" {
		log.Fatal("ADMIN_KEY is empty")
	}
	data.AdminKey = adminKey
	serverVersion := os.Getenv("SERVER_VERSION")
	if serverVersion == "" {
		serverVersion = "1.0.0"
	}
	data.LatestVersion = serverVersion
	log.Printf("Server version: %s", serverVersion)

	router, err := api.Router()
	if err != nil {
		log.Fatalf("Router setup failed: %v", err)
	}
	if err := router.Run(":" + adr); err != nil {
		log.Fatal("Router run failed: ", err)
	}
}
