package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/jaiswalshivang/split-refund/backend/internal/models"
	"github.com/jaiswalshivang/split-refund/backend/internal/reasoning"
	"github.com/jaiswalshivang/split-refund/backend/internal/repository"
)

type APIHandler struct {
	store  *repository.Store
	engine *reasoning.Engine
}

func NewAPIHandler(store *repository.Store, engine *reasoning.Engine) *APIHandler {
	return &APIHandler{
		store:  store,
		engine: engine,
	}
}

type CaseListItem struct {
	CaseID           string                     `json:"case_id"`
	OrderID          string                     `json:"order_id"`
	CustomerName     string                     `json:"customer_name"`
	RestaurantName   string                     `json:"restaurant_name"`
	RiderName        string                     `json:"rider_name"`
	TotalAmount      float64                    `json:"total_amount"`
	DisputeCategory  string                     `json:"dispute_category"`
	CustomerText     string                     `json:"customer_text"`
	Archetype        string                     `json:"archetype"`
	OrderTime        string                     `json:"order_time"`
	Status           string                     `json:"status"`
	Confidence       int                        `json:"confidence"`
	FaultAttribution *models.FaultAttribution   `json:"fault_attribution,omitempty"`
	Decision         *models.EvaluationDecision `json:"decision,omitempty"`
}

func (h *APIHandler) ListCases(w http.ResponseWriter, r *http.Request) {
	cases := h.store.GetAllCases()
	decisions := h.store.GetAllDecisions()
	decMap := make(map[string]models.EvaluationDecision)
	for _, d := range decisions {
		decMap[d.OrderID] = d
	}

	statusFilter := r.URL.Query().Get("status")
	archetypeFilter := r.URL.Query().Get("archetype")

	var list []CaseListItem
	for _, c := range cases {
		item := CaseListItem{
			CaseID:          "case_" + c.Order.OrderID,
			OrderID:         c.Order.OrderID,
			CustomerName:    c.Order.CustomerName,
			RestaurantName:  c.Order.RestaurantName,
			RiderName:       c.Order.DeliveryPartnerName,
			TotalAmount:     c.Order.TotalAmount,
			DisputeCategory: c.Complaint.DisputeCategory,
			CustomerText:    c.Complaint.CustomerText,
			Archetype:       c.Archetype,
			OrderTime:       c.Order.OrderTime,
			Status:          "PENDING",
		}

		if d, exists := decMap[c.Order.OrderID]; exists {
			item.Status = d.Status
			item.Confidence = d.Confidence
			item.FaultAttribution = &d.FaultAttribution
			decCopy := d
			item.Decision = &decCopy
		}

		if statusFilter != "" && !strings.EqualFold(item.Status, statusFilter) {
			continue
		}
		if archetypeFilter != "" && !strings.EqualFold(item.Archetype, archetypeFilter) {
			continue
		}

		list = append(list, item)
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"count":   len(list),
		"cases":   list,
	})
}

func (h *APIHandler) GetCase(w http.ResponseWriter, r *http.Request) {
	orderID := extractParam(r.URL.Path, "/api/cases/")
	if orderID == "" {
		writeError(w, http.StatusBadRequest, "order ID is required")
		return
	}

	c, err := h.store.GetCaseByID(orderID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	decision, _ := h.store.GetDecision(orderID)

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success":  true,
		"case":     c,
		"decision": decision,
	})
}

func (h *APIHandler) EvaluateCase(w http.ResponseWriter, r *http.Request) {
	orderID := extractParam(r.URL.Path, "/api/cases/")
	orderID = strings.TrimSuffix(orderID, "/evaluate")

	if orderID == "" {
		writeError(w, http.StatusBadRequest, "order ID is required")
		return
	}

	c, err := h.store.GetCaseByID(orderID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	decision := h.engine.EvaluateCase(r.Context(), *c)
	if err := h.store.SaveDecision(decision); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to persist decision: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success":  true,
		"decision": decision,
	})
}

func (h *APIHandler) BatchEvaluate(w http.ResponseWriter, r *http.Request) {
	cases := h.store.GetAllCases()
	var decisions []models.EvaluationDecision

	ctx := context.Background()
	for _, c := range cases {
		decision := h.engine.EvaluateCase(ctx, c)
		_ = h.store.SaveDecision(decision)
		decisions = append(decisions, decision)
	}

	metrics := h.store.GetMetrics()

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success":   true,
		"processed": len(decisions),
		"metrics":   metrics,
		"decisions": decisions,
	})
}

func (h *APIHandler) OverrideCase(w http.ResponseWriter, r *http.Request) {
	orderID := extractParam(r.URL.Path, "/api/cases/")
	orderID = strings.TrimSuffix(orderID, "/override")

	if orderID == "" {
		writeError(w, http.StatusBadRequest, "order ID is required")
		return
	}

	var req models.HumanOverride
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid override payload: "+err.Error())
		return
	}

	if req.OverriddenBy == "" {
		req.OverriddenBy = "Controller Admin"
	}

	updatedDecision, err := h.store.SaveOverride(orderID, req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success":  true,
		"decision": updatedDecision,
	})
}

func (h *APIHandler) GetMetrics(w http.ResponseWriter, r *http.Request) {
	metrics := h.store.GetMetrics()
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"metrics": metrics,
	})
}

func (h *APIHandler) ResetBatch(w http.ResponseWriter, r *http.Request) {
	if err := h.store.ResetDecisions(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "all decisions and audit logs reset successfully",
	})
}

func extractParam(path, prefix string) string {
	idx := strings.Index(path, prefix)
	if idx == -1 {
		return ""
	}
	return strings.Trim(path[idx+len(prefix):], "/")
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]interface{}{
		"success": false,
		"error":   msg,
	})
}
