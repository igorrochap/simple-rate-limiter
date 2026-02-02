package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/igorrochap/simple-rate-limiter/internal/config"
	"github.com/igorrochap/simple-rate-limiter/internal/limiter"
	"github.com/igorrochap/simple-rate-limiter/internal/proxy"
	"github.com/igorrochap/simple-rate-limiter/internal/storage"
)

func main() {
	args := getArgs()
	cfg := config.NewConfig(args.Url, args.Port, args.Capacity, args.Rate)

	store := createStorage(args.Storage)
	rateLimiter := createRateLimiter(store, cfg)

	backendURL, err := url.Parse(cfg.BackendUrl)
	if err != nil {
		log.Fatalf("Invalid backend URL: %v", err)
	}

	proxyHandler := createReverseProxy(backendURL, rateLimiter)

	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      proxyHandler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	serverErrors := make(chan error, 1)

	go func() {
		log.Printf("Rate limiter gateway starting on port %s", cfg.Port)
		log.Printf("Forwarding allowed requests to %s", cfg.BackendUrl)
		log.Println("Press Ctrl+C to shutdown")
		serverErrors <- server.ListenAndServe()
	}()

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		log.Fatalf("Server error: %v", err)

	case sig := <-shutdown:
		log.Printf("Received signal %v, initiating graceful shutdown...", sig)

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			log.Printf("Error during shutdown: %v", err)
			if err := server.Close(); err != nil {
				log.Fatalf("Could not stop server: %v", err)
			}
		}

		log.Println("Server stopped gracefully")
	}
}

type args struct {
	Url      string
	Port     string
	Capacity int
	Rate     int
	Storage  string
}

func getArgs() args {
	url := flag.String("api", "", "The API url")
	port := flag.String("port", "8080", "The port for the rate limiter")
	capacity := flag.Int("capacity", 10, "Maximum number of tokens in the bucket")
	rate := flag.Int("rate", 1, "Tokens added per minute")
	storage := flag.String("storage", "memory", "Type of storage to use")

	flag.Parse()

	return args{Url: *url, Port: *port, Capacity: *capacity, Rate: *rate, Storage: *storage}
}

func createStorage(storageType string) storage.Storage {
	var store storage.Storage
	if storageType == "memory" {
		store = storage.NewMemoryStorage()
	}
	if storageType == "redis" {
		store = storage.NewRedisStorage()
	}
	log.Printf("Initialized %s storage\n", storageType)

	return store
}

func createRateLimiter(store storage.Storage, cfg *config.Config) *limiter.RateLimiter {
	rateLimiter := limiter.NewRateLimiter(store, cfg.Capacity, cfg.RefillRatePerMinute)
	log.Printf("Rate limiter configured: capacity=%d tokens, refill_rate=%d tokens/minute",
		cfg.Capacity, cfg.RefillRatePerMinute)

	return rateLimiter
}

func createReverseProxy(backendUrl *url.URL, rateLimiter *limiter.RateLimiter) *proxy.Proxy {
	proxyHandler := proxy.NewRateLimiterProxy(backendUrl, rateLimiter)
	log.Printf("Reverse proxy configured to forward requests to: %s", backendUrl)

	return proxyHandler
}
