package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"golang.org/x/time/rate"

	"github.com/ali-samuel/ally/internal/handler"
	"github.com/ali-samuel/ally/internal/middleware"
	repodb "github.com/ali-samuel/ally/internal/repository/db"
	"github.com/ali-samuel/ally/internal/service"
	"github.com/ali-samuel/ally/pkg/config"
	"github.com/ali-samuel/ally/pkg/database"
)

func main() {
	cfg := config.Load()

	if strings.EqualFold(strings.TrimSpace(cfg.AppEnv), "production") &&
		len(strings.TrimSpace(cfg.JWTSecret)) < 32 {
		log.Fatal("JWT_SECRET must contain at least 32 characters in production")
	}
	db, err := database.New(database.Config{
		Host:        cfg.DBHost,
		Port:        cfg.DBPort,
		User:        cfg.DBUser,
		Password:    cfg.DBPassword,
		Name:        cfg.DBName,
		SSLMode:     cfg.DBSSLMode,
		DatabaseURL: cfg.DatabaseURL,
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
	log.Println("Database connection established")

	queries := repodb.New(db)
	activitySvc := service.NewActivityService(queries)
	authSvc := service.NewAuthService(queries, cfg.JWTSecret)
	workspaceSvc := service.NewWorkspaceService(db, queries)
	projectSvc := service.NewProjectService(queries)
	issueSvc := service.NewIssueService(queries, activitySvc)
	sprintSvc := service.NewSprintService(queries)
	labelSvc := service.NewLabelService(queries)
	commentSvc := service.NewCommentService(queries)

	authHandler := handler.NewAuthHandler(authSvc)
	workspaceHandler := handler.NewWorkspaceHandler(workspaceSvc)
	projectHandler := handler.NewProjectHandler(projectSvc)
	issueHandler := handler.NewIssueHandler(issueSvc, activitySvc)
	sprintHandler := handler.NewSprintHandler(sprintSvc)
	labelHandler := handler.NewLabelHandler(labelSvc)
	commentHandler := handler.NewCommentHandler(commentSvc)

	limiter := middleware.NewRateLimiter(rate.Limit(10), 20)

	r := handler.NewRouter(
		authHandler,
		workspaceHandler,
		projectHandler,
		issueHandler,
		sprintHandler,
		labelHandler,
		commentHandler,
		cfg.JWTSecret,
		limiter,
	)

	addr := fmt.Sprintf(":%s", cfg.AppPort)
	srv := &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("Ally server starting on %s (env: %s)", addr, cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server stopped cleanly")
}
