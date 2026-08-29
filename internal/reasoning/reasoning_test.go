package reasoning_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/jaiswalshivang/split-refund/backend/internal/reasoning"
	"github.com/jaiswalshivang/split-refund/backend/internal/repository"
)

func TestReasoningEngine_AllArchetypes(t *testing.T) {
	dataDir := filepath.Join("..", "..", "data")
	store, err := repository.NewStore(dataDir)
	if err != nil {
		t.Fatalf("Failed to initialize store: %v", err)
	}

	engine := reasoning.NewEngine()
	ctx := context.Background()

	cases := store.GetAllCases()
	if len(cases) == 0 {
		t.Fatalf("No cases found in store")
	}

	testedArchetypes := make(map[string]bool)
	uniqueConfidenceScores := make(map[int]int)

	for _, c := range cases {
		decision := engine.EvaluateCase(ctx, c)
		uniqueConfidenceScores[decision.Confidence]++

		if decision.CaseID == "" || decision.OrderID != c.Order.OrderID {
			t.Errorf("Invalid decision metadata for %s", c.Order.OrderID)
		}
		if decision.Confidence < 0 || decision.Confidence > 100 {
			t.Errorf("Confidence out of bounds: %d", decision.Confidence)
		}
		if decision.Reasoning == "" || decision.JustificationMemo == "" {
			t.Errorf("Reasoning or Justification empty for %s", c.Order.OrderID)
		}

		faultSum := decision.FaultAttribution.Restaurant +
			decision.FaultAttribution.DeliveryPartner +
			decision.FaultAttribution.Platform +
			decision.FaultAttribution.Customer

		if faultSum < 99.0 || faultSum > 101.0 {
			t.Errorf("Fault attribution does not sum to 100 (got %.2f) for %s", faultSum, c.Order.OrderID)
		}

		switch c.Archetype {
		case "clear_restaurant_fault":
			if decision.FaultAttribution.Restaurant < 70 {
				t.Errorf("Expected high restaurant fault for %s, got %.2f", c.Order.OrderID, decision.FaultAttribution.Restaurant)
			}
			if decision.Status != "AUTO_RESOLVED" {
				t.Errorf("Clear restaurant fault should be AUTO_RESOLVED, got %s", decision.Status)
			}

		case "clear_delivery_fault":
			if decision.FaultAttribution.DeliveryPartner < 70 {
				t.Errorf("Expected high delivery fault for %s, got %.2f", c.Order.OrderID, decision.FaultAttribution.DeliveryPartner)
			}
			if !decision.IsInnocentPartyProtected {
				t.Errorf("Expected Innocent Party Protection for clear delivery fault in %s", c.Order.OrderID)
			}
			if decision.ProtectedPartyType != "restaurant" {
				t.Errorf("Expected restaurant to be protected party, got %s", decision.ProtectedPartyType)
			}

		case "customer_remorse":
			if decision.FaultAttribution.Customer < 80 {
				t.Errorf("Expected customer fault for buyer remorse in %s, got %.2f", c.Order.OrderID, decision.FaultAttribution.Customer)
			}

		case "repeat_offender_fraud":
			if decision.Status != "FRAUD_SUSPECT_REVIEW" {
				t.Errorf("Repeat offender case %s must trigger FRAUD_SUSPECT_REVIEW, got %s", c.Order.OrderID, decision.Status)
			}

		case "platform_dispatch_error":
			if decision.FaultAttribution.Platform < 80 {
				t.Errorf("Expected high platform fault for %s, got %.2f", c.Order.OrderID, decision.FaultAttribution.Platform)
			}

		case "ambiguous_shared_fault":
			if decision.Status != "NEEDS_HUMAN_REVIEW" {
				t.Errorf("Ambiguous case %s must trigger NEEDS_HUMAN_REVIEW, got %s", c.Order.OrderID, decision.Status)
			}
		}

		testedArchetypes[c.Archetype] = true
	}

	t.Logf("Evaluated %d cases. Unique confidence scores (%d distinct values): %v", len(cases), len(uniqueConfidenceScores), uniqueConfidenceScores)

	if len(uniqueConfidenceScores) < 6 {
		t.Errorf("Expected dynamic confidence variation across dataset, but only found %d distinct scores: %v", len(uniqueConfidenceScores), uniqueConfidenceScores)
	}

	expectedList := []string{
		"clear_restaurant_fault",
		"clear_delivery_fault",
		"customer_remorse",
		"repeat_offender_fraud",
		"platform_dispatch_error",
		"ambiguous_shared_fault",
	}

	for _, arch := range expectedList {
		if !testedArchetypes[arch] {
			t.Errorf("Archetype was not tested: %s", arch)
		}
	}
}
