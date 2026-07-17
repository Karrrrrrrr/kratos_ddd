package biz

import "context"

func NewTransactionUsecaseProvider(uc *TransactionUsecase) TransactionUsecaseProvider {
	return transactionUsecaseProvider{uc: uc}
}

func NewTransactionUsecase() *TransactionUsecase {
	return &TransactionUsecase{}
}

type transactionUsecaseProvider struct {
	uc *TransactionUsecase
}

func (c transactionUsecaseProvider) GetTransactionUsecase() *TransactionUsecase {
	return c.uc
}

type TransactionUsecaseProvider interface {
	GetTransactionUsecase() *TransactionUsecase
}

type CreateTransactionRequest struct {
	Amount float64 `json:"amount"`
	Fee    float64 `json:"fee"`
}

type TransactionUsecase struct {
}

func (c *TransactionUsecase) CreateTransaction(ctx context.Context, req *CreateTransactionRequest) error {
	return nil
}
