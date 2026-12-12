package httpapi

import (
 "net/http"
 "net/http/httptest"
 "testing"
 "time"

 "github.com/Mahes577/ai-engineering-lab-/backend/internal/auth"
 "github.com/gin-gonic/gin"
 "github.com/google/uuid"
 "github.com/golang-jwt/jwt/v5"
)

func TestAuthMiddlewareRejectsMissingAndInvalidTokens(t *testing.T) {
 gin.SetMode(gin.TestMode)
 service:=auth.NewService(nil,[]byte("0123456789abcdef0123456789abcdef"),15*time.Minute,24*time.Hour)
 r:=gin.New()
 r.GET("/protected",authMiddleware(service),func(c *gin.Context){c.Status(http.StatusNoContent)})
 for _,header:=range []string{"","Basic abc","Bearer not-a-jwt"} {
  req:=httptest.NewRequest(http.MethodGet,"/protected",nil)
  req.Header.Set("Authorization",header)
  w:=httptest.NewRecorder()
  r.ServeHTTP(w,req)
  if w.Code!=http.StatusUnauthorized {t.Fatalf("header %q: got %d",header,w.Code)}
 }
}

func TestAuthMiddlewareAcceptsValidAccessToken(t *testing.T) {
 gin.SetMode(gin.TestMode)
 secret:=[]byte("0123456789abcdef0123456789abcdef")
 service:=auth.NewService(nil,secret,15*time.Minute,24*time.Hour)
 uid:=uuid.New()
 claims:=auth.Claims{TokenType:"access",RegisteredClaims:jwt.RegisteredClaims{
  Issuer:"ai-engineering-lab",Subject:uid.String(),ID:uuid.NewString(),
  IssuedAt:jwt.NewNumericDate(time.Now()),ExpiresAt:jwt.NewNumericDate(time.Now().Add(time.Minute)),
 }}
 signed:=jwt.NewWithClaims(jwt.SigningMethodHS256,claims)
 signed.Header["kid"]="legacy"
 token,err:=signed.SignedString(secret)
 if err!=nil {t.Fatal(err)}
 r:=gin.New()
 r.GET("/protected",authMiddleware(service),func(c *gin.Context){if currentUser(c)!=uid{t.Errorf("unexpected authenticated user")};c.Status(http.StatusNoContent)})
 req:=httptest.NewRequest(http.MethodGet,"/protected",nil)
 req.Header.Set("Authorization","Bearer "+token)
 w:=httptest.NewRecorder()
 r.ServeHTTP(w,req)
 if w.Code!=http.StatusNoContent {t.Fatalf("got %d, want 204",w.Code)}
}
