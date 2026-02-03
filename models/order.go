package models

import "github.com/google/uuid"

type OrderReq struct {
	CouponCode string      `json:"couponCode,omitempty"`
	Items      []OrderItem `json:"items"`
}

type OrderItem struct {
	ProductID string `json:"productId"`
	Quantity  int    `json:"quantity"`
}

type Order struct {
	ID         uuid.UUID   `json:"id"`
	Items      []OrderItem `json:"items"`
	Products   []Product   `json:"products"`
	CouponCode string      `json:"couponCode,omitempty"`
}
