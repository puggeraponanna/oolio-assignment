package blackbox

import (
	"bytes"
	"encoding/json"
	"net/http"
	"oolio-assignment/models"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const baseURL = "http://localhost:8080"

func TestBlackboxOrders(t *testing.T) {

	resp, err := http.Get(baseURL + "/product")
	require.NoError(t, err)
	defer resp.Body.Close()

	var products []models.Product
	err = json.NewDecoder(resp.Body).Decode(&products)
	require.NoError(t, err)
	require.NotEmpty(t, products, "No products found")

	validProductID := products[0].ID.String()
	invalidProductID := "00000000-0000-0000-0000-000000000000"

	tests := []struct {
		name           string
		req            models.OrderReq
		expectedStatus int
	}{
		{
			name: "Successful order without coupon",
			req: models.OrderReq{
				Items: []models.OrderItem{{ProductID: validProductID, Quantity: 1}},
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "Invalid coupon code",
			req: models.OrderReq{
				Items:      []models.OrderItem{{ProductID: validProductID, Quantity: 1}},
				CouponCode: "INVALID_PROMO",
			},
			expectedStatus: http.StatusUnprocessableEntity,
		},
		{
			name: "Empty items list",
			req: models.OrderReq{
				Items: []models.OrderItem{},
			},
			expectedStatus: http.StatusUnprocessableEntity,
		},
		{
			name: "Non-existent product ID",
			req: models.OrderReq{
				Items: []models.OrderItem{{ProductID: invalidProductID, Quantity: 1}},
			},
			expectedStatus: http.StatusUnprocessableEntity,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.req)
			resp, err := http.Post(baseURL+"/order", "application/json", bytes.NewBuffer(body))
			require.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			if resp.StatusCode == http.StatusOK {
				var order models.Order
				err = json.NewDecoder(resp.Body).Decode(&order)
				assert.NoError(t, err)
				assert.Equal(t, tt.req.CouponCode, order.CouponCode)
				assert.Equal(t, len(tt.req.Items), len(order.Items))
			}
		})
	}
}
