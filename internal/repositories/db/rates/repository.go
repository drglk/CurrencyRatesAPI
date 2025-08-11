package currencyratesrepo

import (
	"context"
	"currencyapi/internal/models"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
)

const pkg = "ratesRepo/"

type repository struct {
	db *sqlx.DB
}

func New(db *sqlx.DB) *repository {
	return &repository{
		db: db,
	}
}

func (r *repository) Rates(ctx context.Context, day time.Time) ([]*models.CurrencyRate, error) {
	op := pkg + "Rates"

	rawRates := make([]*CurrencyRate, 0)

	err := r.db.SelectContext(ctx, &rawRates,
		`
	SELECT
		c.num_code AS num_code,
		c.char_code AS char_code,
		c.name AS name,
		cr.nominal AS nominal,
		cr.value AS value,
		cr.vunit_rate AS vunit_rate,
		cr.rate_date AS date
	FROM currencies c
	INNER JOIN currencies_rates cr ON cr.currency_id = c.id
	WHERE cr.rate_date = ($1)
	ORDER BY c.name ASC`, day)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, models.ErrNotFound
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if len(rawRates) == 0 {
		return nil, models.ErrNotFound
	}

	return ratesFromEntities(rawRates), nil
}

func (r *repository) RateByCode(ctx context.Context, day time.Time, charCode string) (*models.CurrencyRate, error) {
	op := pkg + "RateByCode"

	var rawRate CurrencyRate

	err := r.db.GetContext(ctx, &rawRate,
		`
	SELECT
		c.num_code AS num_code,
		c.char_code AS char_code,
		c.name AS name,
		cr.nominal AS nominal,
		cr.value AS value,
		cr.vunit_rate AS vunit_rate,
		cr.rate_date AS date
	FROM currencies c
	INNER JOIN currencies_rates cr ON cr.currency_id = c.id
	WHERE cr.rate_date = ($1) AND c.char_code = ($2)`, day, charCode)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, models.ErrNotFound
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return rateFromEntity(&rawRate), nil
}

func (r *repository) SaveRates(ctx context.Context, day time.Time, rates []*models.CurrencyRate) error {
	op := pkg + "SaveRates"

	tx, err := r.db.BeginTxx(ctx, &sql.TxOptions{})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	defer tx.Rollback()

	stmtUpsertCurrency, err := tx.PrepareContext(ctx,
		`
	INSERT INTO currencies (num_code, char_code, name)
	VALUES ($1, $2, $3)
	ON CONFLICT (char_code) DO UPDATE
		SET name = EXCLUDED.name
	RETURNING id`)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer stmtUpsertCurrency.Close()

	stmtUpsertRate, err := tx.PrepareContext(ctx,
		`
	INSERT INTO currencies_rates(currency_id, nominal, value, vunit_rate, rate_date)
	VALUES ($1, $2, $3, $4, $5) 
	ON CONFLICT (currency_id, rate_date) DO UPDATE
		SET nominal = EXCLUDED.nominal,
			value = EXCLUDED.value,
			vunit_rate = EXCLUDED.vunit_rate`)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer stmtUpsertRate.Close()

	for _, rate := range rates {
		var currencyID int64

		if err := stmtUpsertCurrency.QueryRowContext(
			ctx,
			rate.NumCode, rate.CharCode, rate.Name).
			Scan(&currencyID); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}

		if _, err := stmtUpsertRate.ExecContext(
			ctx,
			currencyID, rate.Nominal, rate.Value, rate.VunitRate, day,
		); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
	}

	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
