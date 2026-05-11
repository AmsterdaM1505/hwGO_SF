package handler

import (
	"bank-api/internal/service"
	"encoding/json"
	"net/http"
)

type TransferHandler struct {
	transferService *service.TransferService
}

func NewTransferHandler(ts *service.TransferService) *TransferHandler {
	return &TransferHandler{ts}
}

func (h *TransferHandler) Transfer(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)
	var req struct {
		FromAccountID int     `json:"from_account_id"`
		ToAccountID   int     `json:"to_account_id"`
		Amount        float64 `json:"amount"`
		Description   string  `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	// Проверка, что счет принадлежит пользователю
	if ok, err := h.transferService.IsAccountOwner(r.Context(), req.FromAccountID, userID); err != nil || !ok {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if err := h.transferService.Transfer(r.Context(), req.FromAccountID, req.ToAccountID, req.Amount, req.Description); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "transfer completed"})
}
