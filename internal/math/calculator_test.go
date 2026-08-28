package math_test

import (
	"testing"

	"github.com/jaiswalshivang/split-refund/backend/internal/math"
	"github.com/jaiswalshivang/split-refund/backend/internal/models"
)

func TestCalculateReversals_RestaurantFault(t *testing.T) {
	order := models.Order{
		OrderID:             "ord_1001",
		RestaurantName:      "Paradise Biryani",
		DeliveryPartnerName: "Ramesh Kumar",
		TotalAmount:         640.00,
		Split: []models.SplitParty{
			{Party: "restaurant", PartyID: "rest_101", Amount: 480.00, Percentage: 75.0},
			{Party: "delivery_partner", PartyID: "dp_201", Amount: 100.00, Percentage: 15.625},
			{Party: "platform", PartyID: "swiggy_platform", Amount: 60.00, Percentage: 9.375},
		},
	}

	fault := models.FaultAttribution{
		Restaurant:      100.0,
		DeliveryPartner: 0.0,
		Platform:        0.0,
		Customer:        0.0,
	}

	reversals, totalRefund := math.CalculateReversals(order, fault)

	if totalRefund != 480.00 {
		t.Errorf("Expected total refund 480.00, got %.2f", totalRefund)
	}

	for _, r := range reversals {
		if r.Party == "restaurant" {
			if r.ReversalAmount != 480.00 || r.NetRetained != 0.00 {
				t.Errorf("Restaurant reversal mismatch: got %.2f retained %.2f", r.ReversalAmount, r.NetRetained)
			}
		}
		if r.Party == "delivery_partner" {
			if r.ReversalAmount != 0.00 || r.NetRetained != 100.00 {
				t.Errorf("Delivery partner should retain full 100.00, got %.2f", r.NetRetained)
			}
		}
	}
}

func TestCalculateReversals_DeliveryFault_InnocentRestaurantProtected(t *testing.T) {
	order := models.Order{
		OrderID:             "ord_1002",
		RestaurantName:      "Cream Stone Ice Cream",
		DeliveryPartnerName: "Vikram Singh",
		TotalAmount:         650.00,
		Split: []models.SplitParty{
			{Party: "restaurant", PartyID: "rest_201", Amount: 490.00, Percentage: 75.38},
			{Party: "delivery_partner", PartyID: "dp_301", Amount: 100.00, Percentage: 15.38},
			{Party: "platform", PartyID: "swiggy_platform", Amount: 60.00, Percentage: 9.24},
		},
	}

	complaint := models.Complaint{
		ComplaintID:  "cmp_5002",
		OrderID:      "ord_1002",
		CustomerText: "Ice cream was melted and late! Full refund needed.",
	}

	event := models.DeliveryEvent{
		OrderID:                "ord_1002",
		KitchenPrepTimeMinutes: 10,
		TransitTimeMinutes:     55,
		DelaySourceFlag:        "rider_transit_delay",
	}

	fault := models.FaultAttribution{
		Restaurant:      0.0,
		DeliveryPartner: 90.0,
		Platform:        0.0,
		Customer:        10.0,
	}

	reversals, totalRefund := math.CalculateReversals(order, fault)

	if totalRefund != 90.00 {
		t.Errorf("Expected total refund 90.00, got %.2f", totalRefund)
	}

	isProtected, name, pType, protectedAmt := math.DetectInnocentProtection(order, complaint, event, fault, reversals)

	if !isProtected {
		t.Errorf("Expected innocent protection to trigger for restaurant")
	}
	if pType != "restaurant" || name != "Cream Stone Ice Cream" {
		t.Errorf("Protected party should be restaurant Cream Stone, got %s (%s)", name, pType)
	}
	if protectedAmt != 490.00 {
		t.Errorf("Expected protected amount 490.00, got %.2f", protectedAmt)
	}
}

func TestCalculateReversals_RoundingAndBounds(t *testing.T) {
	order := models.Order{
		OrderID:        "ord_1003",
		RestaurantName: "Test Kitchen",
		TotalAmount:    333.33,
		Split: []models.SplitParty{
			{Party: "restaurant", Amount: 222.22},
			{Party: "delivery_partner", Amount: 77.77},
			{Party: "platform", Amount: 33.34},
		},
	}

	fault := models.FaultAttribution{
		Restaurant:      33.333,
		DeliveryPartner: 66.667,
		Platform:        0.0,
		Customer:        0.0,
	}

	reversals, totalRefund := math.CalculateReversals(order, fault)

	for _, r := range reversals {
		if r.ReversalAmount < 0 || r.ReversalAmount > r.OriginalAmount {
			t.Errorf("Reversal amount out of bounds for %s: %.2f (orig: %.2f)", r.Party, r.ReversalAmount, r.OriginalAmount)
		}
		if math.Round2(r.ReversalAmount+r.NetRetained) != math.Round2(r.OriginalAmount) {
			t.Errorf("Reversal + Retained != Original for %s", r.Party)
		}
	}

	if totalRefund <= 0 {
		t.Errorf("Expected non-zero customer refund")
	}
}
