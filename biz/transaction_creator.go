package biz

import "context"

func NewTransactionCreatorProvider(uc *TransactionUsecase) TransactionCreatorProvider {
	return &transactionCreatorProvider{creator: uc}
}

type transactionCreatorProvider struct {
	creator TransactionCreator
}

func (p *transactionCreatorProvider) GetTransactionCreator() TransactionCreator {
	return p.creator
}

type TransactionCreatorProvider interface {
	GetTransactionCreator() TransactionCreator
}

type TransactionCreator interface {
	CreateTransaction(ctx context.Context, req *CreateTransactionRequest) error
}

type CreateTransactionRequest struct {
	Amount float64 `json:"amount"`
	Fee    float64 `json:"fee"`
}
