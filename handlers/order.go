package handlers

import (
	"encoding/json"
	"net/http"
	"oolio-assignment/models"
	"oolio-assignment/repository"
	"oolio-assignment/services"

	"github.com/google/uuid"
)

type OrderHandler struct {
	repo          repository.Repo
	couponService services.CouponService
}

func NewOrderHandler(repo repository.Repo, couponService services.CouponService) *OrderHandler {
	return &OrderHandler{
		repo:          repo,
		couponService: couponService,
	}
}

func (h *OrderHandler) PlaceOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.OrderReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	if len(req.Items) == 0 {
		http.Error(w, "Order must have at least one item", http.StatusUnprocessableEntity)
		return
	}

	var products []models.Product
	for _, item := range req.Items {
		p, err := h.repo.GetProduct(item.ProductID)
		if err != nil {
			http.Error(w, "Product not found: "+item.ProductID, http.StatusUnprocessableEntity)
			return
		}
		products = append(products, p)
	}

	if req.CouponCode != "" {
		valid, err := h.couponService.ValidateCoupon(req.CouponCode)
		if err != nil {
			http.Error(w, "Error validating promo code", http.StatusInternalServerError)
			return
		}
		if !valid {
			http.Error(w, "Invalid promo code", http.StatusUnprocessableEntity)
			return
		}
	}

	order := models.Order{
		ID:         uuid.New(),
		Items:      req.Items,
		Products:   products,
		CouponCode: req.CouponCode,
	}

	if err := h.repo.CreateOrder(order); err != nil {
		http.Error(w, "Error saving order", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(order)
}
