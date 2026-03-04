package main

import (
	"log"
	"log/slog"
	"os"

	"geni-core/conf"
	"geni-core/internal/db/dbsetup"
	"geni-core/internal/http/handlers"
	"geni-core/internal/http/routes"
	"geni-core/internal/service"
	"geni-core/internal/utils/secure"

	"github.com/gofiber/fiber/v2"
)

func main() {
	opts := &slog.HandlerOptions{
		AddSource: true,
		Level:     slog.LevelInfo,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.String(slog.TimeKey, a.Value.Time().Format("2006-01-02 15:04:05"))
			}
			return a
		},
	}
	handler := slog.NewTextHandler(os.Stdout, opts)
	slog.SetDefault(slog.New(handler))

	cfg, err := conf.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	slog.Info("starting server", slog.String("env", cfg.Server.AppEnv), slog.String("port", cfg.Server.Port))

	if err := dbsetup.RunMigrations(cfg.Database.DSN()); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	pool, err := dbsetup.NewPool(cfg.Database.ConnectionString())
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	slog.Info("database connection established")

	tokenService := secure.NewTokenService(cfg.JWT.Secret, cfg.JWT.ExpireHours)

	services := service.New(pool, tokenService)

	h := handlers.New(services)

	app := fiber.New(fiber.Config{
		AppName: "geni-core",
	})

	routes.Setup(app, h, tokenService)

	addr := ":" + cfg.Server.Port
	slog.Info("server starting", slog.String("addr", addr))
	if err := app.Listen(addr); err != nil {
		slog.Error("failed to start server", slog.Any("err", err))
		//nolint:gocritic // Exit is intentional on server startup failure
		os.Exit(1)
	}
}
