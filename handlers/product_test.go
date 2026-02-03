package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"oolio-assignment/mocks"
	"oolio-assignment/models"
	"oolio-assignment/repository"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestListProducts(t *testing.T) {
	tests := []struct {
		name           string
		repo           repository.Repo
		expectedStatus int
		expectedCount  int
	}{
		{
			name: "Successful list",
			repo: &mocks.RepoMock{
				ListProductsFunc: func() ([]models.Product, error) {
					return []models.Product{
						{ID: uuid.New(), Name: "P1", Price: 10.0, Category: "C1"},
						{ID: uuid.New(), Name: "P2", Price: 20.0, Category: "C2"},
					}, nil
				},
			},
			expectedStatus: http.StatusOK,
			expectedCount:  2,
		},
		{
			name: "Error listing products",
			repo: &mocks.RepoMock{
				ListProductsFunc: func() ([]models.Product, error) {
					return nil, sql.ErrConnDone
				},
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewProductHandler(tt.repo)

			req, _ := http.NewRequest(http.MethodGet, "/product", nil)

			w := httptest.NewRecorder()
			mux := http.NewServeMux()
			mux.HandleFunc("/product", handler.ListProducts)
			mux.ServeHTTP(w, req)

			actual := w.Result()

			assert.Equal(t, tt.expectedStatus, actual.StatusCode)
			if tt.expectedStatus == http.StatusOK {
				var products []models.Product
				err := json.NewDecoder(actual.Body).Decode(&products)
				assert.NoError(t, err, "Error decoding response body")
				assert.Equal(t, tt.expectedCount, len(products))
			}
		})
	}
}

func TestGetProduct(t *testing.T) {
	productID := uuid.New()
	validProductID := productID.String()

	tests := []struct {
		name           string
		productID      string
		repo           repository.Repo
		expectedStatus int
	}{
		{
			name:      "Successful get",
			productID: validProductID,
			repo: &mocks.RepoMock{
				GetProductFunc: func(id string) (models.Product, error) {
					return models.Product{ID: productID, Name: "Test Product"}, nil
				},
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:      "Product not found",
			productID: "non-existent",
			repo: &mocks.RepoMock{
				GetProductFunc: func(id string) (models.Product, error) {
					return models.Product{}, sql.ErrNoRows
				},
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name:      "Repository error",
			productID: validProductID,
			repo: &mocks.RepoMock{
				GetProductFunc: func(id string) (models.Product, error) {
					return models.Product{}, sql.ErrConnDone
				},
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewProductHandler(tt.repo)

			req, _ := http.NewRequest(http.MethodGet, "/product/"+tt.productID, nil)
			w := httptest.NewRecorder()
			mux := http.NewServeMux()
			mux.HandleFunc("/product/{id}", handler.GetProduct)
			mux.ServeHTTP(w, req)

			actual := w.Result()

			assert.Equal(t, tt.expectedStatus, actual.StatusCode)
		})
	}
}
