package handlers

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"oolio-assignment/mocks"
	"oolio-assignment/models"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestPlaceOrder(t *testing.T) {
	productID := uuid.New()
	validProductID := productID.String()

	tests := []struct {
		name           string
		method         string
		reqBody        interface{}
		mockGetProduct func(id string) (models.Product, error)
		mockValidate   func(code string) (bool, error)
		mockCreate     func(order models.Order) error
		expectedStatus int
	}{
		{
			name:   "Successful order",
			method: http.MethodPost,
			reqBody: models.OrderReq{
				Items: []models.OrderItem{{ProductID: validProductID, Quantity: 1}},
			},
			mockGetProduct: func(id string) (models.Product, error) {
				return models.Product{ID: productID, Name: "Test Product"}, nil
			},
			mockCreate: func(order models.Order) error {
				return nil
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:   "Successful order with valid coupon",
			method: http.MethodPost,
			reqBody: models.OrderReq{
				Items:      []models.OrderItem{{ProductID: validProductID, Quantity: 1}},
				CouponCode: "VALIDCODE",
			},
			mockGetProduct: func(id string) (models.Product, error) {
				return models.Product{ID: productID, Name: "Test Product"}, nil
			},
			mockValidate: func(code string) (bool, error) {
				return true, nil
			},
			mockCreate: func(order models.Order) error {
				return nil
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Method not allowed",
			method:         http.MethodGet,
			expectedStatus: http.StatusMethodNotAllowed,
		},
		{
			name:           "Empty items",
			method:         http.MethodPost,
			reqBody:        models.OrderReq{Items: []models.OrderItem{}},
			expectedStatus: http.StatusUnprocessableEntity,
		},
		{
			name:   "Product not found",
			method: http.MethodPost,
			reqBody: models.OrderReq{
				Items: []models.OrderItem{{ProductID: "invalid", Quantity: 1}},
			},
			mockGetProduct: func(id string) (models.Product, error) {
				return models.Product{}, sql.ErrNoRows
			},
			expectedStatus: http.StatusUnprocessableEntity,
		},
		{
			name:   "Invalid coupon",
			method: http.MethodPost,
			reqBody: models.OrderReq{
				Items:      []models.OrderItem{{ProductID: validProductID, Quantity: 1}},
				CouponCode: "INVALID",
			},
			mockGetProduct: func(id string) (models.Product, error) {
				return models.Product{ID: productID}, nil
			},
			mockValidate: func(code string) (bool, error) {
				return false, nil
			},
			expectedStatus: http.StatusUnprocessableEntity,
		},
		{
			name:   "Repository error on create",
			method: http.MethodPost,
			reqBody: models.OrderReq{
				Items: []models.OrderItem{{ProductID: validProductID, Quantity: 1}},
			},
			mockGetProduct: func(id string) (models.Product, error) {
				return models.Product{ID: productID}, nil
			},
			mockCreate: func(order models.Order) error {
				return sql.ErrConnDone
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mocks.RepoMock{
				GetProductFunc:  tt.mockGetProduct,
				CreateOrderFunc: tt.mockCreate,
			}
			couponSvc := &mocks.CouponServiceMock{
				ValidateCouponFunc: tt.mockValidate,
			}
			handler := NewOrderHandler(repo, couponSvc)

			var body []byte
			if tt.reqBody != nil {
				body, _ = json.Marshal(tt.reqBody)
			}
			req, _ := http.NewRequest(tt.method, "/order", bytes.NewBuffer(body))
			w := httptest.NewRecorder()
			mux := http.NewServeMux()
			mux.HandleFunc("/order", handler.PlaceOrder)
			mux.ServeHTTP(w, req)

			actual := w.Result()

			assert.Equal(t, tt.expectedStatus, actual.StatusCode)
		})
	}
}
