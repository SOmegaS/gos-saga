package main

import (
	"context"
	"log"
	"saga/internal/api"
	"saga/internal/billing"
	"saga/internal/inventory"
	"saga/internal/loyalty"
	"saga/internal/order"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestCorrectOrder(t *testing.T) {
	// Setup
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	userID := uuid.New()

	orderService, inventoryService, loyaltyService, billingService := setupServices(
		ctx,
		userID,
		1,  // product count
		10, // bonus count
		91, // balance
	)

	createResponse, err := orderService.Create(context.Background(), api.OrderCreateRequest{
		UserID:       userID,
		ProductCount: 1,
		BonusCount:   10,
	})
	if err != nil {
		log.Fatal(err)
	}

	// Wait
	time.Sleep(1 * time.Second)

	// Check
	order, err := orderService.Get(context.Background(), api.OrderGetRequest{
		OrderID: createResponse.OrderID,
	})
	if err != nil {
		log.Fatal(err)
	}

	require.Equal(t, userID, order.UserID)
	require.Equal(t, api.OrderStatusPaid, order.Status)
	require.Equal(t, 1, order.ProductCount)
	require.Equal(t, 10, order.BonusCount)

	inventory, err := inventoryService.GetInventory(context.Background(), api.InventoryGetInventoryRequest{})
	if err != nil {
		log.Fatal(err)
	}

	require.Equal(t, 0, inventory.Inventory)

	loyalty, err := loyaltyService.GetBalance(context.Background(), api.LoyaltyGetBalanceRequest{
		UserID: userID,
	})
	if err != nil {
		log.Fatal(err)
	}

	require.Equal(t, 0, loyalty.Balance)

	billing, err := billingService.GetBalance(context.Background(), api.BillingGetBalanceRequest{
		UserID: userID,
	})
	if err != nil {
		log.Fatal(err)
	}

	require.Equal(t, 1, billing.Balance)
}

func TestIncorrectOrder(t *testing.T) {
	// Setup
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	userID := uuid.New()

	orderService, inventoryService, loyaltyService, billingService := setupServices(
		ctx,
		userID,
		1,  // product count
		10, // bonus count
		90, // balance
	)

	_, err := orderService.Create(context.Background(), api.OrderCreateRequest{
		UserID:       userID,
		ProductCount: -1,
		BonusCount:   10,
	})
	require.ErrorIs(t, err, order.ErrInvalidProductCount)

	// Wait
	time.Sleep(1 * time.Second)

	// Check
	inventory, err := inventoryService.GetInventory(context.Background(), api.InventoryGetInventoryRequest{})
	if err != nil {
		log.Fatal(err)
	}

	require.Equal(t, 1, inventory.Inventory)

	loyalty, err := loyaltyService.GetBalance(context.Background(), api.LoyaltyGetBalanceRequest{
		UserID: userID,
	})
	if err != nil {
		log.Fatal(err)
	}

	require.Equal(t, 10, loyalty.Balance)

	billing, err := billingService.GetBalance(context.Background(), api.BillingGetBalanceRequest{
		UserID: userID,
	})
	if err != nil {
		log.Fatal(err)
	}

	require.Equal(t, 90, billing.Balance)
}

func TestInventoryNotEnough(t *testing.T) {
	// Setup
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	userID := uuid.New()

	orderService, inventoryService, loyaltyService, billingService := setupServices(
		ctx,
		userID,
		1,  // product count
		10, // bonus count
		90, // balance
	)

	_, err := orderService.Create(context.Background(), api.OrderCreateRequest{
		UserID:       userID,
		ProductCount: 2,
		BonusCount:   10,
	})
	require.ErrorIs(t, err, inventory.ErrInventoryNotEnough)

	// Wait
	time.Sleep(1 * time.Second)

	// Check
	inventory, err := inventoryService.GetInventory(context.Background(), api.InventoryGetInventoryRequest{})
	if err != nil {
		log.Fatal(err)
	}

	require.Equal(t, 1, inventory.Inventory)

	loyalty, err := loyaltyService.GetBalance(context.Background(), api.LoyaltyGetBalanceRequest{
		UserID: userID,
	})
	if err != nil {
		log.Fatal(err)
	}

	require.Equal(t, 10, loyalty.Balance)

	billing, err := billingService.GetBalance(context.Background(), api.BillingGetBalanceRequest{
		UserID: userID,
	})
	if err != nil {
		log.Fatal(err)
	}

	require.Equal(t, 90, billing.Balance)
}

func TestLoyaltyNotEnough(t *testing.T) {
	// Setup
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	userID := uuid.New()

	orderService, inventoryService, loyaltyService, billingService := setupServices(
		ctx,
		userID,
		1,  // product count
		10, // bonus count
		90, // balance
	)

	_, err := orderService.Create(context.Background(), api.OrderCreateRequest{
		UserID:       userID,
		ProductCount: 1,
		BonusCount:   11,
	})
	require.ErrorIs(t, err, loyalty.ErrLoyaltyNotEnough)

	// Wait
	time.Sleep(1 * time.Second)

	// Check
	inventory, err := inventoryService.GetInventory(context.Background(), api.InventoryGetInventoryRequest{})
	if err != nil {
		log.Fatal(err)
	}

	require.Equal(t, 1, inventory.Inventory)

	loyalty, err := loyaltyService.GetBalance(context.Background(), api.LoyaltyGetBalanceRequest{
		UserID: userID,
	})
	if err != nil {
		log.Fatal(err)
	}

	require.Equal(t, 10, loyalty.Balance)

	billing, err := billingService.GetBalance(context.Background(), api.BillingGetBalanceRequest{
		UserID: userID,
	})
	if err != nil {
		log.Fatal(err)
	}

	require.Equal(t, 90, billing.Balance)
}

func TestBillingNotEnough(t *testing.T) {
	// Setup
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	userID := uuid.New()

	orderService, inventoryService, loyaltyService, billingService := setupServices(
		ctx,
		userID,
		1,  // product count
		10, // bonus count
		90, // balance
	)

	_, err := orderService.Create(context.Background(), api.OrderCreateRequest{
		UserID:       userID,
		ProductCount: 1,
		BonusCount:   9,
	})
	require.ErrorIs(t, err, billing.ErrBillingNotEnough)

	// Wait
	time.Sleep(1 * time.Second)

	// Check
	inventory, err := inventoryService.GetInventory(context.Background(), api.InventoryGetInventoryRequest{})
	if err != nil {
		log.Fatal(err)
	}

	require.Equal(t, 1, inventory.Inventory)

	loyalty, err := loyaltyService.GetBalance(context.Background(), api.LoyaltyGetBalanceRequest{
		UserID: userID,
	})
	if err != nil {
		log.Fatal(err)
	}

	require.Equal(t, 10, loyalty.Balance)

	billing, err := billingService.GetBalance(context.Background(), api.BillingGetBalanceRequest{
		UserID: userID,
	})
	if err != nil {
		log.Fatal(err)
	}

	require.Equal(t, 90, billing.Balance)
}
