package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/example/distbench/load-generator/internal/config"
	"github.com/example/distbench/load-generator/internal/orchestrator"
	"github.com/example/distbench/shared/metrics"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	// Setup logger
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	if os.Getenv("LOG_LEVEL") == "debug" {
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	} else {
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
	}

	cfg := config.LoadEnv()
	logger := log.With().Str("service", "load-generator").Logger()

	// Redis connection
	redisClient := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Test Redis connection
	if err := redisClient.Ping(ctx).Err(); err != nil {
		logger.Fatal().Err(err).Msg("redis connection failed")
	}

	metricsPublisher := metrics.NewPublisher(redisClient, logger)

	// Orchestrator manages bot fleet
	orch := orchestrator.New(metricsPublisher, cfg, logger)

	// HTTP API
	router := gin.New()
	router.Use(gin.Recovery())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Start load test for a submission
	router.POST("/test/start", func(c *gin.Context) {
		var req struct {
			SubmissionID string `json:"submission_id"`
			Endpoint     string `json:"endpoint"`
			BotCount     int    `json:"bot_count"`
			Duration     int    `json:"duration"` // seconds
			Protocol     string `json:"protocol"`
		}

		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		runID := orch.StartTest(ctx, req.SubmissionID, req.Endpoint, req.BotCount, req.Duration, req.Protocol)
		c.JSON(http.StatusAccepted, gin.H{"run_id": runID})
	})

	// Stop a running test
	router.POST("/test/stop/:runID", func(c *gin.Context) {
		runID := c.Param("runID")
		orch.StopTest(runID)
		c.JSON(http.StatusOK, gin.H{"status": "stopped"})
	})

	// Get test status
	router.GET("/test/:runID", func(c *gin.Context) {
		runID := c.Param("runID")
		status := orch.GetTestStatus(runID)
		c.JSON(http.StatusOK, status)
	})

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Port),
		Handler: router,
	}

	go func() {
		logger.Info().Int("port", cfg.Port).Msg("starting server")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal().Err(err).Msg("server failed")
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info().Msg("shutting down")

	ctx, cancel = context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error().Err(err).Msg("server shutdown")
	}

	redisClient.Close()
}
