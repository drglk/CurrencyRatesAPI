package rateprovider

import (
	"context"
	"currencyapi/internal/models"
	"encoding/json"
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

type mockProvider struct {
	mock.Mock
}

func (m *mockProvider) Rates(ctx context.Context, day time.Time) ([]*models.CurrencyRate, error) {
	args := m.Called(ctx, day)

	if res, ok := args.Get(0).([]*models.CurrencyRate); ok {
		return res, args.Error(1)
	}

	return nil, args.Error(1)
}

func (m *mockProvider) RateByCode(ctx context.Context, day time.Time, charCode string) (*models.CurrencyRate, error) {
	args := m.Called(ctx, day, charCode)

	if res, ok := args.Get(0).(*models.CurrencyRate); ok {
		return res, args.Error(1)
	}

	return nil, args.Error(1)
}

type mockCache struct {
	mock.Mock
}

func (m *mockCache) Get(ctx context.Context, key string) (string, error) {
	args := m.Called(ctx, key)

	if res, ok := args.Get(0).(string); ok {
		return res, args.Error(1)
	}

	return "", args.Error(1)
}

func (m *mockCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	args := m.Called(ctx, key, value, ttl)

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

func TestRates_CacheHitSuccess(t *testing.T) {
	t.Parallel()

	mockClk := new(mockClock)
	mockCache := new(mockCache)
	mockProvider := new(mockProvider)
	mockExternal := new(mockExternalProvider)
	mockSaver := new(mockSaver)

	loc, err := time.LoadLocation("Europe/Moscow")
	assert.NoError(t, err)

	dayNow := time.Date(2025, 8, 10, 0, 0, 0, 0, loc)
	dayFromReq := time.Date(2000, 5, 2, 0, 0, 0, 0, loc)

	s := New(slog.Default(), mockSaver, mockProvider, mockCache, mockClk, mockExternal, time.Hour)

	rates := []*models.CurrencyRate{
		{
			NumCode:   123,
			CharCode:  "USD",
			Nominal:   1,
			Name:      "American Dollar",
			Value:     123.333,
			VunitRate: 123.333,
			Date:      dayFromReq,
		},
		{
			NumCode:   124,
			CharCode:  "USDT",
			Nominal:   10,
			Name:      "American Dollar T",
			Value:     122.332,
			VunitRate: 1.22332,
			Date:      dayFromReq,
		},
	}

	jsonData, err := json.Marshal(rates)

	assert.NoError(t, err)

	mockClk.On("Location").Return(loc)
	mockClk.On("Now").Return(dayNow)

	dayStr := "02/05/2000"
	cacheKey := dayStr

	mockCache.On("Get", mock.Anything, cacheKey).Return(string(jsonData), nil)

	actualRates, err := s.Rates(context.Background(), dayStr)

	assert.NoError(t, err)
	assert.Equal(t, rates, actualRates)

	mockClk.AssertExpectations(t)
	mockCache.AssertExpectations(t)
}

func TestRates_CacheMissSuccess(t *testing.T) {
	t.Parallel()

	mockClk := new(mockClock)
	mockCache := new(mockCache)
	mockProvider := new(mockProvider)
	mockExternal := new(mockExternalProvider)
	mockSaver := new(mockSaver)

	loc, err := time.LoadLocation("Europe/Moscow")
	assert.NoError(t, err)

	dayNow := time.Date(2025, 8, 10, 0, 0, 0, 0, loc)
	dayFromReq := time.Date(2000, 5, 2, 0, 0, 0, 0, loc)

	s := New(slog.Default(), mockSaver, mockProvider, mockCache, mockClk, mockExternal, time.Hour)

	rates := []*models.CurrencyRate{
		{
			NumCode:   123,
			CharCode:  "USD",
			Nominal:   1,
			Name:      "American Dollar",
			Value:     123.333,
			VunitRate: 123.333,
			Date:      dayFromReq,
		},
		{
			NumCode:   124,
			CharCode:  "USDT",
			Nominal:   10,
			Name:      "American Dollar T",
			Value:     122.332,
			VunitRate: 1.22332,
			Date:      dayFromReq,
		},
	}

	jsonData, err := json.Marshal(rates)

	assert.NoError(t, err)

	mockClk.On("Location").Return(loc)
	mockClk.On("Now").Return(dayNow)

	dayStr := "02/05/2000"
	cacheKey := dayStr

	mockCache.On("Get", mock.Anything, cacheKey).Return("", nil)
	mockCache.On("Set", mock.Anything, cacheKey, string(jsonData), time.Hour).Return(nil)

	mockProvider.On("Rates", mock.Anything, dayFromReq).Return(rates, nil)

	actualRates, err := s.Rates(context.Background(), dayStr)

	assert.NoError(t, err)
	assert.Equal(t, rates, actualRates)

	mockClk.AssertExpectations(t)
	mockCache.AssertExpectations(t)
	mockProvider.AssertExpectations(t)
}

func TestRates_RepoMissSuccess(t *testing.T) {
	t.Parallel()

	mockClk := new(mockClock)
	mockCache := new(mockCache)
	mockProvider := new(mockProvider)
	mockExternal := new(mockExternalProvider)
	mockSaver := new(mockSaver)

	loc, err := time.LoadLocation("Europe/Moscow")
	assert.NoError(t, err)

	dayNow := time.Date(2025, 8, 10, 0, 0, 0, 0, loc)
	dayFromReq := time.Date(2000, 5, 2, 0, 0, 0, 0, loc)

	s := New(slog.Default(), mockSaver, mockProvider, mockCache, mockClk, mockExternal, time.Hour)

	rates := []*models.CurrencyRate{
		{
			NumCode:   123,
			CharCode:  "USD",
			Nominal:   1,
			Name:      "American Dollar",
			Value:     123.333,
			VunitRate: 123.333,
			Date:      dayFromReq,
		},
		{
			NumCode:   124,
			CharCode:  "USDT",
			Nominal:   10,
			Name:      "American Dollar T",
			Value:     122.332,
			VunitRate: 1.22332,
			Date:      dayFromReq,
		},
	}

	jsonData, err := json.Marshal(rates)

	assert.NoError(t, err)

	mockClk.On("Location").Return(loc)
	mockClk.On("Now").Return(dayNow)

	dayStr := "02/05/2000"
	cacheKey := dayStr

	mockCache.On("Get", mock.Anything, cacheKey).Return("", nil)
	mockCache.On("Set", mock.Anything, cacheKey, string(jsonData), time.Hour).Return(nil)

	mockProvider.On("Rates", mock.Anything, dayFromReq).Return(([]*models.CurrencyRate)(nil), models.ErrNotFound)

	mockExternal.On("FetchDailyRates", mock.Anything, dayStr).Return(rates, nil)

	mockSaver.On("SaveRates", mock.Anything, dayFromReq, rates).Return(nil)

	actualRates, err := s.Rates(context.Background(), dayStr)

	assert.NoError(t, err)

	assert.Equal(t, rates, actualRates)

	mockClk.AssertExpectations(t)
	mockCache.AssertExpectations(t)
	mockProvider.AssertExpectations(t)
	mockExternal.AssertExpectations(t)
	mockSaver.AssertExpectations(t)
}

func TestRates_ErrInvalidDateFormat(t *testing.T) {
	t.Parallel()

	mockClk := new(mockClock)

	loc, err := time.LoadLocation("Europe/Moscow")
	assert.NoError(t, err)

	s := New(slog.Default(), nil, nil, nil, mockClk, nil, time.Hour)

	mockClk.On("Location").Return(loc)

	dayStr := "00/05/2000"

	actualRates, err := s.Rates(context.Background(), dayStr)

	assert.ErrorIs(t, err, models.ErrInvalidDateFormat)

	assert.Empty(t, actualRates)

	mockClk.AssertExpectations(t)
}

func TestRates_ErrDateInFuture(t *testing.T) {
	t.Parallel()

	mockClk := new(mockClock)

	loc, err := time.LoadLocation("Europe/Moscow")
	assert.NoError(t, err)

	dayNow := time.Date(2025, 8, 10, 0, 0, 0, 0, loc)

	s := New(slog.Default(), nil, nil, nil, mockClk, nil, time.Hour)

	mockClk.On("Location").Return(loc)
	mockClk.On("Now").Return(dayNow)

	dayStr := "01/05/2030"

	actualRates, err := s.Rates(context.Background(), dayStr)

	assert.ErrorIs(t, err, models.ErrDateInFuture)

	assert.Empty(t, actualRates)

	mockClk.AssertExpectations(t)
}

func TestRates_ErrExternalProvider(t *testing.T) {
	t.Parallel()

	mockClk := new(mockClock)
	mockCache := new(mockCache)
	mockProvider := new(mockProvider)
	mockExternal := new(mockExternalProvider)
	mockSaver := new(mockSaver)

	loc, err := time.LoadLocation("Europe/Moscow")
	assert.NoError(t, err)

	dayNow := time.Date(2025, 8, 10, 0, 0, 0, 0, loc)
	dayFromReq := time.Date(2000, 5, 2, 0, 0, 0, 0, loc)

	s := New(slog.Default(), mockSaver, mockProvider, mockCache, mockClk, mockExternal, time.Hour)

	assert.NoError(t, err)

	mockClk.On("Location").Return(loc)
	mockClk.On("Now").Return(dayNow)

	dayStr := "02/05/2000"
	cacheKey := dayStr

	mockCache.On("Get", mock.Anything, cacheKey).Return("", errors.New("some err"))

	mockProvider.On("Rates", mock.Anything, dayFromReq).Return(([]*models.CurrencyRate)(nil), errors.New("some err"))

	mockExternal.On("FetchDailyRates", mock.Anything, cacheKey).Return(([]*models.CurrencyRate)(nil), errors.New("some error"))

	actualRates, err := s.Rates(context.Background(), dayStr)

	assert.ErrorIs(t, err, models.ErrInternal)

	assert.Empty(t, actualRates)

	mockClk.AssertExpectations(t)
	mockCache.AssertExpectations(t)
	mockProvider.AssertExpectations(t)
	mockExternal.AssertExpectations(t)
}

func TestRate_CacheHitSuccess(t *testing.T) {
	t.Parallel()

	mockClk := new(mockClock)
	mockCache := new(mockCache)
	mockProvider := new(mockProvider)
	mockExternal := new(mockExternalProvider)
	mockSaver := new(mockSaver)

	loc, err := time.LoadLocation("Europe/Moscow")
	assert.NoError(t, err)

	dayNow := time.Date(2025, 8, 10, 0, 0, 0, 0, loc)
	dayFromReq := time.Date(2000, 5, 2, 0, 0, 0, 0, loc)

	s := New(slog.Default(), mockSaver, mockProvider, mockCache, mockClk, mockExternal, time.Hour)

	rate := &models.CurrencyRate{
		NumCode:   123,
		CharCode:  "USD",
		Nominal:   1,
		Name:      "American Dollar",
		Value:     123.333,
		VunitRate: 123.333,
		Date:      dayFromReq,
	}

	jsonData, err := json.Marshal(rate)

	assert.NoError(t, err)

	mockClk.On("Location").Return(loc)
	mockClk.On("Now").Return(dayNow)

	dayStr := "02/05/2000"

	cacheKey := dayStr + "/" + "USD"

	mockCache.On("Get", mock.Anything, cacheKey).Return(string(jsonData), nil)

	actualRate, err := s.RateByCode(context.Background(), dayStr, "USD")

	assert.NoError(t, err)
	assert.Equal(t, rate, actualRate)

	mockClk.AssertExpectations(t)
	mockCache.AssertExpectations(t)
}

func TestRate_CacheMissSuccess(t *testing.T) {
	t.Parallel()

	mockClk := new(mockClock)
	mockCache := new(mockCache)
	mockProvider := new(mockProvider)
	mockExternal := new(mockExternalProvider)
	mockSaver := new(mockSaver)

	loc, err := time.LoadLocation("Europe/Moscow")
	assert.NoError(t, err)

	dayNow := time.Date(2025, 8, 10, 0, 0, 0, 0, loc)
	dayFromReq := time.Date(2000, 5, 2, 0, 0, 0, 0, loc)

	s := New(slog.Default(), mockSaver, mockProvider, mockCache, mockClk, mockExternal, time.Hour)

	rate := &models.CurrencyRate{
		NumCode:   123,
		CharCode:  "USD",
		Nominal:   1,
		Name:      "American Dollar",
		Value:     123.333,
		VunitRate: 123.333,
		Date:      dayFromReq,
	}

	jsonData, err := json.Marshal(rate)

	assert.NoError(t, err)

	mockClk.On("Location").Return(loc)
	mockClk.On("Now").Return(dayNow)

	dayStr := "02/05/2000"

	cacheKey := dayStr + "/" + "USD"

	mockCache.On("Get", mock.Anything, cacheKey).Return("", nil)
	mockCache.On("Set", mock.Anything, cacheKey, string(jsonData), time.Hour).Return(nil)

	mockProvider.On("RateByCode", mock.Anything, dayFromReq, "USD").Return(rate, nil)

	actualRate, err := s.RateByCode(context.Background(), dayStr, "USD")

	assert.NoError(t, err)
	assert.Equal(t, rate, actualRate)

	mockClk.AssertExpectations(t)
	mockCache.AssertExpectations(t)
	mockProvider.AssertExpectations(t)
}

func TestRate_RepoMissSuccess(t *testing.T) {
	t.Parallel()

	mockClk := new(mockClock)
	mockCache := new(mockCache)
	mockProvider := new(mockProvider)
	mockExternal := new(mockExternalProvider)
	mockSaver := new(mockSaver)

	loc, err := time.LoadLocation("Europe/Moscow")
	assert.NoError(t, err)

	dayNow := time.Date(2025, 8, 10, 0, 0, 0, 0, loc)
	dayFromReq := time.Date(2000, 5, 2, 0, 0, 0, 0, loc)

	s := New(slog.Default(), mockSaver, mockProvider, mockCache, mockClk, mockExternal, time.Hour)

	rate := &models.CurrencyRate{
		NumCode:   123,
		CharCode:  "USD",
		Nominal:   1,
		Name:      "American Dollar",
		Value:     123.333,
		VunitRate: 123.333,
		Date:      dayFromReq,
	}

	rates := []*models.CurrencyRate{rate}

	jsonData, err := json.Marshal(rate)

	assert.NoError(t, err)

	mockClk.On("Location").Return(loc)
	mockClk.On("Now").Return(dayNow)

	dayStr := "02/05/2000"
	cacheKey := dayStr + "/" + "USD"

	mockCache.On("Get", mock.Anything, cacheKey).Return("", nil)
	mockCache.On("Set", mock.Anything, cacheKey, string(jsonData), time.Hour).Return(nil)

	mockProvider.On("RateByCode", mock.Anything, dayFromReq, "USD").Return(([]*models.CurrencyRate)(nil), models.ErrNotFound)

	mockExternal.On("FetchDailyRates", mock.Anything, dayStr).Return(rates, nil)

	mockSaver.On("SaveRates", mock.Anything, dayFromReq, rates).Return(nil)

	actualRate, err := s.RateByCode(context.Background(), dayStr, "USD")

	assert.NoError(t, err)

	assert.Equal(t, rate, actualRate)

	mockClk.AssertExpectations(t)
	mockCache.AssertExpectations(t)
	mockProvider.AssertExpectations(t)
	mockExternal.AssertExpectations(t)
	mockSaver.AssertExpectations(t)
}

func TestRate_ErrInvalidDateFormat(t *testing.T) {
	t.Parallel()

	mockClk := new(mockClock)

	loc, err := time.LoadLocation("Europe/Moscow")
	assert.NoError(t, err)

	s := New(slog.Default(), nil, nil, nil, mockClk, nil, time.Hour)

	mockClk.On("Location").Return(loc)

	dayStr := "00/05/2000"

	actualRate, err := s.RateByCode(context.Background(), dayStr, "some code")

	assert.ErrorIs(t, err, models.ErrInvalidDateFormat)

	assert.Empty(t, actualRate)

	mockClk.AssertExpectations(t)
}

func TestRate_ErrDateInFuture(t *testing.T) {
	t.Parallel()

	mockClk := new(mockClock)

	loc, err := time.LoadLocation("Europe/Moscow")
	assert.NoError(t, err)

	dayNow := time.Date(2025, 8, 10, 0, 0, 0, 0, loc)

	s := New(slog.Default(), nil, nil, nil, mockClk, nil, time.Hour)

	mockClk.On("Location").Return(loc)
	mockClk.On("Now").Return(dayNow)

	dayStr := "01/05/2030"

	actualRates, err := s.RateByCode(context.Background(), dayStr, "some code")

	assert.ErrorIs(t, err, models.ErrDateInFuture)

	assert.Empty(t, actualRates)

	mockClk.AssertExpectations(t)
}

func TestRate_ErrExternalProvider(t *testing.T) {
	t.Parallel()

	mockClk := new(mockClock)
	mockCache := new(mockCache)
	mockProvider := new(mockProvider)
	mockExternal := new(mockExternalProvider)
	mockSaver := new(mockSaver)

	loc, err := time.LoadLocation("Europe/Moscow")
	assert.NoError(t, err)

	dayNow := time.Date(2025, 8, 10, 0, 0, 0, 0, loc)
	dayFromReq := time.Date(2000, 5, 2, 0, 0, 0, 0, loc)

	s := New(slog.Default(), mockSaver, mockProvider, mockCache, mockClk, mockExternal, time.Hour)

	assert.NoError(t, err)

	mockClk.On("Location").Return(loc)
	mockClk.On("Now").Return(dayNow)

	dayStr := "02/05/2000"
	cacheKey := dayStr + "/" + "USD"

	mockCache.On("Get", mock.Anything, cacheKey).Return("", errors.New("some err"))

	mockProvider.On("RateByCode", mock.Anything, dayFromReq, "USD").Return(([]*models.CurrencyRate)(nil), errors.New("some err"))

	mockExternal.On("FetchDailyRates", mock.Anything, dayStr).Return(([]*models.CurrencyRate)(nil), errors.New("some error"))

	actualRate, err := s.RateByCode(context.Background(), dayStr, "USD")

	assert.ErrorIs(t, err, models.ErrInternal)

	assert.Empty(t, actualRate)

	mockClk.AssertExpectations(t)
	mockCache.AssertExpectations(t)
	mockProvider.AssertExpectations(t)
	mockExternal.AssertExpectations(t)
}

func TestDayByString(t *testing.T) {
	t.Parallel()

	loc, err := time.LoadLocation("Europe/Moscow")
	assert.NoError(t, err)

	dayNow := time.Date(2001, 03, 30, 0, 0, 0, 0, loc)

	mockClk := new(mockClock)

	mockClk.On("Now").Return(dayNow)

	s := New(slog.Default(), nil, nil, nil, mockClk, nil, time.Hour)

	tests := []struct {
		name    string
		value   string
		want    time.Time
		wantErr error
		ok      bool
	}{
		{
			name:    "valid input",
			value:   "30/03/2000",
			want:    time.Date(2000, 03, 30, 0, 0, 0, 0, loc),
			wantErr: nil,
			ok:      true,
		},
		{
			name:    "empty input",
			value:   "",
			want:    dayNow,
			wantErr: nil,
			ok:      true,
		},
		{
			name:    "invalid day format input",
			value:   "00/02/2000",
			want:    time.Time{},
			wantErr: models.ErrInvalidDateFormat,
			ok:      false,
		},
		{
			name:    "invalid month format input",
			value:   "01/13/2000",
			want:    time.Time{},
			wantErr: models.ErrInvalidDateFormat,
			ok:      false,
		},
		{
			name:    "invalid year format input",
			value:   "01/12/",
			want:    time.Time{},
			wantErr: models.ErrInvalidDateFormat,
			ok:      false,
		},
		{
			name:    "day overflow input",
			value:   "30/02/2000",
			want:    time.Time{},
			wantErr: models.ErrInvalidDateFormat,
			ok:      false,
		},
		{
			name:    "month overflow input",
			value:   "30/13/2000",
			want:    time.Time{},
			wantErr: models.ErrInvalidDateFormat,
			ok:      false,
		},
		{
			name:    "invalid text input",
			value:   "aasgags",
			want:    time.Time{},
			wantErr: models.ErrInvalidDateFormat,
			ok:      false,
		},
	}

	for _, test := range tests {
		actualDay, err := s.dayByString(test.value, loc)
		if test.ok {
			assert.NoError(t, err, test.name)
		} else {
			assert.ErrorIs(t, err, test.wantErr, test.name)
		}
		assert.Equal(t, test.want, actualDay, test.name)
	}

	mockClk.AssertExpectations(t)
}

func TestNormalizeDatesTo(t *testing.T) {
	t.Parallel()

	nLoc, err := time.LoadLocation("Africa/Nairobi")
	assert.NoError(t, err)

	mLoc, err := time.LoadLocation("Europe/Moscow")
	assert.NoError(t, err)

	dayNLoc := time.Date(2000, 5, 2, 0, 0, 0, 0, nLoc)
	dayMLoc := time.Date(2000, 5, 2, 0, 0, 0, 0, mLoc)

	rates := []*models.CurrencyRate{
		{
			NumCode:   123,
			CharCode:  "USD",
			Nominal:   1,
			Name:      "American Dollar",
			Value:     123.333,
			VunitRate: 123.333,
			Date:      dayNLoc,
		},
		{
			NumCode:   124,
			CharCode:  "USDT",
			Nominal:   10,
			Name:      "American Dollar T",
			Value:     122.332,
			VunitRate: 1.22332,
			Date:      dayNLoc,
		},
	}

	normalizeDatesTo(rates, mLoc)

	for _, rate := range rates {
		assert.Equal(t, dayMLoc, rate.Date)
	}
}
