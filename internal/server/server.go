package server

import (
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"net/http"
	"strings"

	"go-proxyauth/internal/token"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Status  string         `json:"status"`
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Data    map[string]any `json:"data,omitempty"`
}

type tokenRequest struct {
	Token string `json:"token" binding:"required"`
}

type Server struct {
	tokens   *token.Service
	adminKey [sha256.Size]byte
}

func New(tokens *token.Service, adminKey string) *Server {
	return &Server{tokens: tokens, adminKey: sha256.Sum256([]byte(adminKey))}
}

func (s *Server) Handler() http.Handler {
	r := gin.New()
	r.Use(gin.LoggerWithConfig(gin.LoggerConfig{SkipQueryString: true}), gin.Recovery())

	r.GET("/health", s.health)

	auth := r.Group("/auth", s.requireAdmin(verifyDenied))
	auth.POST("/verify", s.verify)

	admin := r.Group("/admin", s.requireAdmin(adminDenied))
	admin.POST("/create", s.create)
	admin.POST("/delete", s.delete)

	return r
}

func (s *Server) requireAdmin(onDeny gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := sha256.Sum256([]byte(strings.TrimSpace(c.GetHeader("X-Admin-Key"))))
		if subtle.ConstantTimeCompare(key[:], s.adminKey[:]) != 1 {
			onDeny(c)
			c.Abort()
			return
		}
		c.Next()
	}
}

func (s *Server) health(c *gin.Context) {
	c.JSON(http.StatusOK, Response{Status: "ok", Code: "success", Message: "Service is online", Data: map[string]any{"message": "Auth service is online"}})
}

func (s *Server) verify(c *gin.Context) {
	var req tokenRequest
	if err := c.ShouldBindJSON(&req); err != nil || !s.tokens.Verify(strings.TrimSpace(req.Token)) {
		verifyDenied(c)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Login success"})
}

func (s *Server) create(c *gin.Context) {
	raw, ok := bindToken(c)
	if !ok {
		return
	}
	switch err := s.tokens.Create(raw); {
	case err == nil:
		succeed(c, "Token registered successfully")
	case errors.Is(err, token.ErrInvalidFormat):
		fail(c, http.StatusBadRequest, "invalid_token", "Token length must be between 10 and 64 bytes")
	case errors.Is(err, token.ErrExists):
		fail(c, http.StatusConflict, "token_exists", "Token already exists")
	default:
		fail(c, http.StatusInternalServerError, "register_failed", err.Error())
	}
}

func (s *Server) delete(c *gin.Context) {
	raw, ok := bindToken(c)
	if !ok {
		return
	}
	switch err := s.tokens.Delete(raw); {
	case err == nil:
		succeed(c, "Token deleted successfully")
	case errors.Is(err, token.ErrNotFound):
		fail(c, http.StatusNotFound, "token_not_found", "Token does not exist")
	default:
		fail(c, http.StatusInternalServerError, "delete_failed", err.Error())
	}
}

func bindToken(c *gin.Context) (string, bool) {
	var req tokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_request", "Token is required")
		return "", false
	}
	raw := strings.TrimSpace(req.Token)
	if raw == "" {
		fail(c, http.StatusBadRequest, "invalid_token", "Token cannot be empty")
		return "", false
	}
	return raw, true
}

func succeed(c *gin.Context, message string) {
	c.JSON(http.StatusOK, Response{Status: "ok", Code: "success", Message: message})
}

func fail(c *gin.Context, status int, code, message string) {
	c.JSON(status, Response{Status: "error", Code: code, Message: message})
}

func verifyDenied(c *gin.Context) {
	c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Unauthorized"})
}

func adminDenied(c *gin.Context) {
	fail(c, http.StatusUnauthorized, "unauthorized", "Invalid or missing admin key")
}
