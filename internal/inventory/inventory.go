package inventory

import (
	"context"
	"sync/atomic"

	"saga/internal/api"
)

type InventoryService interface {
	GetInventory(ctx context.Context, request api.InventoryGetInventoryRequest) (api.InventoryGetInventoryResponse, error)
	AddDelta(ctx context.Context, request api.InventoryAddDeltaRequest) (api.InventoryAddDeltaResponse, error)
	Reserve(ctx context.Context, request api.InventoryReserveRequest) (api.InventoryReserveResponse, error)

	Start(ctx context.Context) error
}

func NewInventoryService(
	rollbackQueue chan api.InventoryRollbackMessage,
) InventoryService {
	return &inventoryService{
		inventory:     atomic.Int64{},
		rollbackQueue: rollbackQueue,
	}
}

var _ InventoryService = &inventoryService{}

type inventoryService struct {
	inventory atomic.Int64

	rollbackQueue chan api.InventoryRollbackMessage
}

func (i *inventoryService) GetInventory(
	_ context.Context,
	request api.InventoryGetInventoryRequest,
) (api.InventoryGetInventoryResponse, error) {
	return api.InventoryGetInventoryResponse{Inventory: int(i.inventory.Load())}, nil
}

func (i *inventoryService) AddDelta(_ context.Context, request api.InventoryAddDeltaRequest) (api.InventoryAddDeltaResponse, error) {
	stop := false
	for !stop {
		inventory := i.inventory.Load()

		if inventory+int64(request.Delta) < 0 {
			return api.InventoryAddDeltaResponse{}, ErrInventoryNotEnough
		}

		stop = i.inventory.CompareAndSwap(inventory, inventory+int64(request.Delta))
	}

	return api.InventoryAddDeltaResponse{}, nil
}

func (i *inventoryService) Reserve(_ context.Context, request api.InventoryReserveRequest) (api.InventoryReserveResponse, error) {
	stop := false
	for !stop {
		inventory := i.inventory.Load()

		if inventory < int64(request.ProductCount) {
			return api.InventoryReserveResponse{}, ErrInventoryNotEnough
		}

		stop = i.inventory.CompareAndSwap(inventory, inventory-int64(request.ProductCount))
	}

	return api.InventoryReserveResponse{}, nil
}

func (i *inventoryService) Start(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()

		case message, ok := <-i.rollbackQueue:
			if !ok {
				return nil
			}

			i.inventory.Add(int64(message.ProductCount))
		}
	}
}
