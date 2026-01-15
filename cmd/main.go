package main

import (
	"context"
	"fmt"
	"log"
	"saga/internal/api"
	"saga/internal/billing"
	"saga/internal/inventory"
	"saga/internal/loyalty"
	"saga/internal/order"

	"github.com/google/uuid"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	userID := uuid.New()

	orderService, _, _, _ := setupServices(ctx, userID, 1, 1, 98)

	createResponse, err := orderService.Create(context.Background(), api.OrderCreateRequest{
		UserID:       userID,
		ProductCount: 1,
		BonusCount:   1,
	})
	if err != nil {
		log.Fatal(err)
	}

	getResponse, err := orderService.Get(context.Background(), api.OrderGetRequest{
		OrderID: createResponse.OrderID,
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%+v\n", getResponse)
}

func createServices() (
	order.OrderService,
	inventory.InventoryService,
	loyalty.LoyaltyService,
	billing.BillingService,
) {
	inventoryRollbackQueue := make(chan api.InventoryRollbackMessage)
	loyaltyRollbackQueue := make(chan api.LoyaltyRollbackMessage)

	inventoryService := inventory.NewInventoryService(
		inventoryRollbackQueue,
	)

	loyaltyService := loyalty.NewLoyaltyService(
		loyaltyRollbackQueue,
	)

	billingService := billing.NewBillingService()

	orderService := order.NewOrderService(
		inventoryService,
		loyaltyService,
		billingService,
		inventoryRollbackQueue,
		loyaltyRollbackQueue,
	)

	return orderService, inventoryService, loyaltyService, billingService
}

func startServices(
	ctx context.Context,
	inventoryService inventory.InventoryService,
	loyaltyService loyalty.LoyaltyService,
) {
	go inventoryService.Start(ctx)
	go loyaltyService.Start(ctx)
}

func setupServices(
	ctx context.Context,
	userID uuid.UUID,
	productCount int,
	bonusCount int,
	balance int,
) (
	order.OrderService,
	inventory.InventoryService,
	loyalty.LoyaltyService,
	billing.BillingService,
) {
	orderService, inventoryService, loyaltyService, billingService := createServices()
	startServices(ctx, inventoryService, loyaltyService)

	_, err := inventoryService.AddDelta(ctx, api.InventoryAddDeltaRequest{
		Delta: productCount,
	})
	if err != nil {
		log.Fatal(err)
	}

	_, err = loyaltyService.AddDelta(ctx, api.LoyaltyAddDeltaRequest{
		UserID: userID,
		Delta:  bonusCount,
	})
	if err != nil {
		log.Fatal(err)
	}

	_, err = billingService.AddDelta(ctx, api.BillingAddDeltaRequest{
		UserID: userID,
		Delta:  balance,
	})
	if err != nil {
		log.Fatal(err)
	}

	return orderService, inventoryService, loyaltyService, billingService
}
