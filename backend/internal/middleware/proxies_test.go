package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTrustLocalProxies(t *testing.T) {
	r := gin.New()
	require.NoError(t, TrustLocalProxies(r))
	r.GET("/ip", func(c *gin.Context) { c.String(http.StatusOK, c.ClientIP()) })

	clientIP := func(remote, forwardedFor string) string {
		req := httptest.NewRequest(http.MethodGet, "/ip", nil)
		req.RemoteAddr = remote + ":1234"
		req.Header.Set("X-Forwarded-For", forwardedFor)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Body.String()
	}

	// nginx appends the real address after whatever the visitor claimed.
	assert.Equal(t, "203.0.113.9", clientIP("10.89.0.1", "1.2.3.4, 203.0.113.9"))
	assert.Equal(t, "203.0.113.9", clientIP("127.0.0.1", "203.0.113.9"))
	// A visitor connecting directly cannot claim an address at all.
	assert.Equal(t, "198.51.100.7", clientIP("198.51.100.7", "1.2.3.4"))
}
