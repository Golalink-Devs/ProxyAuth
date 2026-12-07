package api

import (
	"net/http"
	"strings"

	"go-proxyauth/internal/data"

	"github.com/gin-gonic/gin"
)

type AuthRequest struct {
	Token string `json:"token"`
}

func Auth(c *gin.Context) {
	if !data.AdminKeyMatch(strings.TrimSpace(c.GetHeader("X-Admin-Key"))) {
		deny(c)
		return
	}

	var req AuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		deny(c)
		return
	}

	token := strings.TrimSpace(req.Token)
	if token == "" || len(token) > 256 || !data.CheckToken(token) {
		deny(c)
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Login success"})
}

func deny(c *gin.Context) {
	c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Unauthorized"})
}
