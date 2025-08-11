CREATE TABLE IF NOT EXISTS currencies_rates(
		id BIGSERIAL PRIMARY KEY,
        currency_id BIGINT NOT NULL,
        nominal INTEGER NOT NULL,
        value numeric(18,4) NOT NULL,
        vunit_rate numeric(18,4) NOT NULL,
        rate_date DATE NOT NULL,
         CONSTRAINT currencies_rates_currency_date_uniq UNIQUE (currency_id, rate_date),
        FOREIGN KEY(currency_id) REFERENCES currencies(id)
        );