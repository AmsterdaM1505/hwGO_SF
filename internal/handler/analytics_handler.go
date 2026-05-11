package handler

import (
	"bank-api/internal/service"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type AnalyticsHandler struct {
	analyticsService *service.AnalyticsService
	accountService   *service.AccountService
}

func NewAnalyticsHandler(as *service.AnalyticsService, accountService *service.AccountService) *AnalyticsHandler {
	return &AnalyticsHandler{as, accountService}
}

func (h *AnalyticsHandler) MonthlyStats(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(int)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	vars := mux.Vars(r)
	accountID, _ := strconv.Atoi(vars["accountId"])
	acc, err := h.accountService.GetByID(r.Context(), accountID)
	if err != nil || acc.UserID != userID {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	income, expense, err := h.analyticsService.MonthlyStats(r.Context(), accountID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]float64{"income": income, "expense": expense})
}

func (h *AnalyticsHandler) CreditLoad(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(int)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	load, err := h.analyticsService.CreditLoad(r.Context(), userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]float64{"monthly_credit_load": load})
}

func (h *AnalyticsHandler) PredictBalance(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(int)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	vars := mux.Vars(r)
	accountID, _ := strconv.Atoi(vars["accountId"])
	acc, err := h.accountService.GetByID(r.Context(), accountID)
	if err != nil || acc.UserID != userID {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	daysStr := r.URL.Query().Get("days")
	days, _ := strconv.Atoi(daysStr)
	if days <= 0 || days > 365 {
		days = 30
	}
	prediction, err := h.analyticsService.PredictBalance(r.Context(), accountID, days)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]float64{"predicted_balance": prediction})
}
