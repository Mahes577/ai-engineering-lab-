package main
import("context";"errors";"net/http";"os";"os/signal";"syscall";"time"
 "github.com/Mahes577/ai-engineering-lab-/backend/internal/config"
 "github.com/Mahes577/ai-engineering-lab-/backend/internal/database"
 "github.com/Mahes577/ai-engineering-lab-/backend/internal/health"
 "github.com/Mahes577/ai-engineering-lab-/backend/internal/httpapi"
 "github.com/Mahes577/ai-engineering-lab-/backend/internal/logger")
func main(){cfg,err:=config.Load();if err!=nil{panic(err)};log:=logger.New(cfg.LogLevel);ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second);pool,err:=database.NewPool(ctx,cfg.DatabaseURL);cancel();if err!=nil{log.Error("database connection failed","error",err);os.Exit(1)};defer pool.Close()
 router:=httpapi.NewRouter(cfg,pool,log);health.Register(router)
 server:=&http.Server{Addr:":"+cfg.Port,Handler:router,ReadHeaderTimeout:5*time.Second,ReadTimeout:15*time.Second,WriteTimeout:30*time.Second,IdleTimeout:60*time.Second}
 go func(){log.Info("http server starting","port",cfg.Port,"environment",cfg.Environment);if e:=server.ListenAndServe();e!=nil&&!errors.Is(e,http.ErrServerClosed){log.Error("http server failed","error",e);os.Exit(1)}}()
 stop:=make(chan os.Signal,1);signal.Notify(stop,syscall.SIGINT,syscall.SIGTERM);<-stop;shutdownCtx,shutdownCancel:=context.WithTimeout(context.Background(),10*time.Second);defer shutdownCancel();if e:=server.Shutdown(shutdownCtx);e!=nil{log.Error("graceful shutdown failed","error",e);_ = server.Close()};log.Info("server stopped")}
