package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/jaiswalshivang/split-refund/backend/internal/handlers"
	"github.com/jaiswalshivang/split-refund/backend/internal/models"
	"github.com/jaiswalshivang/split-refund/backend/internal/reasoning"
	"github.com/jaiswalshivang/split-refund/backend/internal/repository"
)

func setupTestServer(t *testing.T) http.Handler {
	srcDir := filepath.Join("..", "..", "data")
	tempDir := t.TempDir()
	files := []string{"assembled_cases.json", "orders.json", "complaints.json", "delivery_events.json", "audit_log.json"}
	for _, f := range files {
		data, err := os.ReadFile(filepath.Join(srcDir, f))
		if err == nil {
			_ = os.WriteFile(filepath.Join(tempDir, f), data, 0644)
		}
	}

	store, err := repository.NewStore(tempDir)
	if err != nil {
		t.Fatalf("Failed to create store: %v", err)
	}

	engine := reasoning.NewEngine()
	apiHandler := handlers.NewAPIHandler(store, engine)
	return handlers.SetupRouter(apiHandler)
}

func TestHealthEndpoint(t *testing.T) {
	router := setupTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", w.Code)
	}
}

func TestListCasesEndpoint(t *testing.T) {
	router := setupTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/cases", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", w.Code)
	}

	var resp struct {
		Success bool                    `json:"success"`
		Count   int                     `json:"count"`
		Cases   []handlers.CaseListItem `json:"cases"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	if resp.Count < 50 {
		t.Errorf("Expected >= 50 cases, got %d", resp.Count)
	}
}

func TestGetAndEvaluateCaseEndpoint(t *testing.T) {
	router := setupTestServer(t)

	req := httptest.NewRequest(http.MethodGet, "/api/cases/ord_1001", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", w.Code)
	}

	evalReq := httptest.NewRequest(http.MethodPost, "/api/cases/ord_1001/evaluate", nil)
	evalW := httptest.NewRecorder()
	router.ServeHTTP(evalW, evalReq)

	if evalW.Code != http.StatusOK {
		t.Fatalf("Expected status 200 for evaluate, got %d (body: %s)", evalW.Code, evalW.Body.String())
	}

	var evalResp struct {
		Success  bool                      `json:"success"`
		Decision models.EvaluationDecision `json:"decision"`
	}
	if err := json.Unmarshal(evalW.Body.Bytes(), &evalResp); err != nil {
		t.Fatalf("Failed to parse evaluate response: %v", err)
	}

	if evalResp.Decision.OrderID != "ord_1001" {
		t.Errorf("Expected decision for ord_1001, got %s", evalResp.Decision.OrderID)
	}
}

func TestBatchEvaluateAndMetricsEndpoint(t *testing.T) {
	router := setupTestServer(t)

	req := httptest.NewRequest(http.MethodPost, "/api/batch/evaluate-all", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", w.Code)
	}

	var batchResp struct {
		Success   bool                        `json:"success"`
		Processed int                         `json:"processed"`
		Metrics   models.BatchMetrics         `json:"metrics"`
		Decisions []models.EvaluationDecision `json:"decisions"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &batchResp); err != nil {
		t.Fatalf("Failed to parse batch response: %v", err)
	}

	if batchResp.Processed < 50 {
		t.Errorf("Expected >= 50 processed, got %d", batchResp.Processed)
	}
	if batchResp.Metrics.InnocentProtectedCount == 0 {
		t.Errorf("Expected non-zero innocent protected count")
	}
	if batchResp.Metrics.InnocentProtectedAmount <= 0 {
		t.Errorf("Expected positive innocent protected amount")
	}

	metReq := httptest.NewRequest(http.MethodGet, "/api/metrics", nil)
	metW := httptest.NewRecorder()
	router.ServeHTTP(metW, metReq)

	if metW.Code != http.StatusOK {
		t.Fatalf("Expected status 200 for metrics, got %d", metW.Code)
	}
}

func TestOverrideEndpoint(t *testing.T) {
	router := setupTestServer(t)

	evalReq := httptest.NewRequest(http.MethodPost, "/api/cases/ord_1001/evaluate", nil)
	evalW := httptest.NewRecorder()
	router.ServeHTTP(evalW, evalReq)

	overridePayload := models.HumanOverride{
		OverriddenBy: "Senior Controller Jaiswal",
		FaultAttribution: models.FaultAttribution{
			Restaurant:      50,
			DeliveryPartner: 50,
			Platform:        0,
			Customer:        0,
		},
		ReviewerNotes:  "Shared adjustment approved.",
		ApprovedStatus: "MANUALLY_OVERRIDDEN",
	}
	payloadBytes, _ := json.Marshal(overridePayload)

	req := httptest.NewRequest(http.MethodPost, "/api/cases/ord_1001/override", bytes.NewBuffer(payloadBytes))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d (body: %s)", w.Code, w.Body.String())
	}
}
