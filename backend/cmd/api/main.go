package main
import (
 "context"; "errors"; "net/http"; "os"; "os/signal"; "syscall"; "time"
 "github.com/Mahes577/ai-engineering-lab-/backend/internal/config"
 "github.com/Mahes577/ai-engineering-lab-/backend/internal/health"
 "github.com/Mahes577/ai-engineering-lab-/backend/internal/logger"
 "github.com/gin-gonic/gin"
)
func main(){
 cfg,err:=config.Load();if err!=nil{panic(err)};log:=logger.New(cfg.LogLevel)
 gin.SetMode(gin.ReleaseMode);r:=gin.New();r.Use(gin.Recovery());health.Register(r)
 s:=&http.Server{Addr:":"+cfg.Port,Handler:r,ReadHeaderTimeout:5*time.Second}
 go func(){log.Info("http server starting","port",cfg.Port);if e:=s.ListenAndServe();e!=nil&&!errors.Is(e,http.ErrServerClosed){log.Error("http server failed","error",e);os.Exit(1)}}()
 ch:=make(chan os.Signal,1);signal.Notify(ch,syscall.SIGINT,syscall.SIGTERM);<-ch
 ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second);defer cancel();if e:=s.Shutdown(ctx);e!=nil{log.Error("shutdown failed","error",e);_ = s.Close()};log.Info("server stopped")
}
