package config
import "testing"
func TestLoadDefaults(t *testing.T){t.Setenv("API_PORT","");t.Setenv("APP_ENV","");t.Setenv("LOG_LEVEL","");c,e:=Load();if e!=nil{t.Fatal(e)};if c.Port!="8080"||c.Environment!="development"||c.LogLevel!="info"{t.Fatalf("bad defaults: %+v",c)}}
func TestInvalidLogLevel(t *testing.T){t.Setenv("LOG_LEVEL","verbose");if _,e:=Load();e==nil{t.Fatal("expected error")}}
func TestInvalidEnvironment(t *testing.T){t.Setenv("APP_ENV","staging-ish");if _,e:=Load();e==nil{t.Fatal("expected error")}}
