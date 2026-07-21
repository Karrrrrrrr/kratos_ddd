package biz

import (
	"context"
	"log"
)

func NewTransactionUsecase() *TransactionUsecase {
	return &TransactionUsecase{}
}

type TransactionUsecase struct {
	// txRepo ...
}

func (c *TransactionUsecase) CreateTransaction(ctx context.Context, req *CreateTransactionRequest) error {
	log.Printf("create transaction  ... %+v\n", req)
	return nil
}
