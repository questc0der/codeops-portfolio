package main

import (
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"example.com/m/internal/menu"
	"example.com/m/internal/order"
)

type config struct {
	addr    string
	env     string
	origins []string
}

type application struct {
	config config
	logger *slog.Logger
	dishes menu.DishReader
	orders order.Store
}

func main() {

	var env = os.Getenv("ENV")
	if env == "" {
		env = "development"
	}

	var handler slog.Handler
	if env == "development" {
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})
	} else {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	}

	logger := slog.New(handler)

	app := &application{
		logger: logger,
		dishes: menu.NewMemoryStore(),
		orders: order.NewMemoryStore(),
	}

	addr := os.Getenv("API_ADDR")

	if addr == "" {
		addr = ":8080"
	}

	srv := &http.Server{
		Handler:      app.routes(),
		Addr:         addr,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  time.Minute,
	}

	log.Fatal(srv.ListenAndServe())

}
