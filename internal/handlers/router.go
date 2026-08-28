package handlers

import (
	"net/http"
	"strings"
)

func SetupRouter(h *APIHandler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "healthy", "service": "split-refund-reasoning-agent"})
	})

	mux.HandleFunc("/api/metrics", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			h.GetMetrics(w, r)
		} else {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	})

	mux.HandleFunc("/api/batch/evaluate-all", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			h.BatchEvaluate(w, r)
		} else {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	})

	mux.HandleFunc("/api/batch/reset", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			h.ResetBatch(w, r)
		} else {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	})

	mux.HandleFunc("/api/cases", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			h.ListCases(w, r)
		} else {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	})

	mux.HandleFunc("/api/cases/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path

		if strings.HasSuffix(path, "/evaluate") && r.Method == http.MethodPost {
			h.EvaluateCase(w, r)
			return
		}
		if strings.HasSuffix(path, "/override") && r.Method == http.MethodPost {
			h.OverrideCase(w, r)
			return
		}
		if r.Method == http.MethodGet {
			h.GetCase(w, r)
			return
		}

		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	})

	return corsMiddleware(mux)
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, x-api-key")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
