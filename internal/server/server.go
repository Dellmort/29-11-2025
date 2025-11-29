package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/Dellmort/webserver/internal/domain"
	"github.com/Dellmort/webserver/internal/models"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type server struct {
	wg       sync.WaitGroup
	r        chi.Router
	config   domain.Config
	storage  domain.Storage
	stopping atomic.Bool
	pending  []models.Task // Было бы неплохо тут хранить не в оперативной памяти

	Serve *http.Server
}

func NewServer(r chi.Router, config domain.Config, storage domain.Storage) *server {
	return &server{
		r:       r,
		storage: storage,
		config:  config,
	}
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.r.ServeHTTP(w, r)
}

func (s *server) Start() {
	s.routers()

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", s.config.Port()),
		Handler:      s.r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  30 * time.Second,
	}
	s.Serve = srv

	go func() {
		fmt.Println("Server started...")
		defer func() {
			if err := recover(); err != nil {
				fmt.Println(err)
			}
		}()
		err := s.Serve.ListenAndServe()
		if err != nil {
			log.Fatal(err)
		}

	}()
	s.gracefulShutdown()
}

func (s *server) routers() {
	s.r.Use(middleware.Logger)

	s.r.Post("/site", s.handlerAvailabilitySite())
	s.r.Post("/topdf", s.handlerSendPDF())
}

func (s *server) gracefulShutdown() {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	fmt.Println("server to shutdown...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	s.stopping.Store(true)
	s.wg.Wait()

	err := s.Serve.Shutdown(ctx)
	if err != nil {
		log.Fatal("error shutdown to server", err)
	}
}

func (s *server) respond(w http.ResponseWriter, code int, data any) error {
	resp := map[string]any{
		"resp": data,
	}

	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(&resp); err != nil {
		return fmt.Errorf("respond error %w", err)
	}
	return nil
}
