package biz

import (
	"context"
	"log"
)

func NewFeeUsecaseProvider(uc *FeeUsecase) FeeUsecaseProvider {
	return feeUsecaseProvider{uc: uc}
}

func NewFeeUsecase() *FeeUsecase {
	return &FeeUsecase{}
}

type feeUsecaseProvider struct {
	uc *FeeUsecase
}

func (c feeUsecaseProvider) GetFeeCalculator() FeeCalculator {
	return c.uc
}

func (c feeUsecaseProvider) GetFeeUsecase() *FeeUsecase {
	return c.uc
}

type FeeUsecaseProvider interface {
	GetFeeUsecase() *FeeUsecase
}

type FeeCalculatorProvider interface {
	GetFeeCalculator() FeeCalculator
}

type CalculateFeeCardRequest struct {
	AccountID int64
}

type FeeUsecase struct {
	// feeCardRepo ...
	// feeAccountRepo ...
}

func (c *FeeUsecase) CalculateFeeCard(ctx context.Context, provider interface {
	TransactionStatisticUsecaseProvider
}, req *CalculateFeeCardRequest) (float64, error) {
	return c.calculateFeeCard(ctx, provider, req)
}

func (c *FeeUsecase) calculateFeeCard(ctx context.Context, provider interface {
	TransactionStatisticUsecaseProvider
}, req *CalculateFeeCardRequest) (float64, error) {

	// 计算退款率
	rate, err := provider.GetTransactionStatistic().CalculateRefundRate(ctx, req.AccountID)
	if err != nil {
		return 0, err
	}
	log.Printf("refund rate: %d", rate)
	// 计算费
	// todo
	log.Printf("calculate fee card ... %+v\n", req)
	// mock 0.3 with fee
	return 0.3, nil
}

func (c *FeeUsecase) CalculateFeeCardWithCache(ctx context.Context, provider interface {
	TransactionStatisticUsecaseProvider
}, req *CalculateFeeCardRequest) (float64, error) {
	// todo cache
	return c.calculateFeeCard(ctx, provider, req)
}
