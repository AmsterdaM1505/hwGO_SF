package handler

import (
	"bank-api/internal/integration"
	"encoding/json"
	"net/http"
)

type CBRHandler struct{}

func NewCBRHandler() *CBRHandler {
	return &CBRHandler{}
}

func (h *CBRHandler) GetRate(w http.ResponseWriter, r *http.Request) {
	rate, err := integration.GetCentralBankRate()
	if err != nil {
		http.Error(w, "failed to fetch CBR rate: "+err.Error(), http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]float64{
		"key_rate":         rate,
		"rate_with_margin": rate + 5,
	})
}
