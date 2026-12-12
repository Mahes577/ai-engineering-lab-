package httpapi

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestRequestBodyLimitRejectsOversizedContentLength(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(requestBodyLimit())
	r.POST("/", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("{}"))
	req.ContentLength = maxRequestBodyBytes + 1
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("got %d, want 413", w.Code)
	}
}

func TestRequestBodyLimitRejectsOversizedStreamingBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(requestBodyLimit())
	r.POST("/", func(c *gin.Context) {
		var body map[string]any
		if err := c.ShouldBindJSON(&body); err != nil {
			badRequest(c)
			return
		}
		c.Status(http.StatusNoContent)
	})
	body := strings.NewReader(`{"payload":"` + strings.Repeat("x", int(maxRequestBodyBytes)) + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/", body)
	req.ContentLength = -1
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("got %d, want 413; body=%s", w.Code, w.Body.String())
	}
}

func TestIPRateLimiterReturns429AndRetryAfter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	limiter := newIPRateLimiter(2, time.Minute)
	r := gin.New()
	r.GET("/", limiter.middleware(), func(c *gin.Context) { c.Status(http.StatusNoContent) })
	for i, want := range []int{http.StatusNoContent, http.StatusNoContent, http.StatusTooManyRequests} {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = "192.0.2.10:1234"
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("request %d: got %d, want %d", i+1, w.Code, want)
		}
		if i == 2 && w.Header().Get("Retry-After") == "" {
			t.Fatal("429 response must include Retry-After")
		}
	}
}

func TestIPRateLimiterSeparatesPeersAndDoesNotTrustForwardedHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)
	limiter := newIPRateLimiter(1, time.Minute)
	r := gin.New()
	r.GET("/", limiter.middleware(), func(c *gin.Context) { c.Status(http.StatusNoContent) })
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = []string{"192.0.2.10:1234", "192.0.2.11:1234"}[i]
		req.Header.Set("X-Forwarded-For", "198.51.100.99")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusNoContent {
			t.Fatalf("peer %d: got %d, want 204", i, w.Code)
		}
	}
}


func TestRateLimitClientIPUsesForwardedChainOnlyFromTrustedProxy(t *testing.T) {
    gin.SetMode(gin.TestMode)
    trusted := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}
    req := httptest.NewRequest(http.MethodGet, "/", nil)
    req.RemoteAddr = "10.0.0.2:443"
    req.Header.Set("X-Forwarded-For", "198.51.100.25, 10.0.0.1")
    c, _ := gin.CreateTestContext(httptest.NewRecorder())
    c.Request = req
    if got := rateLimitClientIP(c, trusted); got != "198.51.100.25" {
        t.Fatalf("trusted proxy chain resolved to %q", got)
    }
}

func TestRateLimitClientIPIgnoresSpoofedForwardedHeaderFromUntrustedPeer(t *testing.T) {
    gin.SetMode(gin.TestMode)
    trusted := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}
    req := httptest.NewRequest(http.MethodGet, "/", nil)
    req.RemoteAddr = "198.51.100.10:443"
    req.Header.Set("X-Forwarded-For", "203.0.113.99")
    c, _ := gin.CreateTestContext(httptest.NewRecorder())
    c.Request = req
    if got := rateLimitClientIP(c, trusted); got != "198.51.100.10" {
        t.Fatalf("untrusted forwarded header changed client identity to %q", got)
    }
}
