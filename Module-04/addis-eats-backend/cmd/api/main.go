package main

import (
	"log"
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
	logger *log.Logger
	dishes menu.DishReader
	orders order.Store
}

func main() {

	app := &application{
		logger: log.New(os.Stdout, "", log.LstdFlags),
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
