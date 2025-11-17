package main

import (
    "context"
    "log"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"
    "qa-service/internal/config"
    "qa-service/internal/database"
    "qa-service/internal/handler"
    "qa-service/internal/middleware"
    "qa-service/internal/repository"
    "qa-service/internal/service"
    "qa-service/pkg/logger"
)

func main() {

    cfg, err := config.Load()
    if err != nil {
        log.Fatalf("Failed to load config: %v", err)
    }

    log := logger.New(cfg.LogLevel)

    db, err := database.NewDB(cfg)
    if err != nil {
        log.Fatal().Err(err).Msg("Failed to connect to database")
    }

    questionRepo := repository.NewQuestionRepository(db)
    answerRepo := repository.NewAnswerRepository(db)

    questionService := service.NewQuestionService(questionRepo)
    answerService := service.NewAnswerService(answerRepo, questionRepo)

    questionHandler := handler.NewQuestionHandler(questionService, questionService)
    answerHandler := handler.NewAnswerHandler(answerService, answerService)

    router := handler.NewRouter()
    
    router.AddRoute(`^/questions$`, questionHandler, http.MethodGet, http.MethodPost)
    router.AddRoute(`^/questions/\d+$`, questionHandler, http.MethodGet, http.MethodDelete)
    router.AddRoute(`^/questions/\d+/answers$`, answerHandler, http.MethodPost)
    router.AddRoute(`^/answers/\d+$`, answerHandler, http.MethodGet, http.MethodDelete)

    handler := middleware.CORSMiddleware(
        middleware.LoggingMiddleware(log)(router),
    )

    server := &http.Server{
        Addr:         ":" + cfg.ServerPort,
        Handler:      handler,
        ReadTimeout:  15 * time.Second,
        WriteTimeout: 15 * time.Second,
        IdleTimeout:  60 * time.Second,
    }

    go func() {
        log.Info().Str("port", cfg.ServerPort).Msg("Starting server")
        if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatal().Err(err).Msg("Failed to start server")
        }
    }()

    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit
    log.Info().Msg("Shutting down server...")

    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

    if err := server.Shutdown(ctx); err != nil {
        log.Error().Err(err).Msg("Server forced to shutdown")
    }

    log.Info().Msg("Server exited")
}