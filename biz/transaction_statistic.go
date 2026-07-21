package biz

import "context"

type transactionStatisticUsecaseProvider struct {
	uc *TransactionUsecase
}

// 交易统计数据 Provider
type TransactionStatisticUsecaseProvider interface {
	GetTransactionStatistic() TransactionStatistic
}

func (c *transactionStatisticUsecaseProvider) GetTransactionStatistic() TransactionStatistic {
	return c.uc
}

func NewTransactionStatisticUsecaseProvider(uc *TransactionUsecase) TransactionStatisticUsecaseProvider {
	return &transactionStatisticUsecaseProvider{uc: uc}
}

type TransactionStatistic interface {
	CalculateRefundRate(ctx context.Context, accountID int64) (int64, error)
}

type TransactionStatisticUsecase interface {
	CalculateRefundRate(ctx context.Context, accountID int64) (int64, error)
}

// 这里可以使用txUsecase, 也可以单独创建更细的, 由于已经使用了interface, 后期拆分不会导致太大变动
func (c *TransactionUsecase) CalculateRefundRate(ctx context.Context, accountID int64) (int64, error) {
	return 0, nil
}
