package config
import("fmt";"os")
type Config struct{Port,Environment,LogLevel string}
func Load()(Config,error){c:=Config{get("API_PORT","8080"),get("APP_ENV","development"),get("LOG_LEVEL","info")};if c.Port==""{return Config{},fmt.Errorf("API_PORT must not be empty")};switch c.Environment{case "development","test","production":default:return Config{},fmt.Errorf("invalid APP_ENV")};switch c.LogLevel{case "debug","info","warn","error":default:return Config{},fmt.Errorf("invalid LOG_LEVEL")};return c,nil}
func get(k,d string)string{if v:=os.Getenv(k);v!=""{return v};return d}
