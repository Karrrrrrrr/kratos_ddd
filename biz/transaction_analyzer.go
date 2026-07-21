package biz

import "context"

func NewTransactionAnalyzerProvider(uc *TransactionUsecase) TransactionAnalyzerProvider {
	return &transactionAnalyzerProvider{analyzer: uc}
}

type transactionAnalyzerProvider struct {
	analyzer TransactionAnalyzer
}

func (p *transactionAnalyzerProvider) GetTransactionAnalyzer() TransactionAnalyzer {
	return p.analyzer
}

// TransactionAnalyzer provides transaction analysis capabilities for other domains.
type TransactionAnalyzerProvider interface {
	GetTransactionAnalyzer() TransactionAnalyzer
}

type TransactionAnalyzer interface {
	CalculateRefundRate(ctx context.Context, accountID int64) (int64, error)
}

// 这里可以使用txUsecase, 也可以单独创建更细的, 由于已经使用了interface, 后期拆分不会导致太大变动
func (c *TransactionUsecase) CalculateRefundRate(ctx context.Context, accountID int64) (int64, error) {
	return 0, nil
}
