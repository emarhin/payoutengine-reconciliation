package main

import (
	"fmt"
	"net/http"

	"payoutengine-reconciliation/internal/api"
	"payoutengine-reconciliation/internal/api/handlers"
	"payoutengine-reconciliation/internal/service"
)

func main() {

	reconciliationService := service.NewReconciliationService()

	reconciliationHandler := handlers.NewReconciliationHandler(reconciliationService)

	router := api.SetupRoutes(reconciliationHandler)

	fmt.Println("Server running on :8080")

	http.ListenAndServe(":8080", router)
}