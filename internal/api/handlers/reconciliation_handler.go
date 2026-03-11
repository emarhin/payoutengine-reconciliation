package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"payoutengine-reconciliation/internal/service"
)

type ReconciliationHandler struct {
	Service *service.ReconciliationService
}

func NewReconciliationHandler(service *service.ReconciliationService) *ReconciliationHandler {
	return &ReconciliationHandler{
		Service: service,
	}
}

func (h *ReconciliationHandler) RunReconciliation(w http.ResponseWriter, r *http.Request) {

	ctx := context.Background()

	err := h.Service.Run(ctx)
	if err != nil {

		w.WriteHeader(http.StatusInternalServerError)

		json.NewEncoder(w).Encode(map[string]string{
			"status":  "error",
			"message": err.Error(),
		})

		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"status": "reconciliation completed",
	})
}