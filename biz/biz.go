package biz

import (
	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	NewCardUsecase,
	NewFeeUsecase,
	NewTransactionUsecase,

	NewTransactionCreatorProvider,
	NewFeeCalculatorProvider,
	NewTransactionAnalyzerProvider,
)
