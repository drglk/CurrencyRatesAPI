package ratesaver

import (
	"context"
	"currencyapi/internal/models"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockSaver struct {
	mock.Mock
}

func (m *mockSaver) SaveRates(ctx context.Context, day time.Time, rates []*models.CurrencyRate) error {
	args := m.Called(ctx, day, rates)
	return args.Error(0)
}

type mockClock struct {
	mock.Mock
}

func (m *mockClock) Now() time.Time {
	args := m.Called()

	if t, ok := args.Get(0).(time.Time); ok {
		return t
	}

	return time.Time{}
}

func (m *mockClock) Location() *time.Location {
	args := m.Called()

	if loc, ok := args.Get(0).(*time.Location); ok {
		return loc
	}

	return nil
}

type mockExternalProvider struct {
	mock.Mock
}

func (m *mockExternalProvider) FetchDailyRates(ctx context.Context, date string) ([]*models.CurrencyRate, error) {
	args := m.Called(ctx, date)

	if rates, ok := args.Get(0).([]*models.CurrencyRate); ok {
		return rates, args.Error(1)
	}
	return nil, args.Error(1)
}

func TestSaveDaily_Success(t *testing.T) {
	t.Parallel()

	mockClk := new(mockClock)
	mockExternal := new(mockExternalProvider)
	mockSaver := new(mockSaver)

	loc, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		t.Fatalf("failed to load location")
	}

	day := time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, loc)

	s := New(slog.Default(), mockSaver, mockClk, mockExternal)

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

	mockClk.On("Location").Return(loc)

	mockExternal.On("FetchDailyRates", mock.Anything, mock.Anything).Return(rates, nil)

	mockSaver.On("SaveRates", mock.Anything, day, rates).Return(nil)

	err = s.SaveDaily(context.Background(), day)

	assert.NoError(t, err)

	mockClk.AssertExpectations(t)
	mockExternal.AssertExpectations(t)
	mockSaver.AssertExpectations(t)
}

func TestSaveDaily_FetchDailyErr(t *testing.T) {
	t.Parallel()

	mockClk := new(mockClock)
	mockExternal := new(mockExternalProvider)

	loc, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		t.Fatalf("failed to load location")
	}

	day := time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, loc)

	s := New(slog.Default(), nil, mockClk, mockExternal)

	mockClk.On("Location").Return(loc)

	mockExternal.On("FetchDailyRates", mock.Anything, mock.Anything).Return(([]*models.CurrencyRate)(nil), errors.New("some error"))

	err = s.SaveDaily(context.Background(), day)

	assert.ErrorIs(t, err, models.ErrInternal)

	mockClk.AssertExpectations(t)
	mockExternal.AssertExpectations(t)
}

func TestSaveDaily_SaveRatesErr(t *testing.T) {
	t.Parallel()

	mockClk := new(mockClock)
	mockExternal := new(mockExternalProvider)
	mockSaver := new(mockSaver)

	loc, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		t.Fatalf("failed to load location")
	}

	day := time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, loc)

	s := New(slog.Default(), mockSaver, mockClk, mockExternal)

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

	mockClk.On("Location").Return(loc)

	mockExternal.On("FetchDailyRates", mock.Anything, mock.Anything).Return(rates, nil)

	mockSaver.On("SaveRates", mock.Anything, day, rates).Return(errors.New("some error"))

	err = s.SaveDaily(context.Background(), day)

	assert.ErrorIs(t, err, models.ErrInternal)

	mockClk.AssertExpectations(t)
	mockExternal.AssertExpectations(t)
	mockSaver.AssertExpectations(t)
}
