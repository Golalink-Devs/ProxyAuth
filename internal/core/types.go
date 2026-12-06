package core

import "time"

type Response struct {
	Status  string         `json:"status"`
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Data    map[string]any `json:"data" binding:"omitempty"`
}

// IpLimiter
type IpLimit struct {
	Times    int
	LastTime time.Time
	Locked   bool
}

type Registeration struct {
	Password string `json:"password" binding:"required"`
}
