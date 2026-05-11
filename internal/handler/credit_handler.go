package handler

import (
	"bank-api/internal/service"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type CreditHandler struct {
	creditService *service.CreditService
}

func NewCreditHandler(cs *service.CreditService) *CreditHandler {
	return &CreditHandler{cs}
}

func (h *CreditHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(int)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req struct {
		AccountID    int     `json:"account_id"`
		Amount       float64 `json:"amount"`
		InterestRate float64 `json:"interest_rate"`
		TermMonths   int     `json:"term_months"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	// Проверяем, что счёт принадлежит текущему пользователю
	if owned, err := h.creditService.IsAccountOwner(r.Context(), req.AccountID, userID); err != nil || !owned {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	credit, err := h.creditService.CreateCredit(r.Context(), userID, req.AccountID, req.Amount, req.InterestRate, req.TermMonths)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(credit)
}

func (h *CreditHandler) Schedule(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(int)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	vars := mux.Vars(r)
	creditID, _ := strconv.Atoi(vars["creditId"])
	// Проверяем, что кредит принадлежит текущему пользователю
	credit, err := h.creditService.GetCredit(r.Context(), creditID)
	if err != nil || credit.UserID != userID {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	schedule, err := h.creditService.GetSchedule(r.Context(), creditID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(schedule)
}
