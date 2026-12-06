package api

import (
	"net/http"

	"go-proxyauth/internal/core"
	"go-proxyauth/internal/data"

	"github.com/gin-gonic/gin"
)

func Auth(c *gin.Context) {
	token := c.GetHeader("Authorization")
	if token != "" {
		if data.CheckToken(token) {
			c.JSON(http.StatusOK, core.Response{
				Status:  "ok",
				Code:    "success",
				Message: "Login success",
			})
			return
		}
	}
	c.JSON(http.StatusUnauthorized, core.Response{
		Status:  "error",
		Code:    "unauthorized",
		Message: "Unauthorized token",
	})
}
