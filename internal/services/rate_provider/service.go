package rateprovider

import (
	"context"
	"currencyapi/internal/models"
	"currencyapi/internal/services"
	"errors"
	"log/slog"
	"strings"
	"time"
)

const (
	pkg = "rateProvider/"
)

type Service struct {
	log          *slog.Logger
	rateSaver    services.RateSaver
	rateProvider services.RateProvider
	cache        services.Cache
	clk          services.Clock
	extProvider  services.ExternalRateProvider
	dataTTL      time.Duration
}

func New(
	log *slog.Logger,
	rateSaver services.RateSaver,
	rateProvider services.RateProvider,
	cache services.Cache,
	clk services.Clock,
	extProvider services.ExternalRateProvider,
	dataTTL time.Duration,
) *Service {
	return &Service{
		log:          log,
		rateSaver:    rateSaver,
		rateProvider: rateProvider,
		cache:        cache,
		clk:          clk,
		extProvider:  extProvider,
		dataTTL:      dataTTL,
	}
}

func (s *Service) Rates(ctx context.Context, dateStr string) ([]*models.CurrencyRate, error) {
	op := pkg + "Rates"

	log := s.log.With(slog.String("op", op))

	loc := s.clk.Location()

	day, err := s.dayByString(dateStr, loc)
	if err != nil {
		log.Error("invalid date format", slog.String("date", dateStr), slog.String("error", err.Error()))
		return nil, models.ErrInvalidDateFormat
	}

	dayExt := day.Format(services.DateLayoutExt)

	today := s.clk.Now().In(loc)
	today = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, loc)
	if day.After(today) {
		return nil, models.ErrDateInFuture
	}

	cacheKey := dayExt

	log.Info("attempting to get rates", slog.String("date", dayExt))

	if cRatesJSON, err := s.cache.Get(ctx, cacheKey); err == nil && cRatesJSON != "" {
		log.Info("currency rate found in cache")

		cRates, err := jsonToRates(cRatesJSON)
		if err == nil {
			normalizeDatesTo(cRates, loc)
			return cRates, nil
		} else {
			log.Error("failed to convert currency rates from json", slog.String("error", err.Error()))
		}
	}

	if cRates, err := s.rateProvider.Rates(ctx, day); err == nil {
		log.Info("currency rates found in repository")

		normalizeDatesTo(cRates, loc)

		cRatesJSON, err := ratesToJSON(cRates)
		if err != nil {
			log.Error("failed to convert currency rates to json", slog.String("error", err.Error()))
		} else {
			err = s.cache.Set(ctx, cacheKey, cRatesJSON, s.dataTTL)
			if err != nil {
				log.Warn("failed to set currency rates to cache", slog.String("error", err.Error()))
			}
		}

		return cRates, nil
	} else if !errors.Is(err, models.ErrNotFound) {
		log.Warn("failed to get currency rates from provider", slog.String("error", err.Error()))
	}

	log.Debug("currency rates not found in repository")

	rates, err := s.extProvider.FetchDailyRates(ctx, dayExt)
	if err != nil {
		log.Error("failed to fetch daily rates from external provider", slog.String("error", err.Error()))

		return nil, models.ErrInternal
	}

	normalizeDatesTo(rates, loc)

	if err := s.rateSaver.SaveRates(ctx, day, rates); err != nil {
		log.Error("failed to save rates in repository", slog.String("error", err.Error()))
	}

	cRatesJSON, err := ratesToJSON(rates)
	if err != nil {
		log.Error("failed to convert currency rates to json")
	} else {
		err = s.cache.Set(ctx, cacheKey, cRatesJSON, s.dataTTL)
		if err != nil {
			log.Warn("failed to set currency rates to cache", slog.String("error", err.Error()))
		}
	}

	log.Info("currency rates found successfully")

	return rates, nil
}

func (s *Service) RateByCode(ctx context.Context, dateStr string, charCode string) (*models.CurrencyRate, error) {
	op := pkg + "RateByCode"

	log := s.log.With(slog.String("op", op))

	charCode = strings.TrimSpace(strings.ToUpper(charCode))
	if charCode == "" {
		return nil, models.ErrInvalidCharCode
	}

	loc := s.clk.Location()

	day, err := s.dayByString(dateStr, loc)
	if err != nil {
		log.Error("failed to parse date from input", slog.String("date", dateStr), slog.String("error", err.Error()))
		return nil, err
	}

	dayExt := day.Format(services.DateLayoutExt)

	today := s.clk.Now().In(loc)
	today = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, loc)
	if day.After(today) {
		return nil, models.ErrDateInFuture
	}

	cacheKey := dayExt + "/" + charCode

	log.Info("attempting to get rate by code", slog.String("date", dayExt), slog.String("char_code", charCode))

	if cRateJSON, err := s.cache.Get(ctx, cacheKey); err == nil && cRateJSON != "" {
		log.Info("currency rate found in cache")

		cRate, err := jsonToRate(cRateJSON)
		if err == nil {
			normalizeDatesTo([]*models.CurrencyRate{cRate}, loc)

			return cRate, nil
		} else {
			log.Error("failed to convert json to currency rate")
		}

	}

	if cRate, err := s.rateProvider.RateByCode(ctx, day, charCode); err == nil {
		log.Info("currency rate found in repository")

		normalizeDatesTo([]*models.CurrencyRate{cRate}, loc)

		cRateJSON, err := rateToJSON(cRate)
		if err != nil {
			log.Error("failed to convert currency rate to json")
		} else {
			err = s.cache.Set(ctx, cacheKey, cRateJSON, s.dataTTL)
			if err != nil {
				log.Warn("failed to set currency rate to cache", slog.String("error", err.Error()))
			}
		}

		return cRate, nil
	} else if !errors.Is(err, models.ErrNotFound) {
		log.Warn("failed to get currency rate by code from provider", slog.String("error", err.Error()))
	}

	log.Debug("currency rate not found in repository")

	rates, err := s.extProvider.FetchDailyRates(ctx, dayExt)
	if err != nil {
		log.Error("failed to fetch daily rates from external provider", slog.String("error", err.Error()))

		return nil, models.ErrInternal
	}

	normalizeDatesTo(rates, loc)

	if err := s.rateSaver.SaveRates(ctx, day, rates); err != nil {
		log.Error("failed to save rates in repository", slog.String("error", err.Error()))
	}

	cRate := findRateByCode(rates, charCode)
	if cRate == nil {
		return nil, models.ErrNotFound
	}

	cRateJSON, err := rateToJSON(cRate)
	if err != nil {
		log.Error("failed to convert currency rate to json")
	} else {
		err = s.cache.Set(ctx, cacheKey, cRateJSON, s.dataTTL)
		if err != nil {
			log.Warn("failed to set currency rate json into cache", slog.String("error", err.Error()))
		}
	}

	log.Info("currency rate finded successfully")

	return cRate, nil
}

func (s *Service) dayByString(dateStr string, loc *time.Location) (time.Time, error) {

	if strings.TrimSpace(dateStr) == "" {
		now := s.clk.Now().In(loc)
		dateStr = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc).
			Format(services.DateLayoutExt)
	}

	t, err := time.ParseInLocation(services.DateLayoutExt, dateStr, loc)
	if err != nil {
		return time.Time{}, models.ErrInvalidDateFormat
	}

	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc), nil
}

func findRateByCode(rates []*models.CurrencyRate, charCode string) *models.CurrencyRate {
	for _, v := range rates {
		if v.CharCode == charCode {
			return v
		}
	}

	return nil
}

func normalizeDatesTo(in []*models.CurrencyRate, loc *time.Location) {
	for _, r := range in {
		if r == nil {
			continue
		}
		t := r.Date.In(loc)
		r.Date = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
	}
}
