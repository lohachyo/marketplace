package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"marketplace/internal/config"
	"marketplace/internal/handler"
	"marketplace/internal/pkg/jwtutil"
	"marketplace/internal/service"
	"marketplace/internal/storage"
	"marketplace/internal/store"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Database
	pool, err := store.NewPool(ctx, cfg.Database.DSN())
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()
	log.Println("connected to database")

	// MinIO
	minioStore, err := storage.NewMinIO(
		cfg.MinIO.Endpoint,
		cfg.MinIO.AccessKey,
		cfg.MinIO.SecretKey,
		cfg.MinIO.Bucket,
		cfg.MinIO.PublicURL,
		cfg.MinIO.UseSSL,
	)
	if err != nil {
		log.Fatalf("failed to connect to minio: %v", err)
	}
	log.Println("connected to minio")

	// Stores
	userStore := store.NewUserStore(pool)
	productStore := store.NewProductStore(pool)
	categoryStore := store.NewCategoryStore(pool)

	// JWT
	jwtMgr := jwtutil.NewManager(
		cfg.JWT.Secret,
		cfg.JWT.Secret+"-refresh",
		cfg.JWT.AccessDuration,
		cfg.JWT.RefreshDuration,
	)

	// Services
	authSvc := service.NewAuthService(userStore, jwtMgr)
	userSvc := service.NewUserService(userStore)
	productSvc := service.NewProductService(productStore)

	// Router
	router := handler.NewRouter(jwtMgr, authSvc, userSvc, productSvc, categoryStore, minioStore)

	// Server
	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("server starting on port %s", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down server...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("server shutdown error: %v", err)
	}
	log.Println("server stopped")
}