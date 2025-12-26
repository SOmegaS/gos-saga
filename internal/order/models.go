package order

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"saga/internal/api"
)

type OrderStatus string

const (
	OrderStatusCreated        OrderStatus = "created"
	OrderStatusReserved       OrderStatus = "reserved"
	OrderStatusLoyaltyApplied OrderStatus = "loyalty_applied"
	OrderStatusPaid           OrderStatus = "paid"
	OrderStatusCancelled      OrderStatus = "cancelled"
)

func FromAPIStatus(status api.OrderStatus) (OrderStatus, error) {
	switch status {
	case api.OrderStatusCreated:
		return OrderStatusCreated, nil
	case api.OrderStatusReserved:
		return OrderStatusReserved, nil
	case api.OrderStatusLoyaltyApplied:
		return OrderStatusLoyaltyApplied, nil
	case api.OrderStatusPaid:
		return OrderStatusPaid, nil
	case api.OrderStatusCancelled:
		return OrderStatusCancelled, nil
	default:
		return "", fmt.Errorf("%w: %s", ErrUnknownOrderStatus, status)
	}
}

func ToAPIStatus(status OrderStatus) (api.OrderStatus, error) {
	switch status {
	case OrderStatusCreated:
		return api.OrderStatusCreated, nil
	case OrderStatusReserved:
		return api.OrderStatusReserved, nil
	case OrderStatusLoyaltyApplied:
		return api.OrderStatusLoyaltyApplied, nil
	case OrderStatusPaid:
		return api.OrderStatusPaid, nil
	case OrderStatusCancelled:
		return api.OrderStatusCancelled, nil
	default:
		return "", fmt.Errorf("%w: %s", ErrUnknownOrderStatus, status)
	}
}

type Order struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	CreatedAt time.Time
	Status    OrderStatus

	ProductCount int
	BonusCount   int
	Cost         int
}

func NewOrder(
	userID uuid.UUID,
	productCount int,
	bonusCount int,
) (Order, error) {
	if productCount < 0 {
		return Order{}, ErrInvalidProductCount
	}

	if bonusCount < 0 {
		return Order{}, ErrInvalidBonusCount
	}

	if bonusCount > productCount*Cost {
		bonusCount = productCount * Cost
	}

	return Order{
		ID:           uuid.New(),
		UserID:       userID,
		CreatedAt:    time.Now(),
		Status:       OrderStatusCreated,
		ProductCount: productCount,
		BonusCount:   bonusCount,
		Cost:         productCount * Cost,
	}, nil
}
