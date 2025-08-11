package currencyratesrepo

import "time"

type CurrencyRate struct {
	NumCode   int       `db:"num_code"`
	CharCode  string    `db:"char_code"`
	Nominal   int       `db:"nominal"`
	Name      string    `db:"name"`
	Value     float64   `db:"value"`
	VunitRate float64   `db:"vunit_rate"`
	Date      time.Time `db:"date"`
}
