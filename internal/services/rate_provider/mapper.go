package rateprovider

import (
	"currencyapi/internal/models"
	"encoding/json"
	"errors"
)

func jsonToRates(s string) ([]*models.CurrencyRate, error) {
	if len(s) == 0 {
		return nil, errors.New("empty json string")
	}

	var res []*models.CurrencyRate

	err := json.Unmarshal([]byte(s), &res)
	if err != nil {
		return nil, err
	}

	return res, nil
}

func ratesToJSON(rates []*models.CurrencyRate) (string, error) {
	byteRes, err := json.Marshal(rates)
	if err != nil {
		return "", err
	}

	return string(byteRes), nil
}

func jsonToRate(s string) (*models.CurrencyRate, error) {
	if len(s) == 0 {
		return nil, errors.New("empty json string")
	}
	var res models.CurrencyRate

	err := json.Unmarshal([]byte(s), &res)
	if err != nil {
		return nil, err
	}

	return &res, nil
}

func rateToJSON(r *models.CurrencyRate) (string, error) {
	byteRes, err := json.Marshal(r)
	if err != nil {
		return "", err
	}

	return string(byteRes), nil
}
