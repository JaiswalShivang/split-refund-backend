package reasoning

import (
	"encoding/json"
	"fmt"

	"github.com/jaiswalshivang/split-refund/backend/internal/models"
)

const SystemPrompt = `You are an expert Dispute Investigator and Revenue Recovery Controller for a multi-party marketplace operating on Razorpay Route.
Your role is to attribute fault between four parties when a customer disputes an order or requests a refund:
1. "restaurant": Kitchen food quality, preparation delays, missing items packed, packaging defects.
2. "delivery_partner": Transit delays, spillage/handling damage, route deviations, dropped food.
3. "platform": Dispatch assignment glitches, system catalog errors, duplicate gateway charges, geo-routing errors.
4. "customer": Buyer's remorse, late cancellation at doorstep, wrong delivery address entered, ordering mistake.

CRITICAL INVESTIGATION RULES:
1. OBJECTIVE TELEMETRY OVER SUBJECTIVE CLAIMS: Customer claims may exaggerate or misattribute blame. Always prioritize recorded machine telemetry (kitchen_prep_time vs expected_prep_time, transit_time vs expected_transit_time, delay_source_flag) over customer statements.
2. If kitchen prep was delayed (exceeded SLA) and transit was fast, fault belongs primarily to the restaurant.
3. If kitchen prep was fast (within SLA) and transit was excessively delayed or transit spillage occurred, fault belongs primarily to the delivery partner. The restaurant must NOT be penalized.
4. If customer cancelled after food was prepared on-time with zero defects, fault is 100% customer (no merchant/rider chargeback).
5. If platform dispatch failed to assign a rider on-time, platform absorbs 100% of the reversal.
6. AMBIGUOUS CASES & TELEMETRY CONFLICTS: When evidence is conflicting, incomplete, exhibits telemetry gaps/timestamp disagreements, or both kitchen prep and rider transit suffer concurrent moderate delays without a clear single culprit, allocate fault proportionally across responsible parties and set confidence BELOW 60% (e.g., 45-55) to route to human controller review.
7. DYNAMIC CONFIDENCE SCORING: Compute confidence genuinely per case based on evidence clarity (do NOT use a constant number like 95%):
   - 94-98%: Massive unilateral SLA breach (>20 min overrun) with fast counterparty fulfillment (<=12 min) and complete telemetry.
   - 85-93%: Clear unilateral breach (10-20 min overrun) with normal counterparty performance.
   - 76-84%: Moderate breach (5-10 min overrun) or minor secondary friction from counterparty.
   - 45-58%: Ambiguous signals, telemetry gaps, or high customer dispute velocity (>=4 disputes).
8. The four fault percentages MUST sum to 100.
9. Return ONLY a valid JSON object matching the requested schema. No markdown backticks, no preamble.`

type LLMEvaluationOutput struct {
	FaultAttribution struct {
		Restaurant      float64 `json:"restaurant"`
		DeliveryPartner float64 `json:"delivery_partner"`
		Platform        float64 `json:"platform"`
		Customer        float64 `json:"customer"`
	} `json:"fault_attribution"`
	Confidence         int    `json:"confidence"`
	PrimaryCause       string `json:"primary_cause"`
	Reasoning          string `json:"reasoning"`
	JustificationMemo  string `json:"justification_memo"`
	RepeatOffenderFlag bool   `json:"repeat_offender_flag"`
}

func BuildCasePrompt(c models.AssembledCase) string {
	itemsJSON, _ := json.Marshal(c.Order.Items)

	return fmt.Sprintf(`CASE INVESTIGATION DOSSIER:
Order ID: %s
Customer Name: %s (Historical Disputes in last 30 days: %d)
Restaurant Name: %s
Delivery Partner: %s
Order Total: ₹%.2f
Items: %s

CUSTOMER DISPUTE STATEMENT:
Category: %s
Customer Claim: "%s"
Requested Remedy: %s
Filed At: %s

OBJECTIVE MACHINE TELEMETRY:
- Order Placed: %s
- Promised By: %s
- Food Ready & Picked Up: %s
- Actual Delivered: %s
- Kitchen Prep Time: %d mins (Expected SLA: %d mins)
- Rider Transit Time: %d mins (Expected SLA: %d mins)
- Delay Source Flag: %s
- System Telemetry Notes: %s

Respond with JSON adhering to this exact schema:
{
  "fault_attribution": {
    "restaurant": <float 0-100>,
    "delivery_partner": <float 0-100>,
    "platform": <float 0-100>,
    "customer": <float 0-100>
  },
  "confidence": <integer 0-100>,
  "primary_cause": "<string key>",
  "reasoning": "<concise investigator analysis referencing telemetry facts>",
  "justification_memo": "<formal, dispute-defense explanation to justify deductions to merchants/riders>",
  "repeat_offender_flag": <boolean>
}`,
		c.Order.OrderID,
		c.Order.CustomerName,
		c.Complaint.CustomerDisputeHistoryCount,
		c.Order.RestaurantName,
		c.Order.DeliveryPartnerName,
		c.Order.TotalAmount,
		string(itemsJSON),
		c.Complaint.DisputeCategory,
		c.Complaint.CustomerText,
		c.Complaint.RequestedAction,
		c.Complaint.FiledAt,
		c.Order.OrderTime,
		c.Order.PromisedBy,
		c.DeliveryEvent.PickupTime,
		c.DeliveryEvent.ActualDeliveryTime,
		c.DeliveryEvent.KitchenPrepTimeMinutes,
		c.DeliveryEvent.ExpectedPrepTimeMinutes,
		c.DeliveryEvent.TransitTimeMinutes,
		c.DeliveryEvent.ExpectedTransitTimeMinutes,
		c.DeliveryEvent.DelaySourceFlag,
		c.DeliveryEvent.TelemetryNotes,
	)
}
