package repository_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jaiswalshivang/split-refund/backend/internal/models"
	"github.com/jaiswalshivang/split-refund/backend/internal/repository"
)

func setupTestDir(t *testing.T) string {
	srcDir := filepath.Join("..", "..", "data")
	tempDir := t.TempDir()
	files := []string{"assembled_cases.json", "orders.json", "complaints.json", "delivery_events.json"}
	for _, f := range files {
		data, err := os.ReadFile(filepath.Join(srcDir, f))
		if err == nil {
			_ = os.WriteFile(filepath.Join(tempDir, f), data, 0644)
		}
	}
	return tempDir
}

func TestStore_LoadAndOperations(t *testing.T) {
	dataDir := setupTestDir(t)
	store, err := repository.NewStore(dataDir)
	if err != nil {
		t.Fatalf("Failed to initialize store: %v", err)
	}

	cases := store.GetAllCases()
	if len(cases) < 50 {
		t.Errorf("Expected at least 50 cases in store, got %d", len(cases))
	}

	firstCase, err := store.GetCaseByID("ord_1001")
	if err != nil {
		t.Fatalf("Failed to get case ord_1001: %v", err)
	}
	if firstCase.Order.RestaurantName == "" {
		t.Errorf("Restaurant name should not be empty")
	}

	_ = store.ResetDecisions()

	decision := models.EvaluationDecision{
		CaseID:      "case_ord_1001",
		OrderID:     "ord_1001",
		ComplaintID: "cmp_5001",
		Status:      "AUTO_RESOLVED",
		Confidence:  88,
		FaultAttribution: models.FaultAttribution{
			Restaurant:      80,
			DeliveryPartner: 10,
			Platform:        0,
			Customer:        10,
		},
		TotalRefundToCustomer: 400.0,
	}

	if err := store.SaveDecision(decision); err != nil {
		t.Fatalf("Failed to save decision: %v", err)
	}

	saved, err := store.GetDecision("ord_1001")
	if err != nil {
		t.Fatalf("Failed to retrieve decision: %v", err)
	}
	if saved.Confidence != 88 {
		t.Errorf("Expected confidence 88, got %d", saved.Confidence)
	}

	override := models.HumanOverride{
		OverriddenBy: "Senior Controller Jaiswal",
		FaultAttribution: models.FaultAttribution{
			Restaurant:      100,
			DeliveryPartner: 0,
			Platform:        0,
			Customer:        0,
		},
		ReviewerNotes:  "Kitchen confirmed complete negligence in packaging.",
		ApprovedStatus: "AUTO_RESOLVED",
	}

	updated, err := store.SaveOverride("ord_1001", override)
	if err != nil {
		t.Fatalf("Failed to save override: %v", err)
	}
	if updated.FaultAttribution.Restaurant != 100 {
		t.Errorf("Expected overridden restaurant fault 100, got %.2f", updated.FaultAttribution.Restaurant)
	}

	metrics := store.GetMetrics()
	if metrics.TotalCasesProcessed != 1 {
		t.Errorf("Expected 1 case in metrics, got %d", metrics.TotalCasesProcessed)
	}
}
