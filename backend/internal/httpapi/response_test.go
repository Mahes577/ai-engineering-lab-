package httpapi

import (
 "net/http"
 "net/http/httptest"
 "testing"
 "github.com/gin-gonic/gin"
)

func TestSecurityHeaders(t *testing.T) {
 gin.SetMode(gin.TestMode)
 r:=gin.New()
 r.Use(securityHeaders())
 r.GET("/health",func(c *gin.Context){c.Status(http.StatusNoContent)})
 w:=httptest.NewRecorder()
 r.ServeHTTP(w,httptest.NewRequest(http.MethodGet,"/health",nil))
 for name,want:=range map[string]string{
  "X-Content-Type-Options":"nosniff",
  "X-Frame-Options":"DENY",
  "Referrer-Policy":"strict-origin-when-cross-origin",
  "Permissions-Policy":"camera=(), microphone=(), geolocation=()",
  "Cross-Origin-Opener-Policy":"same-origin",
 } {if got:=w.Header().Get(name);got!=want{t.Errorf("%s=%q want %q",name,got,want)}}
}
