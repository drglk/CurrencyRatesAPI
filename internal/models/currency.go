package models

import "time"

type CurrencyRate struct {
	NumCode   int       `json:"num_code"`
	CharCode  string    `json:"char_code"`
	Nominal   int       `json:"nominal"`
	Name      string    `json:"name"`
	Value     float64   `json:"value"`
	VunitRate float64   `json:"vunit_rate"`
	Date      time.Time `json:"date"`
}
