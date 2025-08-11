package server

import (
	"context"
	"currencyapi/internal/config"
	"currencyapi/internal/http/handlers/currency"
	"currencyapi/internal/http/middleware"
	"currencyapi/internal/models"
	utils "currencyapi/internal/utils/http_errors"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

func NewHandler(log *slog.Logger, rateProvider RateProvider) http.Handler {
	r := mux.NewRouter()
	r.Use(middleware.Logger(log))
	setupRoutes(r, log, rateProvider)
	return r
}

func StartServer(
	ctx context.Context,
	cfg *config.HTTPServer,
	log *slog.Logger,
	rateProvider RateProvider,
) error {
	r := mux.NewRouter()

	r.Use(middleware.Logger(log))

	setupRoutes(r, log, rateProvider)

	srv := &http.Server{
		Addr:         cfg.Address,
		ReadTimeout:  cfg.Timeout,
		WriteTimeout: cfg.Timeout,
		IdleTimeout:  cfg.IdleTimeout,
		Handler:      r,
	}

	errChan := make(chan error, 1)

	go func() {
		log.Info("server started", slog.String("address", cfg.Address))
		if err := srv.ListenAndServe(); err != nil {
			if errors.Is(err, http.ErrServerClosed) {
				log.Info("server closed gracefully")
			} else {
				log.Error("could not start server:", "error", err)
				errChan <- err
			}
		}
	}()
	select {
	case <-ctx.Done():
		log.Info("shutting down server...")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Error("error shutting down server", "error", err)
			return err
		}
		log.Info("server exited gracefully")
		return nil
	case err := <-errChan:
		return err
	}

}

func setupRoutes(r *mux.Router, log *slog.Logger, rateProvider RateProvider) {
	r.HandleFunc("/currency", func(w http.ResponseWriter, r *http.Request) {
		val := r.URL.Query().Get("val")
		if val != "" {
			currency.GetByVal(r.Context(), log, w, r, val, rateProvider)
			return
		} else {
			currency.Get(r.Context(), log, w, r, rateProvider)
		}
	}).Methods(http.MethodGet)

	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}).Methods(http.MethodGet)

	r.MethodNotAllowedHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		utils.WriteJSONError(w, http.StatusMethodNotAllowed, models.ErrMethodNotAllowed.Error())
	})
}
