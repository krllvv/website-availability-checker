package app

import (
	"context"
	"errors"
	"github.com/gorilla/mux"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"website-availability-checker/config"
	"website-availability-checker/internal/handler"
	"website-availability-checker/internal/repo/memory"
	"website-availability-checker/internal/service"
)

type App struct {
	config      *config.Config
	httpServer  *http.Server
	linkService *service.LinkService
}

func New() (*App, error) {
	cfg := config.InitConfig()

	store := memory.NewMemoryRepository(cfg.FilePath)
	svc := service.NewLinkService(store)
	h := handler.NewHandler(svc)

	router := mux.NewRouter()
	router.HandleFunc("/checkLinks", h.CheckAvailability).Methods(http.MethodPost)
	router.HandleFunc("/createReport", h.GenerateReport).Methods(http.MethodPost)

	server := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: router,
	}
	return &App{
		config:      cfg,
		httpServer:  server,
		linkService: svc,
	}, nil
}

func (a *App) Run() error {
	serverError := make(chan error, 1)

	go func() {
		if err := a.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverError <- err
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-serverError:
		return err
	case <-stop:
		return a.shutdown()
	}
}

func (a *App) shutdown() error {
	log.Println("Starting graceful shutdown...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if a.linkService != nil {
		a.linkService.Shutdown()
	}

	log.Println("Server stopped")

	return a.httpServer.Shutdown(ctx)
}
