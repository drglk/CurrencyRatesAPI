package app

import (
	"context"
	"currencyapi/internal/cache/redis"
	"currencyapi/internal/clients/cbr"
	"currencyapi/internal/clock"
	"currencyapi/internal/config"
	"currencyapi/internal/dbs/postgres"
	currencyratesrepo "currencyapi/internal/repositories/db/rates"
	"currencyapi/internal/scheduler"
	rateprovider "currencyapi/internal/services/rate_provider"
	ratesaver "currencyapi/internal/services/rate_saver"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

type App struct {
	RateProvider RateProvider
	RateSaver    RateSaver
}

func New(ctx context.Context, log *slog.Logger, location string, extURL string, dbCfg config.DB, cacheConfig config.Cache) (*App, error) {
	db, err := postgres.New(ctx, postgres.Config{
		Addr:     dbCfg.Addr,
		Port:     dbCfg.Port,
		User:     dbCfg.User,
		Password: dbCfg.Password,
		DB:       dbCfg.DB})
	if err != nil {
		log.Error("failed connect to db", slog.String("error", err.Error()))
		return nil, fmt.Errorf("failed connect to db: %w", err)
	}

	cache, err := redis.New(ctx, redis.Config{Addr: cacheConfig.Addr, Password: cacheConfig.Password})
	if err != nil {
		log.Error("failed connect to cache", slog.String("error", err.Error()))
		return nil, fmt.Errorf("failed connect to cache: %w", err)
	}

	currencyRatesRepo := currencyratesrepo.New(db)

	clk, err := clock.New(location)
	if err != nil {
		log.Error("failed to create clock", slog.String("error", err.Error()))
		return nil, fmt.Errorf("failed to create clock: %w", err)
	}

	extProvider, err := cbr.New(&http.Client{
		Transport: nil,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Jar:     nil,
		Timeout: 10 * time.Second,
	}, extURL, location)
	if err != nil {
		log.Error("failed to load external client", slog.String("error", err.Error()))

		return nil, fmt.Errorf("failed to load external client: %w", err)
	}

	rateProvider := rateprovider.New(log, currencyRatesRepo, currencyRatesRepo, cache, clk, extProvider, cacheConfig.DataTTL)

	rateSaver := ratesaver.New(log, currencyRatesRepo, clk, extProvider)

	_, _, err = scheduler.StartDaily(ctx, log, rateSaver, clk)
	if err != nil {
		log.Error("failed to load scheduler", slog.String("error", err.Error()))

		return nil, fmt.Errorf("failed to load scheduler: %w", err)
	}

	return &App{
		RateProvider: rateProvider,
		RateSaver:    rateSaver,
	}, nil
}
