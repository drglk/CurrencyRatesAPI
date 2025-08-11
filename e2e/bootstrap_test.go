//go:build e2e
// +build e2e

package e2e

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"testing"
	"time"

	"currencyapi/internal/clients/cbr"
	"currencyapi/internal/clock"
	"currencyapi/internal/http/server"
	currencyratesrepo "currencyapi/internal/repositories/db/rates"
	rateprovider "currencyapi/internal/services/rate_provider"

	"github.com/jmoiron/sqlx"
)

var (
	appURL  string
	dbx     *sqlx.DB
	stopAll func()
)

type noopCache struct{}

func (noopCache) Get(_ context.Context, _ string) (string, error)                       { return "", os.ErrNotExist }
func (noopCache) Set(_ context.Context, _ string, _ interface{}, _ time.Duration) error { return nil }

func TestMain(m *testing.M) {
	dsn, stopPG := startPostgres(nilSafeT{})
	waitDBReady(nilSafeT{}, dsn, 45*time.Second)
	applyMigrations(nilSafeT{}, dsn)
	applyMigrations(nilSafeT{}, dsn)
	dbx = openDB(nilSafeT{}, dsn)

	xml := []byte(`<?xml version="1.0" encoding="windows-1251"?>
<ValCurs Date="30.03.2025" name="Foreign Currency Market">
  <Valute><NumCode>840</NumCode><CharCode>USD</CharCode><Nominal>1</Nominal>
    <Name>Доллар США</Name><Value>90,12</Value><VunitRate>90,12</VunitRate>
  </Valute>
</ValCurs>`)
	cbrURL, stopCBR := startCBRMock(nilSafeT{}, xml, false, http.StatusOK)

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo := currencyratesrepo.New(dbx)

	clk, _ := clock.New("Europe/Moscow")

	ext, err := cbr.New(
		&http.Client{Timeout: 5 * time.Second}, cbrURL, "Europe/Moscow")
	if err != nil {
		panic(err)
	}
	cache := noopCache{}

	rp := rateprovider.New(log, repo, repo, cache, clk, ext, 24*time.Hour)

	h := server.NewHandler(log, rp)
	url, stopHTTP := startHTTP(nilSafeT{}, h)
	appURL = url

	stopAll = func() { stopHTTP(); stopCBR(); _ = dbx.Close(); stopPG() }

	code := m.Run()
	stopAll()
	os.Exit(code)
}

type nilSafeT struct{}

func (nilSafeT) Helper()                           {}
func (nilSafeT) Fatalf(format string, args ...any) { panic(fmt.Sprintf(format, args...)) }
