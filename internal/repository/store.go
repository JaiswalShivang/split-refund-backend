package repository

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	calc "github.com/jaiswalshivang/split-refund/backend/internal/math"
	"github.com/jaiswalshivang/split-refund/backend/internal/models"
)

type Store struct {
	mu        sync.RWMutex
	dataDir   string
	cases     map[string]models.AssembledCase
	caseOrder []string
	decisions map[string]models.EvaluationDecision
}

func NewStore(dataDir string) (*Store, error) {
	s := &Store{
		dataDir:   dataDir,
		cases:     make(map[string]models.AssembledCase),
		caseOrder: make([]string, 0),
		decisions: make(map[string]models.EvaluationDecision),
	}

	if err := s.loadCases(); err != nil {
		return nil, fmt.Errorf("failed to load cases: %w", err)
	}

	_ = s.loadDecisions()

	return s, nil
}

func (s *Store) loadCases() error {
	assembledPath := filepath.Join(s.dataDir, "assembled_cases.json")
	if data, err := os.ReadFile(assembledPath); err == nil {
		var list []models.AssembledCase
		if err := json.Unmarshal(data, &list); err == nil && len(list) > 0 {
			for _, c := range list {
				s.cases[c.Order.OrderID] = c
				s.caseOrder = append(s.caseOrder, c.Order.OrderID)
			}
			return nil
		}
	}

	ordersData, err := os.ReadFile(filepath.Join(s.dataDir, "orders.json"))
	if err != nil {
		return err
	}
	var orders []models.Order
	if err := json.Unmarshal(ordersData, &orders); err != nil {
		return err
	}

	complaintsData, err := os.ReadFile(filepath.Join(s.dataDir, "complaints.json"))
	if err != nil {
		return err
	}
	var complaints []models.Complaint
	if err := json.Unmarshal(complaintsData, &complaints); err != nil {
		return err
	}
	compMap := make(map[string]models.Complaint)
	for _, comp := range complaints {
		compMap[comp.OrderID] = comp
	}

	eventsData, err := os.ReadFile(filepath.Join(s.dataDir, "delivery_events.json"))
	if err != nil {
		return err
	}
	var events []models.DeliveryEvent
	if err := json.Unmarshal(eventsData, &events); err != nil {
		return err
	}
	eventMap := make(map[string]models.DeliveryEvent)
	for _, ev := range events {
		eventMap[ev.OrderID] = ev
	}

	for _, o := range orders {
		c := models.AssembledCase{
			Order:         o,
			Complaint:     compMap[o.OrderID],
			DeliveryEvent: eventMap[o.OrderID],
		}
		s.cases[o.OrderID] = c
		s.caseOrder = append(s.caseOrder, o.OrderID)
	}

	return nil
}

func (s *Store) loadDecisions() error {
	auditPath := filepath.Join(s.dataDir, "audit_log.json")
	data, err := os.ReadFile(auditPath)
	if err != nil {
		return err
	}
	var list []models.EvaluationDecision
	if err := json.Unmarshal(data, &list); err != nil {
		return err
	}
	for _, d := range list {
		s.decisions[d.OrderID] = d
	}
	return nil
}

func (s *Store) persistAuditLog() error {
	auditPath := filepath.Join(s.dataDir, "audit_log.json")
	var list []models.EvaluationDecision
	for _, id := range s.caseOrder {
		if d, exists := s.decisions[id]; exists {
			list = append(list, d)
		}
	}
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(auditPath, data, 0644)
}

func (s *Store) GetAllCases() []models.AssembledCase {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []models.AssembledCase
	for _, id := range s.caseOrder {
		result = append(result, s.cases[id])
	}
	return result
}

func (s *Store) GetCaseByID(orderID string) (*models.AssembledCase, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	c, exists := s.cases[orderID]
	if !exists {
		return nil, fmt.Errorf("case with order ID %s not found", orderID)
	}
	return &c, nil
}

func (s *Store) SaveDecision(decision models.EvaluationDecision) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.decisions[decision.OrderID] = decision
	return s.persistAuditLog()
}

func (s *Store) GetDecision(orderID string) (*models.EvaluationDecision, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	d, exists := s.decisions[orderID]
	if !exists {
		return nil, fmt.Errorf("no decision recorded for order ID %s", orderID)
	}
	return &d, nil
}

func (s *Store) GetAllDecisions() []models.EvaluationDecision {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []models.EvaluationDecision
	for _, id := range s.caseOrder {
		if d, exists := s.decisions[id]; exists {
			result = append(result, d)
		}
	}
	return result
}

func (s *Store) SaveOverride(orderID string, override models.HumanOverride) (*models.EvaluationDecision, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	decision, exists := s.decisions[orderID]
	if !exists {
		return nil, fmt.Errorf("cannot override non-evaluated case %s", orderID)
	}

	caseObj, caseExists := s.cases[orderID]
	if !caseExists {
		return nil, fmt.Errorf("case %s not found", orderID)
	}

	reversals, totalRefund := calc.CalculateReversals(caseObj.Order, override.FaultAttribution)
	isProtected, pName, pType, pAmt := calc.DetectInnocentProtection(
		caseObj.Order,
		caseObj.Complaint,
		caseObj.DeliveryEvent,
		override.FaultAttribution,
		reversals,
	)

	override.OverriddenAt = time.Now().UTC().Format(time.RFC3339)
	decision.FaultAttribution = override.FaultAttribution
	decision.Reversals = reversals
	decision.TotalRefundToCustomer = totalRefund
	decision.IsInnocentPartyProtected = isProtected
	decision.ProtectedPartyName = pName
	decision.ProtectedPartyType = pType
	decision.ProtectedAmount = pAmt
	decision.Status = "MANUALLY_OVERRIDDEN"
	if override.ApprovedStatus != "" {
		decision.Status = override.ApprovedStatus
	}
	decision.HumanOverride = &override

	s.decisions[orderID] = decision
	_ = s.persistAuditLog()

	return &decision, nil
}

func (s *Store) GetMetrics() models.BatchMetrics {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var metrics models.BatchMetrics
	metrics.TotalCasesProcessed = len(s.decisions)

	if metrics.TotalCasesProcessed == 0 {
		return metrics
	}

	var totalConf int
	var sumRest, sumDP, sumPlat, sumCust float64

	for _, d := range s.decisions {
		switch d.Status {
		case "AUTO_RESOLVED":
			metrics.AutoResolvedCount++
		case "NEEDS_HUMAN_REVIEW", "MANUALLY_OVERRIDDEN":
			metrics.NeedsReviewCount++
		case "FRAUD_SUSPECT_REVIEW":
			metrics.FraudSuspectCount++
		default:
			metrics.AutoResolvedCount++
		}

		if d.IsInnocentPartyProtected {
			metrics.InnocentProtectedCount++
			metrics.InnocentProtectedAmount += d.ProtectedAmount
		}

		metrics.TotalRefundsProcessed += d.TotalRefundToCustomer
		totalConf += d.Confidence

		sumRest += d.FaultAttribution.Restaurant
		sumDP += d.FaultAttribution.DeliveryPartner
		sumPlat += d.FaultAttribution.Platform
		sumCust += d.FaultAttribution.Customer
	}

	n := float64(metrics.TotalCasesProcessed)
	metrics.AutoResolvedRate = calc.Round2((float64(metrics.AutoResolvedCount) / n) * 100)
	metrics.AverageConfidence = calc.Round2(float64(totalConf) / n)
	metrics.InnocentProtectedAmount = calc.Round2(metrics.InnocentProtectedAmount)
	metrics.TotalRefundsProcessed = calc.Round2(metrics.TotalRefundsProcessed)

	metrics.AttributionDistribution = models.FaultAttribution{
		Restaurant:      calc.Round2(sumRest / n),
		DeliveryPartner: calc.Round2(sumDP / n),
		Platform:        calc.Round2(sumPlat / n),
		Customer:        calc.Round2(sumCust / n),
	}

	metrics.EstimatedTimeSavedHours = calc.Round2((float64(metrics.AutoResolvedCount) * 15.0) / 60.0)

	return metrics
}

func (s *Store) ResetDecisions() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.decisions = make(map[string]models.EvaluationDecision)
	auditPath := filepath.Join(s.dataDir, "audit_log.json")
	_ = os.Remove(auditPath)
	return nil
}
