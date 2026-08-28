package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/jaiswalshivang/split-refund/backend/internal/handlers"
	"github.com/jaiswalshivang/split-refund/backend/internal/reasoning"
	"github.com/jaiswalshivang/split-refund/backend/internal/repository"
)

func main() {
	loadEnv()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dataDir := resolveDataDir()
	log.Printf("Initializing Split-Refund Reasoning Engine with data dir: %s", dataDir)

	store, err := repository.NewStore(dataDir)
	if err != nil {
		log.Fatalf("Failed to initialize repository store: %v", err)
	}

	engine := reasoning.NewEngine()
	apiHandler := handlers.NewAPIHandler(store, engine)
	router := handlers.SetupRouter(apiHandler)

	addr := fmt.Sprintf("0.0.0.0:%s", port)
	log.Printf("==========================================================")
	log.Printf("🚀 Split-Refund Reasoning Agent Server listening on %s", addr)
	log.Printf("   - Cases Queue API:    http://localhost:%s/api/cases", port)
	log.Printf("   - Batch Evaluate:     POST http://localhost:%s/api/batch/evaluate-all", port)
	log.Printf("   - Metrics Dashboard:  http://localhost:%s/api/metrics", port)
	log.Printf("   - Health Check:       http://localhost:%s/health", port)
	log.Printf("==========================================================")

	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("Server stopped unexpectedly: %v", err)
	}
}

func resolveDataDir() string {
	candidates := []string{
		"data",
		"backend/data",
		"../data",
		filepath.Join(".", "data"),
	}

	for _, dir := range candidates {
		if fi, err := os.Stat(dir); err == nil && fi.IsDir() {
			return dir
		}
	}

	return "data"
}

func loadEnv() {
	candidates := []string{".env", "backend/.env", "../.env"}
	for _, path := range candidates {
		data, err := os.ReadFile(path)
		if err == nil {
			for _, line := range strings.Split(string(data), "\n") {
				line = strings.TrimSpace(line)
				if line == "" || strings.HasPrefix(line, "#") {
					continue
				}
				parts := strings.SplitN(line, "=", 2)
				if len(parts) == 2 {
					key := strings.TrimSpace(parts[0])
					val := strings.TrimSpace(parts[1])
					if os.Getenv(key) == "" {
						_ = os.Setenv(key, val)
					}
				}
			}
			return
		}
	}
}
