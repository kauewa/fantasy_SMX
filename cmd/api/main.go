package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"crossxhub_project/services/games-api/internal/adapters/auth/firebase"
	httpadapter "crossxhub_project/services/games-api/internal/adapters/http"
	"crossxhub_project/services/games-api/internal/adapters/persistence/postgres"
	"crossxhub_project/services/games-api/internal/application/ports"
	"crossxhub_project/services/games-api/internal/application/usecases"
	"crossxhub_project/services/games-api/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	db, err := sql.Open("pgx", cfg.PostgresDSN)
	if err != nil {
		log.Fatalf("failed to open postgres connection: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("failed to connect to postgres: %v", err)
	}

	userRepo := postgres.NewUserRepository(db)
	pilotRepo := postgres.NewPilotRepository(db)
	resultRepo := postgres.NewResultRepository(db)
	scoreRepo := postgres.NewScoreRepository(db)
	gameCycleRepo := postgres.NewGameCycleRepository(db)

	var verifier ports.AuthVerifier
	v, verr := firebase.NewVerifier(cfg.FirebaseProjectID, cfg.FirebaseCredentialsFile)
	if verr != nil {
		log.Printf("firebase verifier unavailable: %v", verr)
		verifier = firebase.NewUnavailableVerifier(verr)
	} else {
		verifier = v
	}

	app := usecases.NewApp(usecases.Dependencies{
		Users:      userRepo,
		Pilots:     pilotRepo,
		Results:    resultRepo,
		Scores:     scoreRepo,
		GameCycles: gameCycleRepo,
		Verifier:   verifier,
		ProjectID:  cfg.FirebaseProjectID,
	})

	router := httpadapter.NewRouter(app)

	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("games-api listening on :%s", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("failed to shutdown server: %v", err)
	}

	log.Println("games-api stopped")
}
