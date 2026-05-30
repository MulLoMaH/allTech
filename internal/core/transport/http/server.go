package core_http_server

import (
	"context"
	"fmt"
	"net/http"
	core_config "solo/internal/core/config"

	"github.com/gorilla/mux"
)

type HTTPServer struct {
	server *http.Server
	router *mux.Router
}

func NewHTTPServer(ctx context.Context, config core_config.Config, routes []Route) *HTTPServer {

	cfg := config.App

	router := mux.NewRouter()

	// Проходим по всем маршрутам и регистрируем их
	for _, route := range routes {
		// route.Path    - например: "/user/register"
		// route.Method  - например: "POST"
		// route.Handler - функция, которая обработает запрос
		router.HandleFunc(route.Path, route.Handler).Methods(route.Method)
	}

	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      router, // <- Зарегистрированные маршруты
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}

	return &HTTPServer{
		server: server,
		router: router,
	}
}

func (s *HTTPServer) Start() error {
	return s.server.ListenAndServe()
}

func (s *HTTPServer) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}
