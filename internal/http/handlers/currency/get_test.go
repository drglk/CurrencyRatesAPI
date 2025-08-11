package currency

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"currencyapi/internal/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockProvider struct {
	mock.Mock
}

func (m *mockProvider) Rates(ctx context.Context, dateStr string) ([]*models.CurrencyRate, error) {
	args := m.Called(ctx, dateStr)

	if rates, ok := args.Get(0).([]*models.CurrencyRate); ok {
		return rates, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockProvider) RateByCode(ctx context.Context, dateStr string, charCode string) (*models.CurrencyRate, error) {
	args := m.Called(ctx, dateStr, charCode)

	if rates, ok := args.Get(0).(*models.CurrencyRate); ok {
		return rates, args.Error(1)
	}
	return nil, args.Error(1)
}

func TestGet_Success(t *testing.T) {
	t.Parallel()

	mockProvider := new(mockProvider)

	req := httptest.NewRequest(http.MethodGet, "/currency?date=30/03/2025", nil)
	rr := httptest.NewRecorder()

	loc, err := time.LoadLocation("Europe/Moscow")

	assert.NoError(t, err)

	day := time.Now().In(loc)

	rates := []*models.CurrencyRate{
		{
			NumCode:   123,
			CharCode:  "USD",
			Nominal:   1,
			Name:      "American Dollar",
			Value:     123.333,
			VunitRate: 123.333,
			Date:      day,
		},
		{
			NumCode:   124,
			CharCode:  "USDT",
			Nominal:   10,
			Name:      "American Dollar T",
			Value:     122.332,
			VunitRate: 1.22332,
			Date:      day,
		},
	}

	mockProvider.On("Rates", mock.Anything, "30/03/2025").
		Return(rates, nil)

	ctx := context.Background()
	log := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{}))
	Get(ctx, log, rr, req, mockProvider)

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.Equal(t, "application/json; charset=utf-8", rr.Header().Get("Content-Type"))

	type respDTO struct {
		Data []models.CurrencyRate `json:"data"`
	}
	var resp respDTO
	assert.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))

	for i := range resp.Data {
		resp.Data[i].Date = resp.Data[i].Date.In(loc)
	}

	assert.Len(t, resp.Data, len(rates))
	assert.Equal(t, *rates[0], resp.Data[0])
	assert.Equal(t, *rates[1], resp.Data[1])

	mockProvider.AssertExpectations(t)
}

func TestGet_RatesNotFound(t *testing.T) {
	t.Parallel()

	mockProvider := new(mockProvider)

	req := httptest.NewRequest(http.MethodGet, "/currency?date=30/03/2025", nil)
	rr := httptest.NewRecorder()

	mockProvider.On("Rates", mock.Anything, "30/03/2025").
		Return(([]*models.CurrencyRate)(nil), models.ErrNotFound)

	ctx := context.Background()
	log := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{}))
	Get(ctx, log, rr, req, mockProvider)

	assert.Equal(t, http.StatusNotFound, rr.Code)
	assert.Contains(t, rr.Body.String(), "currency rates not found")

	mockProvider.AssertExpectations(t)
}

func TestGet_DateInFuture(t *testing.T) {
	t.Parallel()

	mockProvider := new(mockProvider)

	req := httptest.NewRequest(http.MethodGet, "/currency?date=30/03/2025", nil)
	rr := httptest.NewRecorder()

	mockProvider.On("Rates", mock.Anything, "30/03/2025").
		Return(([]*models.CurrencyRate)(nil), models.ErrDateInFuture)

	ctx := context.Background()
	log := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{}))
	Get(ctx, log, rr, req, mockProvider)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Contains(t, rr.Body.String(), "date in the future")

	mockProvider.AssertExpectations(t)
}

func TestGet_InvalidDateFormat(t *testing.T) {
	t.Parallel()

	mockProvider := new(mockProvider)

	req := httptest.NewRequest(http.MethodGet, "/currency?date=30/03/2025", nil)
	rr := httptest.NewRecorder()

	mockProvider.On("Rates", mock.Anything, "30/03/2025").
		Return(([]*models.CurrencyRate)(nil), models.ErrInvalidDateFormat)

	ctx := context.Background()
	log := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{}))
	Get(ctx, log, rr, req, mockProvider)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Contains(t, rr.Body.String(), models.ErrInvalidDateFormat.Error())

	mockProvider.AssertExpectations(t)
}

func TestGet_OtherErr(t *testing.T) {
	t.Parallel()

	mockProvider := new(mockProvider)

	req := httptest.NewRequest(http.MethodGet, "/currency?date=30/03/2025", nil)
	rr := httptest.NewRecorder()

	someErr := errors.New("some error")

	mockProvider.On("Rates", mock.Anything, "30/03/2025").
		Return(([]*models.CurrencyRate)(nil), someErr)

	ctx := context.Background()
	log := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{}))
	Get(ctx, log, rr, req, mockProvider)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	assert.Contains(t, rr.Body.String(), models.ErrInternal.Error())

	mockProvider.AssertExpectations(t)
}

func TestGetByVal_Success(t *testing.T) {
	t.Parallel()

	mockProvider := new(mockProvider)

	req := httptest.NewRequest(http.MethodGet, "/currency?date=30/03/2025&val=USD", nil)
	rr := httptest.NewRecorder()

	loc, err := time.LoadLocation("Europe/Moscow")

	assert.NoError(t, err)

	day := time.Now().In(loc)

	charCode := "USD"

	rate := &models.CurrencyRate{
		NumCode:   123,
		CharCode:  "USD",
		Nominal:   1,
		Name:      "American Dollar",
		Value:     123.333,
		VunitRate: 123.333,
		Date:      day,
	}

	mockProvider.On("RateByCode", mock.Anything, "30/03/2025", charCode).
		Return(rate, nil)

	ctx := context.Background()
	log := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{}))
	GetByVal(ctx, log, rr, req, charCode, mockProvider)

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.Equal(t, "application/json; charset=utf-8", rr.Header().Get("Content-Type"))

	type respDTO struct {
		Data []models.CurrencyRate `json:"data"`
	}

	var resp respDTO
	assert.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))

	for i := range resp.Data {
		resp.Data[i].Date = resp.Data[i].Date.In(loc)
	}

	assert.Equal(t, *rate, resp.Data[0])

	mockProvider.AssertExpectations(t)
}

func TestGetByVal_RateNotFound(t *testing.T) {
	t.Parallel()

	mockProvider := new(mockProvider)

	req := httptest.NewRequest(http.MethodGet, "/currency?date=30/03/2025&val=USD", nil)
	rr := httptest.NewRecorder()

	charCode := "USD"

	mockProvider.On("RateByCode", mock.Anything, "30/03/2025", charCode).
		Return((*models.CurrencyRate)(nil), models.ErrNotFound)

	ctx := context.Background()
	log := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{}))
	GetByVal(ctx, log, rr, req, charCode, mockProvider)

	assert.Equal(t, http.StatusNotFound, rr.Code)
	assert.Contains(t, rr.Body.String(), "currency rate with val=USD not found")

	mockProvider.AssertExpectations(t)
}

func TestGetByVal_DateInFuture(t *testing.T) {
	t.Parallel()

	mockProvider := new(mockProvider)

	req := httptest.NewRequest(http.MethodGet, "/currency?date=30/03/2025&val=USD", nil)
	rr := httptest.NewRecorder()

	charCode := "USD"

	mockProvider.On("RateByCode", mock.Anything, "30/03/2025", charCode).
		Return((*models.CurrencyRate)(nil), models.ErrDateInFuture)

	ctx := context.Background()
	log := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{}))
	GetByVal(ctx, log, rr, req, charCode, mockProvider)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Contains(t, rr.Body.String(), "date in the future")

	mockProvider.AssertExpectations(t)
}

func TestGetByVal_InvalidDateFormat(t *testing.T) {
	t.Parallel()

	mockProvider := new(mockProvider)

	req := httptest.NewRequest(http.MethodGet, "/currency?date=30/03/2025&val=USD", nil)
	rr := httptest.NewRecorder()

	charCode := "USD"

	mockProvider.On("RateByCode", mock.Anything, "30/03/2025", charCode).
		Return((*models.CurrencyRate)(nil), models.ErrInvalidDateFormat)

	ctx := context.Background()
	log := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{}))
	GetByVal(ctx, log, rr, req, charCode, mockProvider)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Contains(t, rr.Body.String(), "invalid date format")

	mockProvider.AssertExpectations(t)
}

func TestGetByVal_InvalidCharCode(t *testing.T) {
	t.Parallel()

	mockProvider := new(mockProvider)

	req := httptest.NewRequest(http.MethodGet, "/currency?date=30/03/2025&val=USD", nil)
	rr := httptest.NewRecorder()

	charCode := ""

	mockProvider.On("RateByCode", mock.Anything, "30/03/2025", charCode).
		Return((*models.CurrencyRate)(nil), models.ErrInvalidCharCode)

	ctx := context.Background()
	log := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{}))
	GetByVal(ctx, log, rr, req, charCode, mockProvider)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Contains(t, rr.Body.String(), models.ErrInvalidCharCode.Error())

	mockProvider.AssertExpectations(t)
}

func TestGetByVal_OtherErr(t *testing.T) {
	t.Parallel()

	mockProvider := new(mockProvider)

	req := httptest.NewRequest(http.MethodGet, "/currency?date=30/03/2025&val=USD", nil)
	rr := httptest.NewRecorder()

	charCode := ""

	someErr := errors.New("some error")

	mockProvider.On("RateByCode", mock.Anything, "30/03/2025", charCode).
		Return((*models.CurrencyRate)(nil), someErr)

	ctx := context.Background()
	log := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{}))
	GetByVal(ctx, log, rr, req, charCode, mockProvider)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	assert.Contains(t, rr.Body.String(), models.ErrInternal.Error())

	mockProvider.AssertExpectations(t)
}
