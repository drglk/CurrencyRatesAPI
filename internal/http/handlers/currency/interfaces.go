package currency

import (
	"context"
	"currencyapi/internal/models"
)

const pkg = "handlersCurrency/"

type RateProvider interface {
	Rates(ctx context.Context, dateStr string) ([]*models.CurrencyRate, error)
	RateByCode(ctx context.Context, dateStr string, charCode string) (*models.CurrencyRate, error)
}
