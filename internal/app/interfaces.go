package app

import (
	"context"
	"currencyapi/internal/models"
	"time"
)

type RateProvider interface {
	Rates(ctx context.Context, dateStr string) ([]*models.CurrencyRate, error)
	RateByCode(ctx context.Context, dateStr string, charCode string) (*models.CurrencyRate, error)
}

type RateSaver interface {
	SaveDaily(ctx context.Context, day time.Time) error
}
