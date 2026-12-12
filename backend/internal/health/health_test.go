package health
import("net/http";"net/http/httptest";"testing";"github.com/gin-gonic/gin")
func TestHealthEndpoint(t *testing.T){gin.SetMode(gin.TestMode);r:=gin.New();Register(r);w:=httptest.NewRecorder();r.ServeHTTP(w,httptest.NewRequest(http.MethodGet,"/health",nil));if w.Code!=http.StatusOK{t.Fatalf("status %d",w.Code)};if w.Body.String()!=`{"status":"ok"}`{t.Fatalf("body %s",w.Body.String())}}
