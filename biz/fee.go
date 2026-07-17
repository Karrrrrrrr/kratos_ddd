package biz

import "context"

func NewFeeUsecaseProvider(uc *FeeUsecase) FeeUsecaseProvider {
	return feeUsecaseProvider{uc: uc}
}

func NewFeeUsecase() *FeeUsecase {
	return &FeeUsecase{}
}

type feeUsecaseProvider struct {
	uc *FeeUsecase
}

func (c feeUsecaseProvider) GetFeeUsecase() *FeeUsecase {
	return c.uc
}

type FeeUsecaseProvider interface {
	GetFeeUsecase() *FeeUsecase
}

type CalculateFeeCardRequest struct {
}

type FeeUsecase struct {
}

func (c *FeeUsecase) CalculateFeeCard(ctx context.Context, req *CalculateFeeCardRequest) (float64, error) {
	return 0, nil
}
