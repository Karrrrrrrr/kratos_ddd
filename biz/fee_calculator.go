package biz

import "context"

func NewFeeCalculatorProvider(uc *FeeUsecase) FeeCalculatorProvider {
	return &feeUsecaseProvider{uc: uc}
}

type FeeCalculator interface {
	CalculateFeeCard(ctx context.Context, provider interface {
		TransactionStatisticUsecaseProvider
	}, req *CalculateFeeCardRequest) (float64, error)
	CalculateFeeCardWithCache(ctx context.Context, provider interface {
		TransactionStatisticUsecaseProvider
	}, req *CalculateFeeCardRequest) (float64, error)
}
