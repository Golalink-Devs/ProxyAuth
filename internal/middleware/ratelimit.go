package middleware

import (
	"net/http"
	// "strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"go-proxyauth/internal/core"
)

const (
	maxTimeLimit    = 10 * time.Second
	maxRequestLimit = 200
)

func GlobalIPLimitBlock(ipList map[string]*core.IpLimit) gin.HandlerFunc {
	var mu sync.Mutex
	var lastSweep time.Time

	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()

		var blocked bool
		mu.Lock()
		if now.Sub(lastSweep) >= maxTimeLimit {
			lastSweep = now
			for key, entry := range ipList {
				if !entry.Locked && now.Sub(entry.LastTime) >= maxTimeLimit {
					delete(ipList, key)
				}
			}
		}
		limit, ok := ipList[ip]
		if !ok {
			ipList[ip] = &core.IpLimit{
				Times:    1,
				LastTime: now,
				Locked:   false,
			}
		} else if limit.Locked {
			blocked = true
		} else if now.Sub(limit.LastTime) >= maxTimeLimit {
			limit.Times = 1
			limit.LastTime = now
		} else {
			limit.Times++
			limit.LastTime = now
			if limit.Times > maxRequestLimit {
				blocked = true
			}
		}
		mu.Unlock()

		if blocked {
			c.AbortWithStatusJSON(
				http.StatusTooManyRequests,
				core.Response{
					Status:  "error",
					Code:    "ip_got_blocked",
					Message: "IP got blocked",
					Data:    gin.H{},
				},
			)
			return
		}

		c.Next()
	}
}

func RateLimitToken(max int, window time.Duration) gin.HandlerFunc {
	var mu sync.Mutex
	requestsToken := make(map[string][]time.Time)
	var lastSweep time.Time
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")

		token := auth
		// if strings.HasPrefix(auth, "") {
		// 	token = strings.TrimPrefix(auth, "")
		// }
		now := time.Now()
		mu.Lock()
		if now.Sub(lastSweep) >= window {
			lastSweep = now
			pruneStale(requestsToken, now, window)
		}

		// Token ratelimit
		timesToken := requestsToken[token]
		recentTokenTimes := timesToken[:0]

		for _, t := range timesToken {
			if now.Sub(t) < window {
				recentTokenTimes = append(recentTokenTimes, t)
			}
		}

		if len(recentTokenTimes) >= max {
			mu.Unlock()
			c.AbortWithStatusJSON(
				http.StatusTooManyRequests,
				core.Response{
					Status:  "error",
					Code:    "too_many_requests",
					Message: "Too many requests",
					Data:    gin.H{},
				},
			)
			return
		}
		recentTokenTimes = append(recentTokenTimes, now)
		requestsToken[token] = recentTokenTimes

		mu.Unlock()
		c.Next()
	}
}

func RateLimitIP(max int, window time.Duration) gin.HandlerFunc {
	var mu sync.Mutex
	requestsIp := make(map[string][]time.Time)
	var lastSweep time.Time
	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()
		mu.Lock()
		if now.Sub(lastSweep) >= window {
			lastSweep = now
			pruneStale(requestsIp, now, window)
		}

		// Ip ratelimit
		timesIp := requestsIp[ip]
		recentIpTimes := timesIp[:0]

		for _, t := range timesIp {
			if now.Sub(t) < window {
				recentIpTimes = append(recentIpTimes, t)
			}
		}

		// Extra code
		if len(recentIpTimes) >= (max * 3) {
			mu.Unlock()
			c.AbortWithStatusJSON(
				http.StatusTooManyRequests,
				core.Response{
					Status:  "error",
					Code:    "too_many_requests",
					Message: "Global rate limit",
					Data:    gin.H{},
				},
			)
			return
		}
		recentIpTimes = append(recentIpTimes, now)
		requestsIp[ip] = recentIpTimes

		mu.Unlock()
		c.Next()
	}
}

func pruneStale(requests map[string][]time.Time, now time.Time, window time.Duration) {
	for key, times := range requests {
		if len(times) == 0 || now.Sub(times[len(times)-1]) >= window {
			delete(requests, key)
		}
	}
}
