package httpapi

import (
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	maxRequestBodyBytes int64 = 1 << 20
	bodyTooLargeKey = "request_body_too_large"
)

type limitedRequestBody struct {
	io.ReadCloser
	ctx *gin.Context
}

func (b limitedRequestBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	var maxErr *http.MaxBytesError
	if errors.As(err, &maxErr) {
		b.ctx.Set(bodyTooLargeKey, true)
	}
	return n, err
}

// requestBodyLimit bounds memory and parsing work for every API request.
func requestBodyLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.ContentLength > maxRequestBodyBytes {
			fail(c, http.StatusRequestEntityTooLarge, "request_too_large", "Request body exceeds the 1 MiB limit.")
			return
		}
		if c.Request.Body != nil {
			c.Request.Body = limitedRequestBody{ReadCloser: http.MaxBytesReader(c.Writer, c.Request.Body, maxRequestBodyBytes), ctx: c}
		}
		c.Next()
	}
}

type rateWindow struct {
	start time.Time
	count int
}

type ipRateLimiter struct {
	mu       sync.Mutex
	windows  map[string]rateWindow
	limit    int
	window   time.Duration
	now      func() time.Time
	trustedProxies []netip.Prefix
}

// newIPRateLimiter uses the direct TCP peer address, not caller-controlled
// X-Forwarded-For headers. Put a trusted rate-limiting proxy in front when
// deploying multiple API instances or when client IPs must be forwarded.
func newIPRateLimiter(limit int, window time.Duration, trustedProxySets ...[]netip.Prefix) *ipRateLimiter {
	limiter := &ipRateLimiter{windows: make(map[string]rateWindow), limit: limit, window: window, now: time.Now}
	if len(trustedProxySets) > 0 {
		limiter.trustedProxies = append([]netip.Prefix(nil), trustedProxySets[0]...)
	}
	return limiter
}

func directPeerIP(c *gin.Context) string {
	host, _, err := net.SplitHostPort(c.Request.RemoteAddr)
	if err == nil {
		return host
	}
	if c.Request.RemoteAddr != "" {
		return c.Request.RemoteAddr
	}
	return "unknown"
}

func trustedProxy(addr netip.Addr, prefixes []netip.Prefix) bool {
	addr = addr.Unmap()
	for _, prefix := range prefixes {
		if prefix.Contains(addr) { return true }
	}
	return false
}

// rateLimitClientIP trusts X-Forwarded-For only when the TCP peer belongs to
// an explicitly configured trusted proxy range. It walks from the nearest
// proxy toward the client, stopping at the first untrusted address.
func rateLimitClientIP(c *gin.Context, trustedProxies []netip.Prefix) string {
	peerHost, _, err := net.SplitHostPort(c.Request.RemoteAddr)
	if err != nil { peerHost = c.Request.RemoteAddr }
	peer, err := netip.ParseAddr(peerHost)
	if err != nil { return directPeerIP(c) }
	peer = peer.Unmap()
	if !trustedProxy(peer, trustedProxies) { return peer.String() }

	current := peer
	forwarded := strings.Split(c.GetHeader("X-Forwarded-For"), ",")
	for i := len(forwarded) - 1; i >= 0; i-- {
		if !trustedProxy(current, trustedProxies) { break }
		candidate, parseErr := netip.ParseAddr(strings.TrimSpace(forwarded[i]))
		if parseErr != nil { break }
		current = candidate.Unmap()
	}
	return current.String()
}

func (l *ipRateLimiter) middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		now := l.now()
		key := rateLimitClientIP(c, l.trustedProxies)
		l.mu.Lock()
		// Opportunistic cleanup keeps the map bounded by active clients.
		for ip, entry := range l.windows {
			if now.Sub(entry.start) >= l.window {
				delete(l.windows, ip)
			}
		}
		entry := l.windows[key]
		if entry.start.IsZero() || now.Sub(entry.start) >= l.window {
			entry = rateWindow{start: now}
		}
		if entry.count >= l.limit {
			retryAfter := time.Duration(math.Ceil(l.window.Seconds()-now.Sub(entry.start).Seconds()))
			if retryAfter < 1 {
				retryAfter = 1
			}
			l.windows[key] = entry
			l.mu.Unlock()
			c.Header("Retry-After", fmt.Sprintf("%d", int(retryAfter)))
			fail(c, http.StatusTooManyRequests, "rate_limit_exceeded", "Too many requests. Please try again later.")
			return
		}
		entry.count++
		l.windows[key] = entry
		l.mu.Unlock()
		c.Next()
	}
}
