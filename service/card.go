package service

import (
	"context"
	"kratos_ddd/biz"
)

type CardService struct {
	cardUsecase *biz.CardUsecase

	// providers ...
	biz.TransactionCreatorProvider
	biz.TransactionAnalyzerProvider
	biz.FeeCalculatorProvider
}

func NewCardService(
	cardUsecase *biz.CardUsecase,

	// providers
	TransactionCreatorProvider biz.TransactionCreatorProvider,
	TransactionAnalyzerProvider biz.TransactionAnalyzerProvider,
	FeeCalculatorProvider biz.FeeCalculatorProvider,
) *CardService {
	return &CardService{
		cardUsecase:                 cardUsecase,
		TransactionCreatorProvider:  TransactionCreatorProvider,
		TransactionAnalyzerProvider: TransactionAnalyzerProvider,
		FeeCalculatorProvider:       FeeCalculatorProvider,
	}
}

type OpenCardRequest struct {
	Amount float64 `json:"amount"`
}

func (s *CardService) OpenCard(ctx context.Context, req *OpenCardRequest) error {
	err := s.cardUsecase.OpenCard(ctx, s, &biz.OpenCardRequest{
		Amount: req.Amount,
	})
	if err != nil {
		return err
	}
	return nil
}
