package api

import (
	"github.com/google/uuid"
)

type OrderStatus string

const (
	OrderStatusCreated        OrderStatus = "created"
	OrderStatusReserved       OrderStatus = "reserved"
	OrderStatusLoyaltyApplied OrderStatus = "loyalty_applied"
	OrderStatusPaid           OrderStatus = "paid"
	OrderStatusCancelled      OrderStatus = "cancelled"
)

// Order service

type OrderCreateRequest struct {
	UserID       uuid.UUID
	ProductCount int
	BonusCount   int
}

type OrderCreateResponse struct {
	OrderID uuid.UUID
}

type OrderGetRequest struct {
	OrderID uuid.UUID
}

type OrderGetResponse struct {
	UserID       uuid.UUID
	Status       OrderStatus
	ProductCount int
	BonusCount   int
}

// Inventory service

type InventoryAddDeltaRequest struct {
	Delta int
}

type InventoryAddDeltaResponse struct{}

type InventoryReserveRequest struct {
	ProductCount int
}

type InventoryReserveResponse struct{}

type InventoryRollbackMessage struct {
	ProductCount int
}

// Loyalty service

type LoyaltyAddDeltaRequest struct {
	UserID uuid.UUID
	Delta  int
}

type LoyaltyAddDeltaResponse struct{}

type LoyaltyDeductRequest struct {
	UserID     uuid.UUID
	BonusCount int
}

type LoyaltyDeductResponse struct{}

type LoyaltyRollbackMessage struct {
	UserID     uuid.UUID
	BonusCount int
}

// Billing service

type BillingAddDeltaRequest struct {
	UserID uuid.UUID
	Delta  int
}

type BillingAddDeltaResponse struct{}

type BillingPayRequest struct {
	UserID uuid.UUID
	Count  int
}

type BillingPayResponse struct{}
