package middleware

import (
	"net"
	"net/http"

	"github.com/gin-gonic/gin"
)

// LoopbackOnly returns middleware that rejects, with 403, any request whose TCP peer is not a
// loopback address. It reads the connection's RemoteAddr, not X-Forwarded-For, which a remote
// caller controls. Behind a reverse proxy on the same host every request looks local, so do not
// rely on it there.
func LoopbackOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		host, _, err := net.SplitHostPort(c.Request.RemoteAddr)
		if ip := net.ParseIP(host); err != nil || ip == nil || !ip.IsLoopback() {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"message": "this endpoint is only available from the local machine"})
			return
		}
		c.Next()
	}
}
