package api

import (
	"net/http"
	"strings"

	"go-proxyauth/internal/core"
	"go-proxyauth/internal/data"

	"github.com/gin-gonic/gin"
)

type RegisterRequest struct {
	Token string `json:"token" binding:"required"`
}

func Create(c *gin.Context) {
	adminKey := c.GetHeader("X-Admin-Key")
	if data.AdminKey == "" || adminKey != data.AdminKey {
		c.JSON(http.StatusUnauthorized, core.Response{
			Status:  "error",
			Code:    "unauthorized",
			Message: "Invalid or missing admin key",
		})
		return
	}

	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, core.Response{
			Status:  "error",
			Code:    "invalid_request",
			Message: "Token is required",
		})
		return
	}

	req.Token = strings.TrimSpace(req.Token)
	if req.Token == "" {
		c.JSON(http.StatusBadRequest, core.Response{
			Status:  "error",
			Code:    "invalid_token",
			Message: "Token cannot be empty",
		})
		return
	}

	if data.CheckTokenFormat(req.Token) {
		c.JSON(http.StatusBadRequest, core.Response{
			Status:  "error",
			Code:    "invalid_token",
			Message: "Token length must be between 10 and 64 characters",
		})
		return
	}

	if data.CheckToken(req.Token) {
		c.JSON(http.StatusConflict, core.Response{
			Status:  "error",
			Code:    "token_exists",
			Message: "Token already exists",
		})
		return
	}

	if err := data.UpdateToken("", req.Token); err != nil {
		c.JSON(http.StatusInternalServerError, core.Response{
			Status:  "error",
			Code:    "register_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, core.Response{
		Status:  "ok",
		Code:    "success",
		Message: "Token registered successfully",
	})
}
