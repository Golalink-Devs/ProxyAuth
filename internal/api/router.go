package api

import (
	"time"

	"go-proxyauth/internal/core"
	"go-proxyauth/internal/middleware"

	"github.com/gin-gonic/gin"
)

// var ipList = make(map[string]int)

func Router() (*gin.Engine, error) {
	r := gin.New()
	r.Use(gin.LoggerWithConfig(gin.LoggerConfig{SkipQueryString: true}), gin.Recovery())

	limitList := make(map[string]*core.IpLimit)

	// IpBlocker
	r.Use(middleware.GlobalIPLimitBlock(limitList))

	// Health
	r.GET("/health", middleware.RateLimitIP(5, 5*time.Second), Health)

	// Auth
	authGroup := r.Group("/auth")
	authGroup.POST("/auth", middleware.RateLimitIP(40, 1*time.Second), Auth)

	// Admin
	adminGroup := r.Group("/admin")
	adminGroup.POST("/create", middleware.RateLimitIP(10, 10*time.Second), Create)
	adminGroup.POST("/delete", middleware.RateLimitIP(10, 10*time.Second), Delete)

	return r, nil
}
