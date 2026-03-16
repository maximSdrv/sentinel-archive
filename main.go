package main

import (
	"context"
	"errors"
	"flag"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"connectrpc.com/connect"
	"connectrpc.com/grpcreflect"
	"github.com/caarlos0/env/v11"
	"github.com/opticoder/ctx-log/go/ctx_log"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"

	"sentinel-archive-api/internal/config"
	"sentinel-archive-api/internal/controllers"
	"sentinel-archive-api/internal/generated/api/proto/apiv1connect"
	"sentinel-archive-api/internal/handlers"
	"sentinel-archive-api/internal/middleware"
	"sentinel-archive-api/internal/services/database"
	"sentinel-archive-api/internal/services/retention"
	"sentinel-archive-api/internal/services/storage"
)

func initLogger(debug bool) {
	var cfg struct {
		LogLevel string `env:"LOG_LEVEL" envDefault:"info"`
	}
	_ = env.Parse(&cfg)

	level := ctx_log.Text2Level(cfg.LogLevel)
	_ = ctx_log.SetLogger(&ctx_log.Config{
		JSON:         !debug,
		Level:        level,
		MessageField: &[]string{"msg"}[0],
		LevelField:   &[]string{"level"}[0],
		TimeField:    &[]string{"time"}[0],
		CallerField:  &[]string{"scope"}[0],
	})
}

func main() {
	isDebugMode := flag.Bool("debug", false, "debug mode")
	flag.Parse()

	initLogger(*isDebugMode)
	logger := ctx_log.GetLogger(nil)

	if config.Error() != nil {
		logger.Fatal("Config: ", config.Error())
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	svcDb, err := database.New()
	if err != nil {
		logger.Fatal("Cannot init database: ", err.Error())
		return
	}

	retentionService := retention.New(svcDb, config.Archive.Retention)
	retentionService.ScheduleCleanup(ctx)
	defer retentionService.StopScheduler()

	svcStorage := storage_service.New(svcDb)

	ctrl := controllers.New(ctx, svcDb, svcStorage)
	h := handlers.NewHandlers(ctrl)

	interceptors := connect.WithInterceptors(
		middleware.NewLoggingInterceptor(),
		middleware.NewValidateInterceptor(),
	)

	router := http.NewServeMux()
	path, handler := apiv1connect.NewArchiveServiceHandler(h, interceptors)
	router.Handle(path, handler)
	path, handler = apiv1connect.NewAddToArchiveServiceHandler(h, interceptors)
	router.Handle(path, handler)

	if *isDebugMode {
		reflector := grpcreflect.NewStaticReflector(
			apiv1connect.ArchiveServiceName,
			apiv1connect.AddToArchiveServiceName,
		)
		router.Handle(grpcreflect.NewHandlerV1(reflector))
		router.Handle(grpcreflect.NewHandlerV1Alpha(reflector))
	}

	listen := config.General.ListenHost + ":" + config.General.ListenPort
	logger.Infof("Starting sentinel-archive at %s", listen)

	server := &http.Server{
		Addr:    listen,
		Handler: h2c.NewHandler(middleware.NewContentTypeHandler(router), &http2.Server{}),
	}

	serverErrors := make(chan error, 1)
	go func() {
		if err = server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	select {
	case <-ctx.Done():
		logger.Info("Shutdown signal received")
	case err = <-serverErrors:
		logger.Fatalf("Server error: %v", err)
	}

	stop()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err = server.Shutdown(shutdownCtx); err != nil {
		logger.Warnf("Shutdown timeout: %v", err)
		_ = server.Close()
	}

	logger.Info("Service exiting")
}
