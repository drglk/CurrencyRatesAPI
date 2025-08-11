//go:build e2e
// +build e2e

package e2e

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"currencyapi/internal/models"
)

func TestE2E_Get_Success(t *testing.T) {
	t.Parallel()

	req, _ := http.NewRequest(http.MethodGet, appURL+"/currency?date=30/03/2025", nil)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)

	var out struct {
		Data []models.CurrencyRate `json:"data"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&out))
	require.NotEmpty(t, out.Data)

	assert.Equal(t, "USD", out.Data[0].CharCode)
}
