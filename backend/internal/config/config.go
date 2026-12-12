package config

import (
 "fmt"
 "net/url"
 "os"
 "time"
)

type Config struct {
 Port string
 Environment string
 LogLevel string
 DatabaseURL string
 JWTSecret []byte
 AccessTokenTTL time.Duration
 RefreshTokenTTL time.Duration
}

func Load() (Config,error) {
 c:=Config{Port:value("API_PORT","8080"),Environment:value("APP_ENV","development"),LogLevel:value("LOG_LEVEL","info"),DatabaseURL:os.Getenv("DATABASE_URL"),JWTSecret:[]byte(os.Getenv("JWT_SECRET"))}
 if c.Port=="" { return Config{},fmt.Errorf("API_PORT must not be empty") }
 switch c.Environment {case "development","test","production":default:return Config{},fmt.Errorf("APP_ENV must be development, test, or production")}
 switch c.LogLevel {case "debug","info","warn","error":default:return Config{},fmt.Errorf("LOG_LEVEL must be debug, info, warn, or error")}
 u,err:=url.Parse(c.DatabaseURL)
 if err!=nil || (u.Scheme!="postgres" && u.Scheme!="postgresql") || u.Host=="" {return Config{},fmt.Errorf("DATABASE_URL must be a valid PostgreSQL URL")}
 if len(c.JWTSecret)<32 {return Config{},fmt.Errorf("JWT_SECRET must contain at least 32 bytes")}
 c.AccessTokenTTL,err=time.ParseDuration(value("ACCESS_TOKEN_TTL","15m"))
 if err!=nil || c.AccessTokenTTL<time.Minute || c.AccessTokenTTL>time.Hour {return Config{},fmt.Errorf("ACCESS_TOKEN_TTL must be between 1m and 1h")}
 c.RefreshTokenTTL,err=time.ParseDuration(value("REFRESH_TOKEN_TTL","720h"))
 if err!=nil || c.RefreshTokenTTL<time.Hour || c.RefreshTokenTTL>90*24*time.Hour {return Config{},fmt.Errorf("REFRESH_TOKEN_TTL must be between 1h and 90d")}
 return c,nil
}
func value(k,d string)string{if v:=os.Getenv(k);v!=""{return v};return d}
