package api

import (
	"net/http"
	"strings"

	"go-proxyauth/internal/data"

	"github.com/gin-gonic/gin"
)

type AuthRequest struct {
	Authorization string `json:"authorization"`
	Token         string `json:"token"`
}

func Auth(c *gin.Context) {
	var req AuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Unauthorized"})
		return
	}

	adminKey := strings.TrimPrefix(strings.TrimSpace(req.Authorization), "Bearer ")
	token := strings.TrimSpace(req.Token)

	if !data.AdminKeyMatch(strings.TrimSpace(adminKey)) || token == "" || len(token) > 256 || !data.CheckToken(token) {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Unauthorized"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Login success"})
}
