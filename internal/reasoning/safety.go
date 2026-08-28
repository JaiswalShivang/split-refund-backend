package reasoning

import (
	"math"

	calc "github.com/jaiswalshivang/split-refund/backend/internal/math"
	"github.com/jaiswalshivang/split-refund/backend/internal/models"
)

type SafetyGuardrailResult struct {
	FaultAttribution models.FaultAttribution
	Confidence       int
	Status           string
	SafetyNotes      string
}

func ApplySafetyGuardrails(
	c models.AssembledCase,
	rawOutput LLMEvaluationOutput,
) SafetyGuardrailResult {
	fault := models.FaultAttribution{
		Restaurant:      math.Max(0, rawOutput.FaultAttribution.Restaurant),
		DeliveryPartner: math.Max(0, rawOutput.FaultAttribution.DeliveryPartner),
		Platform:        math.Max(0, rawOutput.FaultAttribution.Platform),
		Customer:        math.Max(0, rawOutput.FaultAttribution.Customer),
	}

	sum := fault.Restaurant + fault.DeliveryPartner + fault.Platform + fault.Customer
	if sum > 0 && math.Abs(sum-100.0) > 0.5 {
		fault.Restaurant = calc.Round2((fault.Restaurant / sum) * 100.0)
		fault.DeliveryPartner = calc.Round2((fault.DeliveryPartner / sum) * 100.0)
		fault.Platform = calc.Round2((fault.Platform / sum) * 100.0)
		fault.Customer = calc.Round2(100.0 - (fault.Restaurant + fault.DeliveryPartner + fault.Platform))
	} else if sum == 0 {
		fault.Platform = 100.0
	}

	confidence := rawOutput.Confidence
	if confidence < 0 {
		confidence = 0
	}
	if confidence > 100 {
		confidence = 100
	}

	status := "AUTO_RESOLVED"
	safetyNotes := ""

	if c.Complaint.CustomerDisputeHistoryCount >= 4 || rawOutput.RepeatOffenderFlag {
		status = "FRAUD_SUSPECT_REVIEW"
		safetyNotes = "Customer has filed >= 4 refund claims in the past 30 days. Flagged for fraud investigation gate."
		if confidence > 55 {
			confidence = 50
		}
	} else if confidence < 60 {
		status = "NEEDS_HUMAN_REVIEW"
		safetyNotes = "Confidence score below 60% threshold. Escalated to senior controller review."
	}

	return SafetyGuardrailResult{
		FaultAttribution: fault,
		Confidence:       confidence,
		Status:           status,
		SafetyNotes:      safetyNotes,
	}
}
