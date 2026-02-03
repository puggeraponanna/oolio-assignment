package blackbox

import (
	"encoding/json"
	"net/http"
	"oolio-assignment/models"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBlackboxProducts(t *testing.T) {
	resp, err := http.Get(baseURL + "/product")
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var products []models.Product
	err = json.NewDecoder(resp.Body).Decode(&products)
	assert.NoError(t, err)
	assert.NotEmpty(t, products)

	if len(products) > 0 {
		p := products[0]
		assert.NotEmpty(t, p.ID)
		assert.NotEmpty(t, p.Name)
		assert.Greater(t, p.Price, 0.0)
		assert.NotEmpty(t, p.Category)
	}
}
