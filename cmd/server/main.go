package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"go-proxyauth/internal/api"
	"go-proxyauth/internal/data"
)

func main() {
	if err := data.LoadEnv(); err != nil {
		log.Fatalf("[AUTH] Load env failed: %v", err)
	}
	store, err := data.NewSQLiteStore(data.GetEnvPointer("DB_PATH"))
	if err != nil {
		log.Fatalf("[AUTH] Init store failed: %v", err)
	}
	defer store.Close()
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}
	host := os.Getenv("HOST")
	if host == "" {
		host = "127.0.0.1"
	}
	adminKey := strings.TrimSpace(os.Getenv("ADMIN_KEY"))
	if adminKey == "" {
		log.Fatal("[AUTH] ADMIN_KEY is empty")
	}
	data.AdminKey = adminKey

	router, err := api.Router()
	if err != nil {
		log.Fatalf("[AUTH] Router setup failed: %v", err)
	}
	listenAddress := fmt.Sprintf("%s:%s", host, port)
	if err := router.Run(listenAddress); err != nil {
		log.Fatal("[AUTH] Router run failed: ", err)
	}
}
