package currency

import (
	"context"
	"currencyapi/internal/models"
	utils "currencyapi/internal/utils/http_errors"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
)

func Get(ctx context.Context, log *slog.Logger, w http.ResponseWriter, r *http.Request, rp RateProvider) {
	op := pkg + "Get"

	log = log.With(slog.String("op", op))

	dateStr := r.URL.Query().Get("date")

	cRates, err := rp.Rates(ctx, dateStr)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			log.Warn("currency rates not found")
			utils.WriteJSONError(w, http.StatusNotFound, "currency rates not found")
			return
		}
		if errors.Is(err, models.ErrDateInFuture) {
			log.Info("date in the future")
			utils.WriteJSONError(w, http.StatusBadRequest, "date in the future")
			return
		}
		if errors.Is(err, models.ErrInvalidDateFormat) {
			log.Info("invalid date format")
			utils.WriteJSONError(w, http.StatusBadRequest, models.ErrInvalidDateFormat.Error())
			return
		}

		log.Error("failed to get rates", slog.String("error", err.Error()))
		utils.WriteJSONError(w, http.StatusInternalServerError, models.ErrInternal.Error())
		return
	}

	response := map[string]any{
		"data": cRates,
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Error("failed to write response", slog.String("error", err.Error()))
	}
}

func GetByVal(ctx context.Context, log *slog.Logger, w http.ResponseWriter, r *http.Request, val string, rp RateProvider) {
	op := pkg + "GetByVal"

	log = log.With(slog.String("op", op))

	dateStr := r.URL.Query().Get("date")

	cRate, err := rp.RateByCode(ctx, dateStr, val)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			log.Warn("currency rate not found", slog.String("val", val))
			utils.WriteJSONError(w, http.StatusNotFound, fmt.Sprintf("currency rate with val=%s not found", val))
			return
		}
		if errors.Is(err, models.ErrDateInFuture) {
			log.Info("date in the future")
			utils.WriteJSONError(w, http.StatusBadRequest, "date in the future")
			return
		}
		if errors.Is(err, models.ErrInvalidDateFormat) {
			log.Info("invalid date format")
			utils.WriteJSONError(w, http.StatusBadRequest, models.ErrInvalidDateFormat.Error())
			return
		}
		if errors.Is(err, models.ErrInvalidCharCode) {
			log.Info("invalid char code")
			utils.WriteJSONError(w, http.StatusBadRequest, models.ErrInvalidCharCode.Error())
			return
		}

		log.Error("failed to get rate by value", slog.String("error", err.Error()))
		utils.WriteJSONError(w, http.StatusInternalServerError, models.ErrInternal.Error())
		return
	}

	response := map[string]any{
		"data": []*models.CurrencyRate{cRate},
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Error("failed to write response", slog.String("error", err.Error()))
	}
}
