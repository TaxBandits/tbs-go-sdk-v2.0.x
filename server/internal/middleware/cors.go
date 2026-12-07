package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
)

// CORS returns middleware that allows cross-origin requests only from allowedOrigins, matched
// case-insensitively against the request's Origin header ("scheme://host[:port]"). An entry of
// "*" allows any origin. Preflight OPTIONS requests are answered with 204 either way; a
// disallowed origin gets no Access-Control-Allow-Origin header, so the browser blocks it.
func CORS(allowedOrigins []string) gin.HandlerFunc {
	allowAny := false
	allowed := make(map[string]struct{}, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		origin = strings.TrimRight(strings.TrimSpace(origin), "/")
		if origin == "*" {
			allowAny = true
		}
		allowed[strings.ToLower(origin)] = struct{}{}
	}

	return func(c *gin.Context) {
		header := c.Writer.Header()
		header.Add("Vary", "Origin")

		if origin := c.Request.Header.Get("Origin"); origin != "" {
			if _, ok := allowed[strings.ToLower(origin)]; ok || allowAny {
				header.Set("Access-Control-Allow-Origin", origin)
				header.Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Authentication")
				header.Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			}
		}

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
