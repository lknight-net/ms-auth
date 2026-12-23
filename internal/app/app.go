package app

import (
	"context"
	"fmt"
	"ms-auth/config"
	"ms-auth/internal/database"
	"ms-auth/internal/http/controller"
	"ms-auth/internal/jwt"
	"ms-auth/internal/logger"
	"ms-auth/internal/password"
	"ms-auth/internal/repository"
	"ms-auth/internal/server"
	"ms-auth/internal/service"
	"os/signal"
	"syscall"
	"time"
)

func Run(cfg *config.Config) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	customLogger := logger.NewLogger(cfg.Logger.Level)

	db, err := database.ParseConfig(cfg.Database.User, cfg.Database.Password, cfg.Database.Host, cfg.Database.Port, cfg.Database.DatabaseName)
	if err != nil {
		customLogger.ErrorContext(ctx, "app.go, failed to parse config", "error", err)
		return fmt.Errorf("app.go, failed to parse config: %w", err)
	}

	db.SetMinConns(cfg.Database.MinConns)
	db.SetMaxConns(cfg.Database.MaxConns)
	db.SetMaxLifeTime(cfg.Database.MaxLifeTime)
	db.SetMaxIdleTime(cfg.Database.MaxIdleConns)

	db, err = db.Run(ctx)
	if err != nil {
		customLogger.ErrorContext(ctx, "app.go, failed to run database", "error", err)
		return fmt.Errorf("app.go, failed to run database: %w", err)
	}
	defer db.Close()

	hashPassword := password.NewHashPasswordArgon(cfg.Argon.Time, cfg.Argon.Memory, cfg.Argon.Threads, cfg.Argon.KeyLength, cfg.Argon.SaltLength)
	jwtManager := jwt.NewJWTManager(cfg.JWT.Secret, cfg.JWT.AccessTokenExpired, cfg.JWT.RefreshTokenExpired)

	repositories := repository.NewRepositories(db.Pool, customLogger)
	services := service.NewServices(repositories, cfg.JWT.Secret, jwtManager, hashPassword, customLogger)
	controllers := controller.NewControllers(services, customLogger)

	rout := server.NewRouter(controllers, customLogger)

	httpServer := server.NewServer(cfg.Http.Port, rout)
	httpServer.SetIdleTimeout(cfg.Http.IdleTimeout)
	httpServer.SetReadTimeout(cfg.Http.ReadTimeout)
	httpServer.SetWriteTimeout(cfg.Http.WriteTimeout)

	serverErr := make(chan error, 1)

	go func() {
		serverErr <- httpServer.Run()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			customLogger.ErrorContext(shutdownCtx, "app.go, server is not shutdown", "error", err)
			return fmt.Errorf("app.go, server is not shutdown: %w", err)
		}

		return nil

	case err := <-serverErr:
		if err != nil {
			customLogger.Error("app.go, server is find error", "error", err)
			return fmt.Errorf("app.go, server is find error: %w", err)
		}
		return nil
	}
}
