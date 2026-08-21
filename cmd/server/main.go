package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"company-okr-system/internal/app"
	"company-okr-system/internal/config"
	"company-okr-system/internal/handler"
	"company-okr-system/internal/logger"
	"company-okr-system/internal/pkg/authutil"
	"company-okr-system/internal/realtime"
	"company-okr-system/internal/repository/sqlite"
	"company-okr-system/internal/scheduler"
	"company-okr-system/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("load config: %v\n", err)
		os.Exit(1)
	}
	log, err := logger.New(cfg.Log.Level, cfg.Log.Output, cfg.App.Env)
	if err != nil {
		fmt.Printf("init logger: %v\n", err)
		os.Exit(1)
	}
	defer log.Sync()

	// 数据库
	if err := os.MkdirAll("./data", 0o755); err != nil {
		log.Fatal("mkdir data", zap.Error(err))
	}
	if err := os.MkdirAll("./logs", 0o755); err != nil {
		log.Fatal("mkdir logs", zap.Error(err))
	}
	db, err := sqlite.Open(cfg.Database.DSN)
	if err != nil {
		log.Fatal("init db", zap.Error(err))
	}
	repo := sqlite.New(db)

	// 种子数据
	seeder := app.NewSeeder(repo)
	if err := seeder.SeedIfEmpty(context.Background()); err != nil {
		log.Error("seed failed", zap.Error(err))
	}

	// 实时通信 Hub
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	hub := realtime.NewHub(log)
	go hub.Run(ctx)

	// 端口适配
	jwtAdapter := service.NewJWTAdapter(authutil.NewJWTManager(cfg.JWT.Secret, cfg.JWT.Issuer, cfg.JWT.ExpireHours))
	notifier := realtime.NewNotifier(hub)

	svcs := service.New(repo, service.Deps{
		JWT: jwtAdapter, Password: service.PasswordAdapter{},
		Audit: service.NewAuditAdapter(repo), Notifier: notifier, Repo: repo,
	})

	// 定时任务
	sched := scheduler.New(log)
	sched.Start(ctx, repo, notifier)

	if cfg.App.Env != "prod" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	// handler 装配
	router := app.NewRouter(app.RouterDeps{
		Auth:      handler.NewAuthHandler(svcs.Auth),
		Period:    handler.NewPeriodHandler(svcs.Period),
		Objective: handler.NewObjectiveHandler(svcs.Objective),
		KR:        handler.NewKRHandler(svcs.KR),
		Comment:   handler.NewCommentHandler(svcs.Comment),
		Like:      handler.NewLikeHandler(svcs.Like),
		Dashboard: handler.NewDashboardHandler(svcs.Dashboard),
		Review:    handler.NewReviewHandler(svcs.Review, svcs.Objective, repo, cfg, log),
		Activity:  handler.NewActivityHandler(svcs.Activity),
		Org:       handler.NewOrgHandler(svcs.Org),
		Export:    handler.NewExportHandler(svcs.Dashboard),
		Hub:       hub,
		JWT:       jwtAdapter,
	})

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
	}

	go func() {
		log.Info("server starting", zap.Int("port", cfg.Server.Port), zap.String("env", cfg.App.Env))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("server failed", zap.Error(err))
		}
	}()

	// 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info("shutting down...")
	sched.Stop()
	shutCtx, shutCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutCancel()
	if err := srv.Shutdown(shutCtx); err != nil {
		log.Error("server shutdown error", zap.Error(err))
	}
	// 停止 Hub：cancel 触发 Run 返回，hub.Stop 幂等地排空残留连接并等待
	// 事件循环退出，避免重复启停后 goroutine/连接资源无法收敛。
	cancel()
	hub.Stop()
	if err := repo.Close(); err != nil {
		log.Error("db close error", zap.Error(err))
	}
	log.Info("server stopped")
}
