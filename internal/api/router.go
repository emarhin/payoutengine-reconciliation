package api

import (
	"net/http"

	"payoutengine-reconciliation/internal/api/handlers"
)

func SetupRoutes(handler *handlers.ReconciliationHandler) *http.ServeMux {

	mux := http.NewServeMux()

	mux.Handle("/reconciliation/run", http.HandlerFunc(handler.RunReconciliation))

	return mux
}