package cbr

import (
	"compress/gzip"
	"context"
	"currencyapi/internal/models"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/html/charset"
)

const baseURL = "https://www.cbr.ru/scripts/XML_daily.asp"

type CBRClient struct {
	loc  *time.Location
	url  string
	http *http.Client
	ua   string // user agent
}

func New(httpClient *http.Client, url string, location string) (*CBRClient, error) {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	}

	loc, err := time.LoadLocation(location)
	if err != nil {
		return nil, err
	}

	if url == "" {
		url = baseURL
	}

	return &CBRClient{
		http: httpClient,
		url:  url,
		loc:  loc,
		ua:   "CurrencyRatesAPI/1.0",
	}, nil
}

func (c *CBRClient) FetchDailyRates(ctx context.Context, date string) ([]*models.CurrencyRate, error) {
	u, err := url.Parse(c.url)
	if err != nil {
		return nil, fmt.Errorf("cbr url parse: %w", err)
	}

	timeDate, err := time.Parse("02/01/2006", date)
	if err != nil {
		return nil, err
	}

	q := u.Query()
	q.Set("date_req", date)
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("cbr request: %w", err)
	}

	req.Header.Set("Accept", "application/xml,text/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Encoding", "gzip")
	req.Header.Set("User-Agent", c.ua)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cbr request do: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("cbr status %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}

	var reader io.Reader = resp.Body

	if strings.Contains(strings.ToLower(resp.Header.Get("Content-Encoding")), "gzip") {
		gr, err := gzip.NewReader(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("cbr gzip: %w", err)
		}
		defer gr.Close()

		reader = gr
	}

	dec := xml.NewDecoder(reader)
	dec.CharsetReader = charset.NewReaderLabel

	var rawRates ValCurs
	err = dec.Decode(&rawRates)
	if err != nil {
		return nil, fmt.Errorf("cbr xml decode: %w", err)
	}

	return currencyRateByValCurs(&rawRates, timeDate)
}

func currencyRateByValCurs(valCurs *ValCurs, date time.Time) ([]*models.CurrencyRate, error) {
	out := make([]*models.CurrencyRate, 0, len(valCurs.Valutes)+1)

	for _, v := range valCurs.Valutes {

		value, err := v.ValueAsFloat()
		if err != nil {
			return nil, err
		}

		vunitRate, err := v.VunitRateAsFloat()
		if err != nil {
			return nil, err
		}

		out = append(out, &models.CurrencyRate{
			NumCode:   v.NumCode,
			CharCode:  v.CharCode,
			Nominal:   v.Nominal,
			Name:      v.Name,
			Value:     value,
			VunitRate: vunitRate,
			Date:      date,
		})
	}

	return out, nil
}
