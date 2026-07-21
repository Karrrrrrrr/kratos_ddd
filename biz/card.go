package biz

import "context"

func NewCardUsecase() *CardUsecase {
	return &CardUsecase{}
}

type OpenCardRequest struct {
	Amount float64 `json:"amount"`
}

type CardUsecase struct {
	// cardRepo ...
}

func (c *CardUsecase) OpenCard(ctx context.Context, provider interface {
	FeeCalculatorProvider
	TransactionCreatorProvider
	TransactionAnalyzerProvider
}, req *OpenCardRequest) error {
	fee, err := provider.GetFeeCalculator().CalculateFeeCardWithCache(ctx, provider, &CalculateFeeCardRequest{})
	if err != nil {
		return err
	}

	err = provider.GetTransactionCreator().CreateTransaction(ctx, &CreateTransactionRequest{
		Amount: req.Amount,
		Fee:    fee,
	})
	if err != nil {
		return err
	}

	return nil

}
