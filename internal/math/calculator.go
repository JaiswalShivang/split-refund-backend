package math

import (
	"math"
	"strings"

	"github.com/jaiswalshivang/split-refund/backend/internal/models"
)

func Round2(val float64) float64 {
	return math.Round(val*100) / 100
}

func CalculateReversals(order models.Order, fault models.FaultAttribution) ([]models.PartyReversal, float64) {
	var reversals []models.PartyReversal
	var totalRefundToCustomer float64

	for _, split := range order.Split {
		var faultPct float64
		var partyName string

		switch strings.ToLower(split.Party) {
		case "restaurant":
			faultPct = fault.Restaurant
			partyName = order.RestaurantName
		case "delivery_partner":
			faultPct = fault.DeliveryPartner
			partyName = order.DeliveryPartnerName
		case "platform":
			faultPct = fault.Platform
			partyName = "Razorpay Marketplace Platform"
		default:
			faultPct = 0
			partyName = split.Party
		}

		if faultPct < 0 {
			faultPct = 0
		}
		if faultPct > 100 {
			faultPct = 100
		}

		reversalAmt := Round2(split.Amount * (faultPct / 100.0))
		if reversalAmt > split.Amount {
			reversalAmt = split.Amount
		}

		netRetained := Round2(split.Amount - reversalAmt)

		reversals = append(reversals, models.PartyReversal{
			Party:           split.Party,
			PartyID:         split.PartyID,
			PartyName:       partyName,
			OriginalAmount:  Round2(split.Amount),
			FaultPercentage: Round2(faultPct),
			ReversalAmount:  reversalAmt,
			NetRetained:     netRetained,
		})

		totalRefundToCustomer += reversalAmt
	}

	return reversals, Round2(totalRefundToCustomer)
}

func DetectInnocentProtection(
	order models.Order,
	complaint models.Complaint,
	event models.DeliveryEvent,
	fault models.FaultAttribution,
	reversals []models.PartyReversal,
) (bool, string, string, float64) {
	var restOriginal, restReversal float64
	var dpOriginal, dpReversal float64

	for _, r := range reversals {
		if strings.ToLower(r.Party) == "restaurant" {
			restOriginal = r.OriginalAmount
			restReversal = r.ReversalAmount
		} else if strings.ToLower(r.Party) == "delivery_partner" {
			dpOriginal = r.OriginalAmount
			dpReversal = r.ReversalAmount
		}
	}

	if fault.DeliveryPartner >= 70 && fault.Restaurant <= 20 {
		saved := Round2(restOriginal - restReversal)
		if saved > 0 {
			return true, order.RestaurantName, "restaurant", saved
		}
	}

	if fault.Restaurant >= 70 && fault.DeliveryPartner <= 20 {
		saved := Round2(dpOriginal - dpReversal)
		if saved > 0 {
			return true, order.DeliveryPartnerName, "delivery_partner", saved
		}
	}

	if fault.Platform >= 70 && fault.Restaurant <= 20 {
		saved := Round2(restOriginal - restReversal)
		if saved > 0 {
			return true, order.RestaurantName, "restaurant", saved
		}
	}

	return false, "", "", 0
}
