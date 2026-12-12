package config

import (
    "encoding/hex"
    "encoding/json"
    "fmt"
    "net/netip"
    "net/url"
    "os"
    "regexp"
    "strings"
    "strconv"
    "time"
)

type Config struct {
    Port, Environment, LogLevel, DatabaseURL string
    JWTActiveKeyID string
    JWTVerificationKeys map[string][]byte
    AccessTokenTTL, RefreshTokenTTL time.Duration
    SMTPHost, SMTPPort, SMTPUsername, SMTPPassword, SMTPFrom, AppBaseURL string
    TrustedProxyCIDRs []netip.Prefix
}

var keyIDPattern = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

func Load() (Config, error) {
    c := Config{
        Port: value("API_PORT", "8080"),
        Environment: value("APP_ENV", "development"),
        LogLevel: value("LOG_LEVEL", "info"),
        DatabaseURL: os.Getenv("DATABASE_URL"),
        SMTPHost: os.Getenv("SMTP_HOST"),
        SMTPPort: value("SMTP_PORT", "587"),
        SMTPUsername: os.Getenv("SMTP_USERNAME"),
        SMTPPassword: os.Getenv("SMTP_PASSWORD"),
        SMTPFrom: os.Getenv("SMTP_FROM"),
        AppBaseURL: value("APP_BASE_URL", "http://localhost:3000"),
    }
    port, portErr := strconv.Atoi(c.Port)
    if portErr != nil || port < 1 || port > 65535 { return Config{}, fmt.Errorf("API_PORT must be a number between 1 and 65535") }
    switch c.Environment { case "development", "test", "production": default: return Config{}, fmt.Errorf("invalid APP_ENV") }
    switch c.LogLevel { case "debug", "info", "warn", "error": default: return Config{}, fmt.Errorf("invalid LOG_LEVEL") }
    databaseURL, err := url.Parse(c.DatabaseURL)
    if err != nil || (databaseURL.Scheme != "postgres" && databaseURL.Scheme != "postgresql") || databaseURL.Host == "" {
        return Config{}, fmt.Errorf("DATABASE_URL must be a valid PostgreSQL URL")
    }
    if rawTrustedProxies := strings.TrimSpace(os.Getenv("TRUSTED_PROXY_CIDRS")); rawTrustedProxies != "" {
        for _, item := range strings.Split(rawTrustedProxies, ",") {
            prefix, parseErr := netip.ParsePrefix(strings.TrimSpace(item))
            if parseErr != nil {
                return Config{}, fmt.Errorf("TRUSTED_PROXY_CIDRS contains an invalid CIDR")
            }
            c.TrustedProxyCIDRs = append(c.TrustedProxyCIDRs, prefix.Masked())
        }
    }
    c.JWTActiveKeyID = os.Getenv("JWT_ACTIVE_KID")
    raw := os.Getenv("JWT_SIGNING_KEYS_JSON")
    if c.JWTActiveKeyID == "" || !keyIDPattern.MatchString(c.JWTActiveKeyID) || raw == "" {
        return Config{}, fmt.Errorf("JWT_ACTIVE_KID and JWT_SIGNING_KEYS_JSON are required")
    }
    encoded := map[string]string{}
    if err = json.Unmarshal([]byte(raw), &encoded); err != nil || len(encoded) == 0 {
        return Config{}, fmt.Errorf("JWT_SIGNING_KEYS_JSON must be a non-empty JSON object")
    }
    c.JWTVerificationKeys = make(map[string][]byte, len(encoded))
    for id, value := range encoded {
        if !keyIDPattern.MatchString(id) { return Config{}, fmt.Errorf("invalid JWT key ID") }
        key, decodeErr := hex.DecodeString(value)
        if decodeErr != nil || len(key) < 32 { return Config{}, fmt.Errorf("each JWT key must be hex-encoded and at least 32 bytes") }
        c.JWTVerificationKeys[id] = key
    }
    if _, ok := c.JWTVerificationKeys[c.JWTActiveKeyID]; !ok {
        return Config{}, fmt.Errorf("JWT_ACTIVE_KID must exist in JWT_SIGNING_KEYS_JSON")
    }
    c.AccessTokenTTL, err = time.ParseDuration(value("ACCESS_TOKEN_TTL", "15m"))
    if err != nil || c.AccessTokenTTL < time.Minute || c.AccessTokenTTL > time.Hour {
        return Config{}, fmt.Errorf("ACCESS_TOKEN_TTL must be between 1m and 1h")
    }
    c.RefreshTokenTTL, err = time.ParseDuration(value("REFRESH_TOKEN_TTL", "720h"))
    if err != nil || c.RefreshTokenTTL < time.Hour || c.RefreshTokenTTL > 90*24*time.Hour {
        return Config{}, fmt.Errorf("REFRESH_TOKEN_TTL must be between 1h and 90d")
    }
    smtpPort, portErr := strconv.Atoi(c.SMTPPort)
    if portErr != nil || smtpPort < 1 || smtpPort > 65535 { return Config{}, fmt.Errorf("SMTP_PORT must be a valid TCP port") }
    if (c.SMTPUsername == "") != (c.SMTPPassword == "") { return Config{}, fmt.Errorf("SMTP_USERNAME and SMTP_PASSWORD must be configured together") }
    if c.SMTPHost != "" && c.SMTPFrom == "" { return Config{}, fmt.Errorf("SMTP_FROM is required when SMTP_HOST is configured") }
    appURL, urlErr := url.ParseRequestURI(c.AppBaseURL)
    if urlErr != nil || (appURL.Scheme != "http" && appURL.Scheme != "https") || appURL.Host == "" {
        return Config{}, fmt.Errorf("APP_BASE_URL must be an absolute HTTP(S) URL")
    }
    if c.Environment == "production" {
        sslMode := databaseURL.Query().Get("sslmode")
        if sslMode != "require" && sslMode != "verify-ca" && sslMode != "verify-full" { return Config{}, fmt.Errorf("DATABASE_URL must enable TLS in production (sslmode=require, verify-ca, or verify-full)") }
        if c.SMTPHost == "" || c.SMTPFrom == "" { return Config{}, fmt.Errorf("SMTP_HOST and SMTP_FROM are required in production") }
        if appURL.Scheme != "https" { return Config{}, fmt.Errorf("APP_BASE_URL must use HTTPS in production") }
    }
    return c, nil
}

func value(key, fallback string) string {
    if value := os.Getenv(key); value != "" { return value }
    return fallback
}
