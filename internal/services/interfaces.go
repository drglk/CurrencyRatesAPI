package services

import (
	"context"
	"currencyapi/internal/models"
	"time"
)

const (
	DateLayoutExt = "02/01/2006"
)

type RateSaver interface {
	SaveRates(ctx context.Context, day time.Time, rates []*models.CurrencyRate) error
}

type RateProvider interface {
	RateByCode(ctx context.Context, day time.Time, charCode string) (*models.CurrencyRate, error)
	Rates(ctx context.Context, day time.Time) ([]*models.CurrencyRate, error)
}

type ExternalRateProvider interface {
	FetchDailyRates(ctx context.Context, date string) ([]*models.CurrencyRate, error)
}

type Cache interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error
}

type Clock interface {
	Now() time.Time
	Location() *time.Location
}
