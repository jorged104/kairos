package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"openscum/internal/accounts"
	"openscum/internal/auth"
	"openscum/internal/config"
	"openscum/internal/db"
	"openscum/internal/health"
	"openscum/internal/notifications"
	"openscum/internal/projects"
	"openscum/internal/server"
	"openscum/internal/settings"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(context.Background(), logger); err != nil {
		logger.Error("la API no pudo arrancar", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func run(ctx context.Context, logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	pool, err := connectDB(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	store := db.NewStore(pool)
	// The environment only seeds the settings on the first start (spec 015, RF-8).
	live, err := settings.Open(ctx, store, cfg, logger)
	if err != nil {
		return fmt.Errorf("configuración del sistema: %w", err)
	}
	if len(os.Args) > 1 {
		if os.Args[1] != "admin-link" {
			return fmt.Errorf("orden desconocida: %s", os.Args[1])
		}
		return adminLink(ctx, cfg, store, live, logger)
	}
	app := server.NewApp(cfg, store, live, logger)
	go live.Run(ctx)
	go app.Hub.Run(ctx)
	go app.Events.Run(ctx)
	go notifications.Run(ctx, store, logger)
	go projects.RecordProgress(ctx, store, logger, time.Hour) // spec 008, RF-12

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           app.Handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	logger.Info("API escuchando", slog.String("port", cfg.Port), slog.String("auth_mode", live.Auth().Mode))
	return srv.ListenAndServe()
}

// adminLink prints the way in of the initial administrator (spec 027, RF-10).
func adminLink(ctx context.Context, cfg config.Config, store *db.Store, live *settings.Holder, logger *slog.Logger) error {
	hasher := auth.NewHasher(cfg.Auth.PasswordHashMemory, cfg.Auth.PasswordHashTime)
	link, err := accounts.NewService(store, hasher, live.Auth, live.Mail, logger).AdminLink(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("Abre este enlace para poner la contraseña de %s (vale 1 hora y una sola vez):\n%s\n", live.Auth().BootstrapAdminEmail, link)
	return nil
}

// connectDB opens the pool and fails if the database does not answer in time.
func connectDB(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("configurar la base de datos: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, health.DatabaseTimeout)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("la base de datos no está disponible: %w", err)
	}
	return pool, nil
}
