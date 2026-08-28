package models_test

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/jaiswalshivang/split-refund/backend/internal/models"
)

func TestDatasetIntegrity(t *testing.T) {
	dataPath := filepath.Join("..", "..", "data")

	ordersData, err := os.ReadFile(filepath.Join(dataPath, "orders.json"))
	if err != nil {
		t.Fatalf("Failed to read orders.json: %v", err)
	}
	var orders []models.Order
	if err := json.Unmarshal(ordersData, &orders); err != nil {
		t.Fatalf("Failed to unmarshal orders.json: %v", err)
	}

	complaintsData, err := os.ReadFile(filepath.Join(dataPath, "complaints.json"))
	if err != nil {
		t.Fatalf("Failed to read complaints.json: %v", err)
	}
	var complaints []models.Complaint
	if err := json.Unmarshal(complaintsData, &complaints); err != nil {
		t.Fatalf("Failed to unmarshal complaints.json: %v", err)
	}

	eventsData, err := os.ReadFile(filepath.Join(dataPath, "delivery_events.json"))
	if err != nil {
		t.Fatalf("Failed to read delivery_events.json: %v", err)
	}
	var events []models.DeliveryEvent
	if err := json.Unmarshal(eventsData, &events); err != nil {
		t.Fatalf("Failed to unmarshal delivery_events.json: %v", err)
	}

	assembledData, err := os.ReadFile(filepath.Join(dataPath, "assembled_cases.json"))
	if err != nil {
		t.Fatalf("Failed to read assembled_cases.json: %v", err)
	}
	var assembled []models.AssembledCase
	if err := json.Unmarshal(assembledData, &assembled); err != nil {
		t.Fatalf("Failed to unmarshal assembled_cases.json: %v", err)
	}

	if len(orders) < 50 {
		t.Errorf("Expected at least 50 orders, got %d", len(orders))
	}
	if len(complaints) != len(orders) {
		t.Errorf("Complaints count (%d) mismatch with orders count (%d)", len(complaints), len(orders))
	}
	if len(events) != len(orders) {
		t.Errorf("Delivery events count (%d) mismatch with orders count (%d)", len(events), len(orders))
	}
	if len(assembled) != len(orders) {
		t.Errorf("Assembled cases count (%d) mismatch with orders count (%d)", len(assembled), len(orders))
	}

	archetypeCounts := make(map[string]int)

	for i, o := range orders {
		var splitSum float64
		for _, s := range o.Split {
			splitSum += s.Amount
		}
		if math.Abs(splitSum-o.TotalAmount) > 0.01 {
			t.Errorf("Order %s split sum (%.2f) does not match total amount (%.2f)", o.OrderID, splitSum, o.TotalAmount)
		}

		if complaints[i].OrderID != o.OrderID {
			t.Errorf("Complaint order ID %s != %s", complaints[i].OrderID, o.OrderID)
		}
		if events[i].OrderID != o.OrderID {
			t.Errorf("Event order ID %s != %s", events[i].OrderID, o.OrderID)
		}

		archetypeCounts[assembled[i].Archetype]++
	}

	expectedArchetypes := []string{
		"clear_restaurant_fault",
		"clear_delivery_fault",
		"customer_remorse",
		"ambiguous_shared_fault",
		"repeat_offender_fraud",
		"platform_dispatch_error",
	}

	for _, arch := range expectedArchetypes {
		count := archetypeCounts[arch]
		if count == 0 {
			t.Errorf("Missing archetype in dataset: %s", arch)
		}
		t.Logf("Archetype [%s]: %d cases", arch, count)
	}
}
