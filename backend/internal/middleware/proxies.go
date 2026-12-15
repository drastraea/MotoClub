package middleware

import "github.com/gin-gonic/gin"

// localProxies are the addresses a reverse proxy on the same host can connect
// from: loopback and the private ranges used by container networks.
var localProxies = []string{
	"127.0.0.0/8", "::1/128", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "fc00::/7",
}

// TrustLocalProxies makes ClientIP read the forwarding headers only from a local
// reverse proxy, and take the address that proxy added. Gin's default trusts
// every caller, which lets a visitor claim any address and so escape the
// per-IP rate limit.
func TrustLocalProxies(r *gin.Engine) error {
	return r.SetTrustedProxies(localProxies)
}
