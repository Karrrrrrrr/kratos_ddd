package biz

import "context"

func NewFeeCalculatorProvider(uc *FeeUsecase) FeeCalculatorProvider {
	return &feeCalculatorProvider{calculator: uc}
}

type feeCalculatorProvider struct {
	calculator FeeCalculator
}

func (p *feeCalculatorProvider) GetFeeCalculator() FeeCalculator {
	return p.calculator
}

type FeeCalculatorProvider interface {
	GetFeeCalculator() FeeCalculator
}

type FeeCalculator interface {
	CalculateFeeCard(ctx context.Context, provider interface {
		TransactionAnalyzerProvider
	}, req *CalculateFeeCardRequest) (float64, error)
	CalculateFeeCardWithCache(ctx context.Context, provider interface {
		TransactionAnalyzerProvider
	}, req *CalculateFeeCardRequest) (float64, error)
}
