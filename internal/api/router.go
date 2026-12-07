package api

import (
	"github.com/gin-gonic/gin"
)

func Router() (*gin.Engine, error) {
	r := gin.New()
	r.Use(gin.LoggerWithConfig(gin.LoggerConfig{SkipQueryString: true}), gin.Recovery())

	// Health
	r.GET("/health", Health)

	// Auth
	authGroup := r.Group("/auth")
	authGroup.POST("/verify", Auth) // Remove limit from proxy request

	// Admin
	adminGroup := r.Group("/admin")
	adminGroup.POST("/create", Create)
	adminGroup.POST("/delete", Delete)

	return r, nil
}
