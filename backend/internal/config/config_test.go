package config
import "testing"
func validEnv(t *testing.T){t.Helper();t.Setenv("API_PORT","8080");t.Setenv("APP_ENV","test");t.Setenv("LOG_LEVEL","info");t.Setenv("DATABASE_URL","postgres://test:test@localhost:5432/test?sslmode=disable");t.Setenv("JWT_SECRET","0123456789abcdef0123456789abcdef");t.Setenv("ACCESS_TOKEN_TTL","15m");t.Setenv("REFRESH_TOKEN_TTL","720h")}
func TestLoadValidConfiguration(t *testing.T){validEnv(t);c,e:=Load();if e!=nil{t.Fatal(e)};if c.Port!="8080"||c.AccessTokenTTL.String()!="15m0s"{t.Fatalf("unexpected config: %+v",c)}}
func TestLoadRejectsMissingDatabaseURL(t *testing.T){validEnv(t);t.Setenv("DATABASE_URL","");if _,e:=Load();e==nil{t.Fatal("expected DATABASE_URL validation error")}}
func TestLoadRejectsShortJWTSecret(t *testing.T){validEnv(t);t.Setenv("JWT_SECRET","short");if _,e:=Load();e==nil{t.Fatal("expected JWT_SECRET validation error")}}
func TestLoadRejectsInvalidLogLevel(t *testing.T){validEnv(t);t.Setenv("LOG_LEVEL","verbose");if _,e:=Load();e==nil{t.Fatal("expected LOG_LEVEL validation error")}}
