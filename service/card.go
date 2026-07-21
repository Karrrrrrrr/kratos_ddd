package service

import (
	"context"
	"kratos_ddd/biz"
)

type CardService struct {
	cardUsecase *biz.CardUsecase

	// providers ...
	biz.CardUsecaseProvider
	biz.TransactionUsecaseProvider
	biz.FeeUsecaseProvider
	biz.TransactionStatisticUsecaseProvider
	biz.FeeCalculatorProvider
}

func NewCardService(
	cardUsecase *biz.CardUsecase,
	CardUsecaseProvider biz.CardUsecaseProvider,
	TransactionUsecaseProvider biz.TransactionUsecaseProvider,
	FeeUsecaseProvider biz.FeeUsecaseProvider,
	TransactionStatisticUsecaseProvider biz.TransactionStatisticUsecaseProvider,
	FeeCalculatorProvider biz.FeeCalculatorProvider,
) *CardService {
	return &CardService{
		cardUsecase:                         cardUsecase,
		CardUsecaseProvider:                 CardUsecaseProvider,
		TransactionUsecaseProvider:          TransactionUsecaseProvider,
		FeeUsecaseProvider:                  FeeUsecaseProvider,
		TransactionStatisticUsecaseProvider: TransactionStatisticUsecaseProvider,
		FeeCalculatorProvider:               FeeCalculatorProvider,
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
