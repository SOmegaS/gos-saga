package billing

import (
	"context"
	"sync/atomic"

	"github.com/google/uuid"

	"saga/internal/api"
	atomicmap "saga/pkg/atomic/map"
)

type BillingService interface {
	GetBalance(ctx context.Context, request api.BillingGetBalanceRequest) (api.BillingGetBalanceResponse, error)
	AddDelta(ctx context.Context, request api.BillingAddDeltaRequest) (api.BillingAddDeltaResponse, error)
	Pay(ctx context.Context, request api.BillingPayRequest) (api.BillingPayResponse, error)
}

func NewBillingService() BillingService {
	return &billingService{
		balance: atomicmap.NewAtomicMap[uuid.UUID, *atomic.Int64](),
	}
}

var _ BillingService = &billingService{}

type billingService struct {
	balance atomicmap.AtomicMap[uuid.UUID, *atomic.Int64] // userID -> balance
}

func (b *billingService) GetBalance(
	_ context.Context,
	request api.BillingGetBalanceRequest,
) (api.BillingGetBalanceResponse, error) {
	balance, ok := b.balance.Get(request.UserID)
	if !ok {
		return api.BillingGetBalanceResponse{}, ErrUserNotFound
	}

	return api.BillingGetBalanceResponse{Balance: int(balance.Load())}, nil
}

func (b *billingService) AddDelta(_ context.Context, request api.BillingAddDeltaRequest) (api.BillingAddDeltaResponse, error) {
	return api.BillingAddDeltaResponse{}, b.addDelta(request.UserID, request.Delta)
}

func (b *billingService) Pay(ctx context.Context, request api.BillingPayRequest) (api.BillingPayResponse, error) {
	return api.BillingPayResponse{}, b.addDelta(request.UserID, -request.Count)
}

func (b *billingService) addDelta(userID uuid.UUID, delta int) error {
	balance, ok := b.balance.Get(userID)
	if !ok {
		balance = &atomic.Int64{}
		b.balance.Set(userID, balance)
	}

	stop := false
	for !stop {
		currentBalance := balance.Load()

		if currentBalance+int64(delta) < 0 {
			return ErrBillingNotEnough
		}

		stop = balance.CompareAndSwap(currentBalance, currentBalance+int64(delta))
	}

	return nil
}
