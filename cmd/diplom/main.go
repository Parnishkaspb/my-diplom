package main

import (
	"database/sql"
	"net/http"
	"time"

	_ "github.com/lib/pq"

	"my-diplom/internal/config"
	"my-diplom/internal/logger"
	"my-diplom/internal/repo"
	"my-diplom/internal/service"
	httptransport "my-diplom/internal/transport/http"
)

func main() {
	log := logger.New()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("load config")
	}

	db, err := sql.Open("postgres", cfg.DSN())
	if err != nil {
		log.Fatal().Err(err).Msg("open db")
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal().Err(err).Msg("ping db")
	}

	userRepo := repo.NewPostgresUserRepository(db)
	aclRepo := repo.NewPostgresACLRepository(db)
	nurseryRepo := repo.NewPostgresNurseryRepository(db)
	authService := service.NewAuthService(userRepo, time.Duration(cfg.SessionTTLHour)*time.Hour)
	managementService := service.NewManagementService(aclRepo, nurseryRepo)
	handler := httptransport.NewHandler(
		authService,
		managementService,
		cfg.AuthCookieName,
		time.Duration(cfg.SessionTTLHour)*time.Hour,
		log,
	)

	server := &http.Server{
		Addr:         ":" + cfg.AppPort,
		Handler:      handler.Routes(),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	log.Info().Str("port", cfg.AppPort).Msg("server started")
	if err := server.ListenAndServe(); err != nil {
		log.Fatal().Err(err).Msg("listen and serve")
	}
}
