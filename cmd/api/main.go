package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ShokhruhbekGaniev/transaction-logger/internal/handler"
	"github.com/ShokhruhbekGaniev/transaction-logger/internal/service"
	"github.com/ShokhruhbekGaniev/transaction-logger/internal/storage"
)

func main() {
	store, err := storage.NewFileStorage("data/transactions.json")
	if err != nil {
		log.Fatalf("Failed to create storage: %v", err)
	}

	svc := service.NewTransactionService(store)

	txHandler := handler.NewTransactionHandler(svc)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", handler.HealthCheck)

	mux.HandleFunc("POST /api/v1/transactions", txHandler.Create)
	mux.HandleFunc("GET /api/v1/transactions/{id}", txHandler.GetByID)
	mux.HandleFunc("GET /api/v1/transactions", txHandler.List)

	mux.HandleFunc("GET /api/v1/balance/{account_id}", txHandler.GetBalance)

	mux.Handle("GET /", http.FileServer(http.Dir("web")))

	wrapped := handler.LoggingMiddleware(mux)

	server := &http.Server{
		Addr:    ":8080",
		Handler: wrapped,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("Starting server on %s", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server stopped gracefully")
}
