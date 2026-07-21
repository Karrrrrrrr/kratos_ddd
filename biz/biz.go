package biz

import (
	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	NewCardUsecase,
	NewFeeUsecase,
	NewTransactionUsecase,

	NewCardUsecaseProvider,
	NewFeeUsecaseProvider,
	NewTransactionUsecaseProvider,
	NewFeeCalculatorProvider,
	NewTransactionStatisticUsecaseProvider,
)
