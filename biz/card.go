package biz

import "context"

func NewCardUsecaseProvider(uc *CardUsecase) CardUsecaseProvider {
	return cardUsecaseProvider{uc: uc}
}

func NewCardUsecase() *CardUsecase {
	return &CardUsecase{}
}

type cardUsecaseProvider struct {
	uc *CardUsecase
}

func (c cardUsecaseProvider) GetCardUsecase() *CardUsecase {
	return c.uc
}

type CardUsecaseProvider interface {
	GetCardUsecase() *CardUsecase
}

type OpenCardRequest struct {
	Amount float64 `json:"amount"`
}

type CardUsecase struct {
	// cardRepo ...
}

func (c *CardUsecase) OpenCard(ctx context.Context, provider interface {
	FeeCalculatorProvider
	TransactionUsecaseProvider
	TransactionStatisticUsecaseProvider
}, req *OpenCardRequest) error {
	fee, err := provider.GetFeeCalculator().CalculateFeeCardWithCache(ctx, provider, &CalculateFeeCardRequest{})
	if err != nil {
		return err
	}

	err = provider.GetTransactionUsecase().CreateTransaction(ctx, &CreateTransactionRequest{
		Amount: req.Amount,
		Fee:    fee,
	})
	if err != nil {
		return err
	}

	return nil

}
