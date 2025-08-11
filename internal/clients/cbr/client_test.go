package cbr

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew_Success(t *testing.T) {
	t.Parallel()

	httpClient := http.Client{
		Transport: nil,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Jar:     nil,
		Timeout: 10 * time.Second,
	}

	url := "https://www.cbr.ru/scripts/XML_daily.asp"

	locStr := "Europe/Moscow"

	loadedLoc, err := time.LoadLocation(locStr)

	assert.NoError(t, err)

	expClient := CBRClient{
		loc:  loadedLoc,
		url:  url,
		http: &httpClient,
		ua:   "CurrencyRatesAPI/1.0",
	}

	cbrClient, err := New(&httpClient, url, locStr)
	assert.NoError(t, err)
	assert.Equal(t, expClient, *cbrClient)
}

func TestNew_BadLocation(t *testing.T) {
	t.Parallel()

	httpClient := http.Client{
		Transport: nil,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Jar:     nil,
		Timeout: 10 * time.Second,
	}

	url := "https://www.cbr.ru/scripts/XML_daily.asp"

	locStr := "Europe/12332Moscow"

	cbrClient, err := New(&httpClient, url, locStr)
	assert.Error(t, err)
	assert.Nil(t, cbrClient)
}

func TestFetchDailyRates_OK_PlainXML(t *testing.T) {
	t.Parallel()

	const wantDate = "30/03/2025"
	const ua = "my-UA"

	xmlBody := `<?xml version="1.0" encoding="windows-1251"?>
<ValCurs Date="30.03.2025" name="Foreign Currency Market">
  <Valute>
    <NumCode>840</NumCode>
    <CharCode>USD</CharCode>
    <Nominal>1</Nominal>
    <Name>Доллар США</Name>
    <Value>90,1234</Value>
    <VunitRate>90,1234</VunitRate>
  </Valute>
</ValCurs>`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("date_req"); got != wantDate {
			t.Fatalf("date_req=%q, want %q", got, wantDate)
		}
		if r.Header.Get("Accept") == "" || !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			t.Fatalf("missing required headers")
		}
		if r.Header.Get("User-Agent") != ua {
			t.Fatalf("UA=%q, want %q", r.Header.Get("User-Agent"), ua)
		}
		w.Header().Set("Content-Type", "application/xml; charset=windows-1251")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(xmlBody))
	}))
	defer srv.Close()

	c := &CBRClient{
		url:  srv.URL,
		ua:   ua,
		http: srv.Client(),
	}

	got, err := c.FetchDailyRates(context.Background(), wantDate)
	require.NoError(t, err)

	require.Len(t, got, 1)
	assert.Equal(t, "USD", got[0].CharCode)
	assert.Equal(t, 1, got[0].Nominal)
	assert.InDelta(t, 90.1234, got[0].Value, 1e-6)
	assert.WithinDuration(t, time.Date(2025, 3, 30, 0, 0, 0, 0, time.Local), got[0].Date, 24*time.Hour)
}

func TestFetchDailyRates_OK_Gzip(t *testing.T) {
	t.Parallel()

	const wantDate = "30/03/2025"

	xmlBody := `<?xml version="1.0" encoding="windows-1251"?>
<ValCurs Date="30.03.2025" name="Foreign Currency Market">
  <Valute>
    <NumCode>978</NumCode>
    <CharCode>EUR</CharCode>
    <Nominal>1</Nominal>
    <Name>Евро</Name>
    <Value>98,00</Value>
    <VunitRate>98,00</VunitRate>
  </Valute>
</ValCurs>`

	var gz bytes.Buffer
	gzw := gzip.NewWriter(&gz)
	_, _ = gzw.Write([]byte(xmlBody))
	_ = gzw.Close()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Encoding", "gzip")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(gz.Bytes())
	}))
	defer srv.Close()

	c := &CBRClient{url: srv.URL, ua: "ua", http: srv.Client()}
	got, err := c.FetchDailyRates(context.Background(), wantDate)
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "EUR", got[0].CharCode)
}

func TestFetchDailyRates_StatusError(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusBadGateway)
	}))
	defer srv.Close()

	c := &CBRClient{url: srv.URL, ua: "ua", http: srv.Client()}
	_, err := c.FetchDailyRates(context.Background(), "30/03/2025")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cbr status 502")
	assert.Contains(t, err.Error(), "boom")
}

func TestFetchDailyRates_BadGzip(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Encoding", "gzip")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("not a gzip stream"))
	}))
	defer srv.Close()

	c := &CBRClient{url: srv.URL, ua: "ua", http: srv.Client()}
	_, err := c.FetchDailyRates(context.Background(), "30/03/2025")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cbr gzip")
}

func TestFetchDailyRates_BadXML(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("<ValCurs><broken>"))
	}))
	defer srv.Close()

	c := &CBRClient{url: srv.URL, ua: "ua", http: srv.Client()}
	_, err := c.FetchDailyRates(context.Background(), "30/03/2025")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cbr xml decode")
}

func TestFetchDailyRates_BadDateFormat(t *testing.T) {
	t.Parallel()

	c := &CBRClient{url: "http://example", ua: "ua", http: &http.Client{}}
	_, err := c.FetchDailyRates(context.Background(), "2025-03-30")
	require.Error(t, err)
}

func TestFetchDailyRates_BadURL(t *testing.T) {
	t.Parallel()

	c := &CBRClient{url: ":// bad url", ua: "ua", http: &http.Client{}}
	_, err := c.FetchDailyRates(context.Background(), "30/03/2025")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cbr url parse")
}

func TestFetchDailyRates_DoError(t *testing.T) {
	t.Parallel()

	rt := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return nil, errors.New("net down")
	})
	httpClient := &http.Client{Transport: rt}

	c := &CBRClient{url: "http://whatever", ua: "ua", http: httpClient}
	_, err := c.FetchDailyRates(context.Background(), "30/03/2025")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cbr request do")
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
