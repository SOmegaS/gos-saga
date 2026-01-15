package order

import (
	"context"

	"saga/internal/api"
	"saga/internal/billing"
	"saga/internal/inventory"
	"saga/internal/loyalty"
)

const Cost = 100

type OrderService interface {
	Create(ctx context.Context, request api.OrderCreateRequest) (api.OrderCreateResponse, error)
	Get(ctx context.Context, request api.OrderGetRequest) (api.OrderGetResponse, error)
}

func NewOrderService(
	inventoryService inventory.InventoryService,
	loyaltyService loyalty.LoyaltyService,
	billingService billing.BillingService,
	inventoryRollbackQueue chan api.InventoryRollbackMessage,
	loyaltyRollbackQueue chan api.LoyaltyRollbackMessage,
) OrderService {
	return &orderService{
		orders:                 NewOrderStore(),
		inventoryService:       inventoryService,
		loyaltyService:         loyaltyService,
		billingService:         billingService,
		inventoryRollbackQueue: inventoryRollbackQueue,
		loyaltyRollbackQueue:   loyaltyRollbackQueue,
	}
}

var _ OrderService = &orderService{}

type orderService struct {
	orders orderStore

	inventoryService inventory.InventoryService
	loyaltyService   loyalty.LoyaltyService
	billingService   billing.BillingService

	inventoryRollbackQueue chan api.InventoryRollbackMessage
	loyaltyRollbackQueue   chan api.LoyaltyRollbackMessage
}

func (o *orderService) Create(ctx context.Context, request api.OrderCreateRequest) (api.OrderCreateResponse, error) {
	order, err := NewOrder(
		request.UserID,
		request.ProductCount,
		request.BonusCount,
	)
	if err != nil {
		return api.OrderCreateResponse{}, err
	}

	o.orders.Save(order)

	_, err = o.inventoryService.Reserve(ctx, api.InventoryReserveRequest{
		ProductCount: order.ProductCount,
	})
	if err != nil {
		order.Status = OrderStatusCancelled
		o.orders.Save(order)

		return api.OrderCreateResponse{}, err
	}

	order.Status = OrderStatusReserved
	o.orders.Save(order)

	_, err = o.loyaltyService.Deduct(ctx, api.LoyaltyDeductRequest{
		UserID:     order.UserID,
		BonusCount: order.BonusCount,
	})
	if err != nil {
		order.Status = OrderStatusCancelled
		o.orders.Save(order)

		o.inventoryRollbackQueue <- api.InventoryRollbackMessage{
			ProductCount: order.ProductCount,
		}

		return api.OrderCreateResponse{}, err
	}

	order.Status = OrderStatusLoyaltyApplied
	o.orders.Save(order)

	_, err = o.billingService.Pay(ctx, api.BillingPayRequest{
		UserID: order.UserID,
		Count:  order.Cost - order.BonusCount,
	})
	if err != nil {
		order.Status = OrderStatusCancelled
		o.orders.Save(order)

		o.inventoryRollbackQueue <- api.InventoryRollbackMessage{
			ProductCount: order.ProductCount,
		}
		o.loyaltyRollbackQueue <- api.LoyaltyRollbackMessage{
			UserID:     order.UserID,
			BonusCount: order.BonusCount,
		}

		return api.OrderCreateResponse{}, err
	}

	order.Status = OrderStatusPaid
	o.orders.Save(order)

	return api.OrderCreateResponse{
		OrderID: order.ID,
	}, nil
}

func (o *orderService) Get(_ context.Context, request api.OrderGetRequest) (api.OrderGetResponse, error) {
	order, err := o.orders.Get(request.OrderID)
	if err != nil {
		return api.OrderGetResponse{}, err
	}

	status, err := ToAPIStatus(order.Status)
	if err != nil {
		return api.OrderGetResponse{}, err
	}

	return api.OrderGetResponse{
		UserID:       order.UserID,
		ProductCount: order.ProductCount,
		BonusCount:   order.BonusCount,
		Status:       status,
	}, nil
}
