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

func (c feeUsecaseProvider) GetFeeUsecase() *FeeUsecase {
	return c.uc
}

type FeeUsecaseProvider interface {
	GetFeeUsecase() *FeeUsecase
}

type CalculateFeeCardRequest struct {
}

type FeeUsecase struct {
	// feeCardRepo ...
	// feeAccountRepo ...
}

func (c *FeeUsecase) CalculateFeeCard(ctx context.Context, req *CalculateFeeCardRequest) (float64, error) {
	log.Printf("calculate fee card ... %+v\n", req)
	return 0, nil
}
