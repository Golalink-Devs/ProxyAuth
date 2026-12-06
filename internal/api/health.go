package api

import (
	"net/http"

	"go-proxyauth/internal/core"

	"github.com/gin-gonic/gin"
)

func Health(c *gin.Context) {
	c.JSON(http.StatusOK, core.Response{
		Status:  "ok",
		Code:    "success",
		Message: "Service is online",
		Data: gin.H{
			"message": "Auth service is online",
		},
	})
}
