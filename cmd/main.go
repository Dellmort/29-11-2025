package main

import (
	"github.com/Dellmort/webserver/config"
	"github.com/Dellmort/webserver/internal/repository"
	"github.com/Dellmort/webserver/internal/server"
	"github.com/go-chi/chi/v5"
)

func main() {
	config := config.NewConfig()
	router := chi.NewRouter()
	chi.NewRouter()
	newStorage := repository.New()

	s := server.NewServer(router, config, newStorage)
	s.Start()
}
