//go:build e2e
// +build e2e

package e2e

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"currencyapi/internal/models"
)

func TestE2E_GetByVal_Success(t *testing.T) {
	t.Parallel()

	req, _ := http.NewRequest(http.MethodGet, appURL+"/currency?date=30/03/2025&val=USD", nil)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)

	var out struct {
		Data []*models.CurrencyRate `json:"data"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&out))
	require.Len(t, out.Data, 1)

	got := out.Data[0]
	assert.Equal(t, "USD", got.CharCode)
	assert.Equal(t, 1, got.Nominal)
	assert.InDelta(t, 90.12, got.Value, 1e-6)

	loc, _ := time.LoadLocation("Europe/Moscow")
	want := time.Date(2025, 3, 30, 0, 0, 0, 0, loc)

	assert.WithinDuration(t, want, got.Date.In(loc), 0)
}
