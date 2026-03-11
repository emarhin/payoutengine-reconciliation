package service

import "context"

type ReconciliationService struct {
}

func NewReconciliationService() *ReconciliationService {
	return &ReconciliationService{}
}

func (s *ReconciliationService) Run(ctx context.Context) error {

	// business logic happens here

	return nil
}