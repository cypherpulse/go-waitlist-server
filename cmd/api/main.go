package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"waitlistbackend/internal/config"
	"waitlistbackend/internal/repository"
	"waitlistbackend/internal/service"
	"waitlistbackend/internal/transport/http/handlers"
	"waitlistbackend/internal/transport/http/middleware"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("config load failed", slog.String("error", err.Error()))
		os.Exit(1)
	}

	mongoClient, err := connectMongo(cfg, logger)
	if err != nil {
		logger.Error("mongo connect failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = mongoClient.Disconnect(ctx)
	}()

	waitlistRepo := repository.NewWaitlistRepository(mongoClient, cfg.DBName)
	if err := waitlistRepo.EnsureIndexes(context.Background()); err != nil {
		logger.Error("mongo index ensure failed", slog.String("error", err.Error()))
		os.Exit(1)
	}

	waitlistService := service.NewWaitlistService(waitlistRepo)
	waitlistHandler := handlers.NewWaitlistHandler(waitlistService, logger)
	healthHandler := handlers.NewHealthHandler(mongoClient, logger)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", healthHandler.Handle)
	mux.HandleFunc("/api/waitlist", waitlistHandler.Handle)

	h := middleware.Chain(mux,
		middleware.CORS(cfg.AllowedOrigins),
		middleware.BodyLimit(cfg.MaxBodyBytes),
		middleware.Timeout(cfg.RequestTimeout),
		middleware.RateLimit(cfg.RateLimitRPS, cfg.RateLimitBurst),
		middleware.RequestLogger(logger),
	)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		logger.Info("server started", slog.String("port", cfg.Port))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server error", slog.String("error", err.Error()))
		}
	}()

	<-stop
	logger.Info("shutdown initiated")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("server shutdown failed", slog.String("error", err.Error()))
	}
}

func connectMongo(cfg config.Config, logger *slog.Logger) (*mongo.Client, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOpts := options.Client().ApplyURI(cfg.MongoURI)
	clientOpts.SetMaxPoolSize(cfg.MongoMaxPoolSize)
	client, err := mongo.Connect(clientOpts)
	if err != nil {
		return nil, err
	}
	if err := client.Ping(ctx, nil); err != nil {
		_ = client.Disconnect(ctx)
		return nil, err
	}
	logger.Info("mongo connected")
	return client, nil
}
