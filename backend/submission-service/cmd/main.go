package main

import (
    "context"
    "database/sql"
    "fmt"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/example/distbench/submission-service/internal/api"
    "github.com/example/distbench/submission-service/internal/config"
    "github.com/example/distbench/submission-service/internal/docker"
    "github.com/example/distbench/submission-service/internal/logger"
    "github.com/example/distbench/submission-service/internal/store"

    "github.com/gin-gonic/gin"
    _ "github.com/lib/pq"
)

func main() {
    cfg := config.LoadEnv()
    log := logger.New(cfg.LogLevel)

    db, err := sql.Open("postgres", cfg.PostgresDSN)
    if err != nil {
        log.Fatal().Err(err).Msg("connecting to postgres")
    }
    defer db.Close()

    if err := db.Ping(); err != nil {
        log.Fatal().Err(err).Msg("ping postgres")
    }

    store := store.New(db, log)
    if err := store.Migrate(); err != nil {
        log.Fatal().Err(err).Msg("migrate")
    }

    dockerMgr, err := docker.NewManager(ctxBackground(), cfg.DockerAPIVersion)
    if err != nil {
        log.Fatal().Err(err).Msg("docker client")
    }

    router := gin.New()
    router.Use(gin.Recovery())

    api.RegisterRoutes(router, store, dockerMgr, log)

    srv := &http.Server{
        Addr:    fmt.Sprintf(":%d", cfg.Port),
        Handler: router,
    }

    go func() {
        log.Info().Int("port", cfg.Port).Msg("starting server")
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatal().Err(err).Msg("server failed")
        }
    }()

    // graceful shutdown
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit
    log.Info().Msg("shutting down")
    ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
    defer cancel()
    if err := srv.Shutdown(ctx); err != nil {
        log.Error().Err(err).Msg("server shutdown")
    }
}

func ctxBackground() context.Context { return context.Background() }
