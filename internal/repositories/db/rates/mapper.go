package currencyratesrepo

import "currencyapi/internal/models"

func ratesFromEntities(e []*CurrencyRate) []*models.CurrencyRate {
	res := make([]*models.CurrencyRate, 0, len(e))

	for _, rawRate := range e {
		res = append(res, rateFromEntity(rawRate))
	}

	return res
}

func rateFromEntity(e *CurrencyRate) *models.CurrencyRate {
	return &models.CurrencyRate{
		NumCode:   e.NumCode,
		CharCode:  e.CharCode,
		Nominal:   e.Nominal,
		Name:      e.Name,
		Value:     e.Value,
		VunitRate: e.VunitRate,
		Date:      e.Date,
	}
}
