package config
import "testing"
const k1="3031323334353637383961626364656630313233343536373839616263646566"
const k2="6665646362613938373635343332313066656463626139383736353433323130"
func validEnv(t *testing.T){t.Helper();t.Setenv("API_PORT","8080");t.Setenv("APP_ENV","test");t.Setenv("LOG_LEVEL","info");t.Setenv("DATABASE_URL","postgres://test:test@localhost:5432/test?sslmode=disable");t.Setenv("JWT_ACTIVE_KID","v2");t.Setenv("JWT_SIGNING_KEYS_JSON",`{"v1":"`+k1+`","v2":"`+k2+`"}`);t.Setenv("ACCESS_TOKEN_TTL","15m");t.Setenv("REFRESH_TOKEN_TTL","720h")}
func TestLoadValidConfiguration(t *testing.T){validEnv(t);c,e:=Load();if e!=nil{t.Fatal(e)};if c.JWTActiveKeyID!="v2"||len(c.JWTVerificationKeys)!=2{t.Fatalf("unexpected keyring: %+v",c)}}
func TestLoadRejectsMissingDatabaseURL(t *testing.T){validEnv(t);t.Setenv("DATABASE_URL","");if _,e:=Load();e==nil{t.Fatal("expected DATABASE_URL validation error")}}
func TestLoadRejectsMissingActiveKey(t *testing.T){validEnv(t);t.Setenv("JWT_ACTIVE_KID","");if _,e:=Load();e==nil{t.Fatal("expected missing active key error")}}
func TestLoadRejectsUnknownActiveKey(t *testing.T){validEnv(t);t.Setenv("JWT_ACTIVE_KID","unknown");if _,e:=Load();e==nil{t.Fatal("expected unknown active key error")}}
func TestLoadRejectsShortKey(t *testing.T){validEnv(t);t.Setenv("JWT_SIGNING_KEYS_JSON",`{"v2":"abcd"}`);if _,e:=Load();e==nil{t.Fatal("expected short key error")}}
func TestLoadRejectsInvalidLogLevel(t *testing.T){validEnv(t);t.Setenv("LOG_LEVEL","verbose");if _,e:=Load();e==nil{t.Fatal("expected LOG_LEVEL validation error")}}

func TestLoadRejectsInvalidPort(t *testing.T){for _,port:=range []string{"0","65536","abc","-1"}{t.Run(port,func(t *testing.T){validEnv(t);t.Setenv("API_PORT",port);if _,err:=Load();err==nil{t.Fatalf("expected invalid port %q to fail",port)}})}}

func TestProductionRequiresSMTPAndHTTPSVerificationDelivery(t *testing.T) {
    validEnv(t)
    t.Setenv("APP_ENV", "production")
    t.Setenv("DATABASE_URL", "postgres://test:test@db.example.test:5432/test?sslmode=verify-full")
    t.Setenv("APP_BASE_URL", "https://app.example.test")
    t.Setenv("SMTP_HOST", "")
    t.Setenv("SMTP_FROM", "")
    if _, err := Load(); err == nil { t.Fatal("production must reject missing SMTP configuration") }

    t.Setenv("SMTP_HOST", "smtp.example.test")
    t.Setenv("SMTP_FROM", "AI Engineering Lab <no-reply@example.test>")
    if _, err := Load(); err != nil { t.Fatalf("valid production SMTP config rejected: %v", err) }
}

func TestLoadRejectsIncompleteSMTPCredentials(t *testing.T) {
    validEnv(t)
    t.Setenv("SMTP_USERNAME", "mailer")
    t.Setenv("SMTP_PASSWORD", "")
    if _, err := Load(); err == nil { t.Fatal("incomplete SMTP credentials must be rejected") }
}

func TestLoadRejectsInvalidSMTPPort(t *testing.T) {
    validEnv(t)
    t.Setenv("SMTP_PORT", "70000")
    if _, err := Load(); err == nil { t.Fatal("invalid SMTP port must be rejected") }
}


func TestLoadTrustedProxyCIDRs(t *testing.T) {
    validEnv(t)
    t.Setenv("TRUSTED_PROXY_CIDRS", "10.0.0.0/8, 2001:db8:1234::/48")
    c, err := Load()
    if err != nil { t.Fatal(err) }
    if len(c.TrustedProxyCIDRs) != 2 { t.Fatalf("expected 2 trusted proxy CIDRs, got %d", len(c.TrustedProxyCIDRs)) }
}

func TestLoadRejectsInvalidTrustedProxyCIDR(t *testing.T) {
    validEnv(t)
    t.Setenv("TRUSTED_PROXY_CIDRS", "not-a-cidr")
    if _, err := Load(); err == nil { t.Fatal("invalid trusted proxy CIDR must be rejected") }
}
