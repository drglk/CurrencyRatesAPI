package ratesaver

import (
	"context"
	"currencyapi/internal/models"
	"currencyapi/internal/services"
	"log/slog"
	"time"
)

const pkg = "rateSaver/"

type Service struct {
	log         *slog.Logger
	rateSaver   services.RateSaver
	clk         services.Clock
	extProvider services.ExternalRateProvider
}

func New(
	log *slog.Logger,
	rateSaver services.RateSaver,
	clk services.Clock,
	extProvider services.ExternalRateProvider,
) *Service {
	return &Service{
		log:         log,
		rateSaver:   rateSaver,
		clk:         clk,
		extProvider: extProvider,
	}
}

func (s *Service) SaveDaily(ctx context.Context, day time.Time) error {
	op := pkg + "SaveDaily"

	log := s.log.With(slog.String("op", op))

	log.Info("attempting to save daily currency rates")

	day = day.In(s.clk.Location())

	dayExt := day.Format(services.DateLayoutExt)

	rates, err := s.extProvider.FetchDailyRates(ctx, dayExt)
	if err != nil {
		log.Error("failed to fetch daily rates from external provider", slog.String("error", err.Error()))

		return models.ErrInternal
	}

	if err := s.rateSaver.SaveRates(ctx, day, rates); err != nil {
		log.Error("failed to save rates in repository", slog.String("error", err.Error()))
		return models.ErrInternal
	}

	return nil
}
