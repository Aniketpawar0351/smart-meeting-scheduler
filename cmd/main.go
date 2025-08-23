package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/signal"

	"github.com/Aniketpawar0351/smart-meeting-scheduler/config"
	"github.com/Aniketpawar0351/smart-meeting-scheduler/domain"
	"github.com/Aniketpawar0351/smart-meeting-scheduler/http"
	"github.com/Aniketpawar0351/smart-meeting-scheduler/postgres"
	bwSlog "github.com/Aniketpawar0351/smart-meeting-scheduler/slog"
)

//	@title			smart-meeting-scheduler
//
// @host		localhost:3000
// @BasePath	/api/v1
func main() {

	ctx, cancel := context.WithCancel(context.Background())
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	go func() { <-c; cancel() }()

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Error loading config: %v", err)
	}

	log.Print("Intializing server...")
	m := NewMain(cfg)

	if err := m.Run(); err != nil {
		log.Printf("unable to start the server: %v", err)
		m.Close()
	}

	// Wait for CTRL-C.
	<-ctx.Done()

	// Clean up program.
	if err := m.Close(); err != nil {
		log.Fatalf("Unable to clean: %v", err)
	}
}

// Main represents the program.
type Main struct {
	// Configuration path and parsed config data.
	Cfg        *config.Config
	ConfigPath string

	// Postgres database used by Postgres service implementations.
	Store   *postgres.DBStore
	SLogger *slog.Logger
	Logger  *log.Logger
	// l       *slog.Logger

	// HTTP server for handling HTTP communication.
	// Postgres services are attached to it before running.
	HttpServer *http.App

	// Services exposed for end-to-end tests.
	UserService      domain.UserService
	SchedulerService domain.SchedulerService
}

// NewMain returns a new instance of Main.
func NewMain(cfg *config.Config) *Main {

	sth := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: false,
	})

	sl := slog.New(bwSlog.NewLevelHandler(slog.LevelDebug, sth))
	l := slog.NewLogLogger(sth, slog.LevelDebug)

	// n := notify.New()

	return &Main{
		Cfg:        cfg,
		ConfigPath: "",
		SLogger:    sl,
		Logger:     l,
		// Notify:     n,
		Store:      postgres.NewDB(cfg.DB, sl),
		HttpServer: http.NewApp(":"+cfg.Port, l, sl),
	}
}

func (m *Main) Run() error {
	if err := m.Store.Open(); err != nil {
		log.Println("cannot open db")
		return fmt.Errorf("cannot open db: %w", err)
	}

	// Initialize services with both DB and logger
	userService := postgres.NewUserService(m.Store, m.SLogger)
	schedulerService := postgres.NewSchedulerService(m.Store, m.SLogger)

	// Initialize the app with services
	m.HttpServer.UserService = userService
	m.HttpServer.SchedulerService = schedulerService

	m.HttpServer.Addr = ":" + m.Cfg.Port

	if err := m.HttpServer.Open(); err != nil {
		log.Println("error opening server")
		return fmt.Errorf("error opening server: %v", err)
	}

	return nil
}

func (m *Main) Close() error {
	if m.HttpServer != nil {
		log.Println("closing the server...")
		if err := m.HttpServer.Close(); err != nil {
			log.Println("unable to close httpserver")
			return err
		}
	}

	if m.Store != nil {
		log.Println("closing the db...")
		if err := m.Store.Close(); err != nil {
			log.Println("unable to close db...")
			return err
		}
	}
	return nil
}
