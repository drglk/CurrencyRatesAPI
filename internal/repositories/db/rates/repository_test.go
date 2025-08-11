package currencyratesrepo

import (
	"context"
	"currencyapi/internal/models"
	"database/sql"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
)

func TestRates_Success(t *testing.T) {
	t.Parallel()

	db, mock, _ := sqlmock.New()
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")

	repo := New(sqlxDB)

	loc, err := time.LoadLocation("Europe/Moscow")

	assert.NoError(t, err)

	day := time.Now().In(loc)

	expRates := []*models.CurrencyRate{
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

	rows := sqlmock.NewRows([]string{
		"num_code", "char_code", "name", "nominal", "value", "vunit_rate", "date",
	}).AddRow("123", "USD", "American Dollar", "1", "123.333", "123.333", day).
		AddRow("124", "USDT", "American Dollar T", "10", "122.332", "1.22332", day)

	mock.ExpectQuery(`SELECT
		c\.num_code AS num_code,
		c\.char_code AS char_code,
		c\.name AS name,
		cr\.nominal AS nominal,
		cr\.value AS value,
		cr\.vunit_rate AS vunit_rate,
		cr\.rate_date AS date
	FROM currencies c
	INNER JOIN currencies_rates cr ON cr\.currency_id = c\.id*`).
		WithArgs(day).
		WillReturnRows(rows)

	rates, err := repo.Rates(context.Background(), day)
	assert.NoError(t, err)
	assert.Len(t, rates, 2)

	assert.Equal(t, "USD", rates[0].CharCode)
	assert.Equal(t, "USDT", rates[1].CharCode)

	assert.Equal(t, expRates, rates)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestRates_NoRows(t *testing.T) {
	t.Parallel()

	db, mock, _ := sqlmock.New()
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")

	repo := New(sqlxDB)

	loc, err := time.LoadLocation("Europe/Moscow")

	assert.NoError(t, err)

	day := time.Now().In(loc)

	mock.ExpectQuery(`SELECT
		c\.num_code AS num_code,
		c\.char_code AS char_code,
		c\.name AS name,
		cr\.nominal AS nominal,
		cr\.value AS value,
		cr\.vunit_rate AS vunit_rate,
		cr\.rate_date AS date
	FROM currencies c
	INNER JOIN currencies_rates cr ON cr\.currency_id = c\.id*`).
		WithArgs(day).
		WillReturnError(sql.ErrNoRows)

	rates, err := repo.Rates(context.Background(), day)
	assert.ErrorIs(t, err, models.ErrNotFound)
	assert.Empty(t, rates)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestRates_NoRates(t *testing.T) {
	t.Parallel()

	db, mock, _ := sqlmock.New()
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")

	repo := New(sqlxDB)

	loc, err := time.LoadLocation("Europe/Moscow")

	assert.NoError(t, err)

	day := time.Now().In(loc)

	rows := sqlmock.NewRows([]string{
		"num_code", "char_code", "name", "nominal", "value", "vunit_rate", "date",
	})

	mock.ExpectQuery(`SELECT
		c\.num_code AS num_code,
		c\.char_code AS char_code,
		c\.name AS name,
		cr\.nominal AS nominal,
		cr\.value AS value,
		cr\.vunit_rate AS vunit_rate,
		cr\.rate_date AS date
	FROM currencies c
	INNER JOIN currencies_rates cr ON cr\.currency_id = c\.id*`).
		WithArgs(day).
		WillReturnRows(rows)

	rates, err := repo.Rates(context.Background(), day)
	assert.ErrorIs(t, err, models.ErrNotFound)
	assert.Empty(t, rates)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestRates_OtherErr(t *testing.T) {
	t.Parallel()

	db, mock, _ := sqlmock.New()
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")

	repo := New(sqlxDB)

	loc, err := time.LoadLocation("Europe/Moscow")

	assert.NoError(t, err)

	day := time.Now().In(loc)

	someErr := errors.New("some error")

	mock.ExpectQuery(`SELECT
		c\.num_code AS num_code,
		c\.char_code AS char_code,
		c\.name AS name,
		cr\.nominal AS nominal,
		cr\.value AS value,
		cr\.vunit_rate AS vunit_rate,
		cr\.rate_date AS date
	FROM currencies c
	INNER JOIN currencies_rates cr ON cr\.currency_id = c\.id*`).
		WithArgs(day).
		WillReturnError(someErr)

	rates, err := repo.Rates(context.Background(), day)
	assert.ErrorIs(t, err, someErr)
	assert.Empty(t, rates)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestRateByCode_Success(t *testing.T) {
	t.Parallel()

	db, mock, _ := sqlmock.New()
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")

	repo := New(sqlxDB)

	loc, err := time.LoadLocation("Europe/Moscow")

	assert.NoError(t, err)

	day := time.Now().In(loc)

	charCode := "USD"

	expRate := &models.CurrencyRate{

		NumCode:   123,
		CharCode:  charCode,
		Nominal:   1,
		Name:      "American Dollar",
		Value:     123.333,
		VunitRate: 123.333,
		Date:      day,
	}

	rows := sqlmock.NewRows([]string{
		"num_code", "char_code", "name", "nominal", "value", "vunit_rate", "date",
	}).AddRow("123", "USD", "American Dollar", "1", "123.333", "123.333", day)

	mock.ExpectQuery(`SELECT
		c\.num_code AS num_code,
		c\.char_code AS char_code,
		c\.name AS name,
		cr\.nominal AS nominal,
		cr\.value AS value,
		cr\.vunit_rate AS vunit_rate,
		cr\.rate_date AS date
	FROM currencies c
	INNER JOIN currencies_rates cr ON cr\.currency_id = c\.id*`).
		WithArgs(day, charCode).
		WillReturnRows(rows)

	rate, err := repo.RateByCode(context.Background(), day, charCode)
	assert.NoError(t, err)

	assert.Equal(t, expRate, rate)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestRateByCode_NoRows(t *testing.T) {
	t.Parallel()

	db, mock, _ := sqlmock.New()
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")

	repo := New(sqlxDB)

	loc, err := time.LoadLocation("Europe/Moscow")

	assert.NoError(t, err)

	day := time.Now().In(loc)

	charCode := "USD"

	mock.ExpectQuery(`SELECT
		c\.num_code AS num_code,
		c\.char_code AS char_code,
		c\.name AS name,
		cr\.nominal AS nominal,
		cr\.value AS value,
		cr\.vunit_rate AS vunit_rate,
		cr\.rate_date AS date
	FROM currencies c
	INNER JOIN currencies_rates cr ON cr\.currency_id = c\.id*`).
		WithArgs(day, charCode).
		WillReturnError(sql.ErrNoRows)

	rate, err := repo.RateByCode(context.Background(), day, charCode)
	assert.ErrorIs(t, err, models.ErrNotFound)
	assert.Empty(t, rate)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestRateByCode_OtherErr(t *testing.T) {
	t.Parallel()

	db, mock, _ := sqlmock.New()
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")

	repo := New(sqlxDB)

	loc, err := time.LoadLocation("Europe/Moscow")

	assert.NoError(t, err)

	day := time.Now().In(loc)

	charCode := "USD"

	someErr := errors.New("some error")

	mock.ExpectQuery(`SELECT
		c\.num_code AS num_code,
		c\.char_code AS char_code,
		c\.name AS name,
		cr\.nominal AS nominal,
		cr\.value AS value,
		cr\.vunit_rate AS vunit_rate,
		cr\.rate_date AS date
	FROM currencies c
	INNER JOIN currencies_rates cr ON cr\.currency_id = c\.id*`).
		WithArgs(day, charCode).
		WillReturnError(someErr)

	rate, err := repo.RateByCode(context.Background(), day, charCode)
	assert.ErrorIs(t, err, someErr)
	assert.Empty(t, rate)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestSaveRates_Success(t *testing.T) {
	t.Parallel()

	db, mock, _ := sqlmock.New()
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")

	repo := New(sqlxDB)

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

	mock.ExpectBegin()

	stmtCurrency := regexp.QuoteMeta(`
	INSERT INTO currencies (num_code, char_code, name)
	VALUES ($1, $2, $3)
	ON CONFLICT (char_code) DO UPDATE
		SET name = EXCLUDED.name
	RETURNING id`)

	stmtRate := regexp.QuoteMeta(`
	INSERT INTO currencies_rates(currency_id, nominal, value, vunit_rate, rate_date)
	VALUES ($1, $2, $3, $4, $5) 
	ON CONFLICT (currency_id, rate_date) DO UPDATE
		SET nominal = EXCLUDED.nominal,
			value = EXCLUDED.value,
			vunit_rate = EXCLUDED.vunit_rate`)

	prepCurrency := mock.ExpectPrepare(stmtCurrency)
	prepRate := mock.ExpectPrepare(stmtRate)

	for i, rate := range rates {
		id := int64(i + 1)

		prepCurrency.
			ExpectQuery().
			WithArgs(rate.NumCode, rate.CharCode, rate.Name).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(id))
		prepRate.
			ExpectExec().
			WithArgs(id, rate.Nominal, rate.Value, rate.VunitRate, day).
			WillReturnResult(sqlmock.NewResult(0, 1))
	}

	mock.ExpectCommit()
	err = repo.SaveRates(context.Background(), day, rates)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestSaveRates_SomeBeginTxErr(t *testing.T) {
	t.Parallel()

	db, mock, _ := sqlmock.New()
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")

	repo := New(sqlxDB)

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

	someErr := errors.New("some error")

	mock.ExpectBegin().WillReturnError(someErr)

	err = repo.SaveRates(context.Background(), day, rates)
	assert.ErrorIs(t, err, someErr)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestSaveRates_SomeCurrencyStmtPrepareErr(t *testing.T) {
	t.Parallel()

	db, mock, _ := sqlmock.New()
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")

	repo := New(sqlxDB)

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

	someErr := errors.New("some error")

	mock.ExpectBegin()

	stmtCurrency := regexp.QuoteMeta(`
	INSERT INTO currencies (num_code, char_code, name)
	VALUES ($1, $2, $3)
	ON CONFLICT (char_code) DO UPDATE
		SET name = EXCLUDED.name
	RETURNING id`)

	_ = mock.ExpectPrepare(stmtCurrency).WillReturnError(someErr)

	mock.ExpectRollback()

	err = repo.SaveRates(context.Background(), day, rates)
	assert.ErrorIs(t, err, someErr)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestSaveRates_SomeRateStmtPrepareErr(t *testing.T) {
	t.Parallel()

	db, mock, _ := sqlmock.New()
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")

	repo := New(sqlxDB)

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

	someErr := errors.New("some error")

	mock.ExpectBegin()

	stmtCurrency := regexp.QuoteMeta(`
	INSERT INTO currencies (num_code, char_code, name)
	VALUES ($1, $2, $3)
	ON CONFLICT (char_code) DO UPDATE
		SET name = EXCLUDED.name
	RETURNING id`)

	stmtRate := regexp.QuoteMeta(`
	INSERT INTO currencies_rates(currency_id, nominal, value, vunit_rate, rate_date)
	VALUES ($1, $2, $3, $4, $5) 
	ON CONFLICT (currency_id, rate_date) DO UPDATE
		SET nominal = EXCLUDED.nominal,
			value = EXCLUDED.value,
			vunit_rate = EXCLUDED.vunit_rate`)

	mock.ExpectPrepare(stmtCurrency)
	mock.ExpectPrepare(stmtRate).WillReturnError(someErr)

	mock.ExpectRollback()

	err = repo.SaveRates(context.Background(), day, rates)
	assert.ErrorIs(t, err, someErr)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestSaveRates_SomeCurrencyErr(t *testing.T) {
	t.Parallel()

	db, mock, _ := sqlmock.New()
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")

	repo := New(sqlxDB)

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

	someErr := errors.New("some error")

	mock.ExpectBegin()

	stmtCurrency := regexp.QuoteMeta(`
	INSERT INTO currencies (num_code, char_code, name)
	VALUES ($1, $2, $3)
	ON CONFLICT (char_code) DO UPDATE
		SET name = EXCLUDED.name
	RETURNING id`)

	stmtRate := regexp.QuoteMeta(`
	INSERT INTO currencies_rates(currency_id, nominal, value, vunit_rate, rate_date)
	VALUES ($1, $2, $3, $4, $5) 
	ON CONFLICT (currency_id, rate_date) DO UPDATE
		SET nominal = EXCLUDED.nominal,
			value = EXCLUDED.value,
			vunit_rate = EXCLUDED.vunit_rate`)

	prepCurrency := mock.ExpectPrepare(stmtCurrency)
	prepRate := mock.ExpectPrepare(stmtRate)

	prepCurrency.
		ExpectQuery().
		WithArgs(123, "USD", "American Dollar").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(1)))

	prepRate.
		ExpectExec().
		WithArgs(int64(1), 1, 123.333, 123.333, day).
		WillReturnResult(sqlmock.NewResult(0, 1))

	prepCurrency.
		ExpectQuery().
		WithArgs(124, "USDT", "American Dollar T").
		WillReturnError(someErr)

	mock.ExpectRollback()

	err = repo.SaveRates(context.Background(), day, rates)
	assert.ErrorIs(t, err, someErr)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestSaveRates_SomeRateErr(t *testing.T) {
	t.Parallel()

	db, mock, _ := sqlmock.New()
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")

	repo := New(sqlxDB)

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

	someErr := errors.New("some error")

	mock.ExpectBegin()

	stmtCurrency := regexp.QuoteMeta(`
	INSERT INTO currencies (num_code, char_code, name)
	VALUES ($1, $2, $3)
	ON CONFLICT (char_code) DO UPDATE
		SET name = EXCLUDED.name
	RETURNING id`)

	stmtRate := regexp.QuoteMeta(`
	INSERT INTO currencies_rates(currency_id, nominal, value, vunit_rate, rate_date)
	VALUES ($1, $2, $3, $4, $5) 
	ON CONFLICT (currency_id, rate_date) DO UPDATE
		SET nominal = EXCLUDED.nominal,
			value = EXCLUDED.value,
			vunit_rate = EXCLUDED.vunit_rate`)

	prepCurrency := mock.ExpectPrepare(stmtCurrency)
	prepRate := mock.ExpectPrepare(stmtRate)

	prepCurrency.
		ExpectQuery().
		WithArgs(123, "USD", "American Dollar").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(1)))

	prepRate.
		ExpectExec().
		WithArgs(int64(1), 1, 123.333, 123.333, day).
		WillReturnResult(sqlmock.NewResult(0, 1))

	prepCurrency.
		ExpectQuery().
		WithArgs(124, "USDT", "American Dollar T").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(2)))

	prepRate.
		ExpectExec().
		WithArgs(int64(2), 10, 122.332, 1.22332, day).
		WillReturnError(someErr)

	mock.ExpectRollback()

	err = repo.SaveRates(context.Background(), day, rates)
	assert.ErrorIs(t, err, someErr)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestSaveRates_SomeCommitErr(t *testing.T) {
	t.Parallel()

	db, mock, _ := sqlmock.New()
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")

	repo := New(sqlxDB)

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

	mock.ExpectBegin()

	stmtCurrency := regexp.QuoteMeta(`
	INSERT INTO currencies (num_code, char_code, name)
	VALUES ($1, $2, $3)
	ON CONFLICT (char_code) DO UPDATE
		SET name = EXCLUDED.name
	RETURNING id`)

	stmtRate := regexp.QuoteMeta(`
	INSERT INTO currencies_rates(currency_id, nominal, value, vunit_rate, rate_date)
	VALUES ($1, $2, $3, $4, $5) 
	ON CONFLICT (currency_id, rate_date) DO UPDATE
		SET nominal = EXCLUDED.nominal,
			value = EXCLUDED.value,
			vunit_rate = EXCLUDED.vunit_rate`)

	prepCurrency := mock.ExpectPrepare(stmtCurrency)
	prepRate := mock.ExpectPrepare(stmtRate)

	for i, rate := range rates {
		id := int64(i + 1)

		prepCurrency.
			ExpectQuery().
			WithArgs(rate.NumCode, rate.CharCode, rate.Name).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(id))
		prepRate.
			ExpectExec().
			WithArgs(id, rate.Nominal, rate.Value, rate.VunitRate, day).
			WillReturnResult(sqlmock.NewResult(0, 1))
	}

	someErr := errors.New("some error")

	mock.ExpectCommit().WillReturnError(someErr)
	err = repo.SaveRates(context.Background(), day, rates)
	assert.ErrorIs(t, err, someErr)
	assert.NoError(t, mock.ExpectationsWereMet())
}
