package models

type OrderItem struct {
	Name     string  `json:"name"`
	Quantity int     `json:"quantity"`
	Price    float64 `json:"price"`
}

type SplitParty struct {
	Party      string  `json:"party"`
	PartyID    string  `json:"party_id"`
	Amount     float64 `json:"amount"`
	Percentage float64 `json:"percentage"`
}

type Order struct {
	OrderID             string       `json:"order_id"`
	CustomerID          string       `json:"customer_id"`
	CustomerName        string       `json:"customer_name"`
	RestaurantID        string       `json:"restaurant_id"`
	RestaurantName      string       `json:"restaurant_name"`
	DeliveryPartnerID   string       `json:"delivery_partner_id"`
	DeliveryPartnerName string       `json:"delivery_partner_name"`
	Items               []OrderItem  `json:"items"`
	TotalAmount         float64      `json:"total_amount"`
	Split               []SplitParty `json:"split"`
	OrderTime           string       `json:"order_time"`
	PromisedBy          string       `json:"promised_by"`
	DeliveredAt         string       `json:"delivered_at"`
	DeliveryStatus      string       `json:"delivery_status"`
}

type Complaint struct {
	ComplaintID                 string `json:"complaint_id"`
	OrderID                     string `json:"order_id"`
	CustomerID                  string `json:"customer_id"`
	CustomerText                string `json:"customer_text"`
	DisputeCategory             string `json:"dispute_category"`
	RequestedAction             string `json:"requested_action"`
	FiledAt                     string `json:"filed_at"`
	CustomerDisputeHistoryCount int    `json:"customer_dispute_history_count"`
}

type DeliveryEvent struct {
	OrderID                    string `json:"order_id"`
	AssignedAt                 string `json:"assigned_at"`
	RiderArrivalAtRestaurant   string `json:"rider_arrival_at_restaurant"`
	PickupTime                 string `json:"pickup_time"`
	ActualDeliveryTime         string `json:"actual_delivery_time"`
	KitchenPrepTimeMinutes     int    `json:"kitchen_prep_time_minutes"`
	ExpectedPrepTimeMinutes    int    `json:"expected_prep_time_minutes"`
	TransitTimeMinutes         int    `json:"transit_time_minutes"`
	ExpectedTransitTimeMinutes int    `json:"expected_transit_time_minutes"`
	DelaySourceFlag            string `json:"delay_source_flag"`
	TelemetryNotes             string `json:"telemetry_notes"`
}

type AssembledCase struct {
	Archetype     string        `json:"archetype"`
	Order         Order         `json:"order"`
	Complaint     Complaint     `json:"complaint"`
	DeliveryEvent DeliveryEvent `json:"delivery_event"`
}

type FaultAttribution struct {
	Restaurant      float64 `json:"restaurant"`
	DeliveryPartner float64 `json:"delivery_partner"`
	Platform        float64 `json:"platform"`
	Customer        float64 `json:"customer"`
}

type PartyReversal struct {
	Party           string  `json:"party"`
	PartyID         string  `json:"party_id"`
	PartyName       string  `json:"party_name"`
	OriginalAmount  float64 `json:"original_amount"`
	FaultPercentage float64 `json:"fault_percentage"`
	ReversalAmount  float64 `json:"reversal_amount"`
	NetRetained     float64 `json:"net_retained"`
}

type HumanOverride struct {
	OverriddenBy     string           `json:"overridden_by"`
	OverriddenAt     string           `json:"overridden_at"`
	FaultAttribution FaultAttribution `json:"fault_attribution"`
	ReviewerNotes    string           `json:"reviewer_notes"`
	ApprovedStatus   string           `json:"approved_status"`
}

type EvaluationDecision struct {
	CaseID                   string           `json:"case_id"`
	OrderID                  string           `json:"order_id"`
	ComplaintID              string           `json:"complaint_id"`
	Archetype                string           `json:"archetype"`
	FaultAttribution         FaultAttribution `json:"fault_attribution"`
	Confidence               int              `json:"confidence"`
	Status                   string           `json:"status"`
	PrimaryCause             string           `json:"primary_cause"`
	Reasoning                string           `json:"reasoning"`
	JustificationMemo        string           `json:"justification_memo"`
	Reversals                []PartyReversal  `json:"reversals"`
	TotalRefundToCustomer    float64          `json:"total_refund_to_customer"`
	TotalDisputeAmount       float64          `json:"total_dispute_amount"`
	IsInnocentPartyProtected bool             `json:"is_innocent_party_protected"`
	ProtectedPartyName       string           `json:"protected_party_name"`
	ProtectedPartyType       string           `json:"protected_party_type"`
	ProtectedAmount          float64          `json:"protected_amount"`
	EvaluatedAt              string           `json:"evaluated_at"`
	HumanOverride            *HumanOverride   `json:"human_override,omitempty"`
}

type BatchMetrics struct {
	TotalCasesProcessed     int              `json:"total_cases_processed"`
	AutoResolvedCount       int              `json:"auto_resolved_count"`
	AutoResolvedRate        float64          `json:"auto_resolved_rate"`
	NeedsReviewCount        int              `json:"needs_review_count"`
	FraudSuspectCount       int              `json:"fraud_suspect_count"`
	InnocentProtectedCount  int              `json:"innocent_protected_count"`
	InnocentProtectedAmount float64          `json:"innocent_protected_amount"`
	TotalRefundsProcessed   float64          `json:"total_refunds_processed"`
	AverageConfidence       float64          `json:"average_confidence"`
	AttributionDistribution FaultAttribution `json:"attribution_distribution"`
	EstimatedTimeSavedHours float64          `json:"estimated_time_saved_hours"`
}
