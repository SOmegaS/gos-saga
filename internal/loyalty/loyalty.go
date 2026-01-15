package loyalty

import (
	"context"
	"log"
	"sync/atomic"

	"github.com/google/uuid"

	"saga/internal/api"
	atomicmap "saga/pkg/atomic/map"
)

type LoyaltyService interface {
	GetBalance(ctx context.Context, request api.LoyaltyGetBalanceRequest) (api.LoyaltyGetBalanceResponse, error)
	AddDelta(ctx context.Context, request api.LoyaltyAddDeltaRequest) (api.LoyaltyAddDeltaResponse, error)
	Deduct(ctx context.Context, request api.LoyaltyDeductRequest) (api.LoyaltyDeductResponse, error)

	Start(ctx context.Context) error
}

func NewLoyaltyService(
	rollbackQueue chan api.LoyaltyRollbackMessage,
) LoyaltyService {
	return &loyaltyService{
		balance:       atomicmap.NewAtomicMap[uuid.UUID, *atomic.Int64](),
		rollbackQueue: rollbackQueue,
	}
}

var _ LoyaltyService = &loyaltyService{}

type loyaltyService struct {
	balance atomicmap.AtomicMap[uuid.UUID, *atomic.Int64]

	rollbackQueue chan api.LoyaltyRollbackMessage
}

func (l *loyaltyService) GetBalance(_ context.Context, request api.LoyaltyGetBalanceRequest) (api.LoyaltyGetBalanceResponse, error) {
	balance, ok := l.balance.Get(request.UserID)
	if !ok {
		return api.LoyaltyGetBalanceResponse{}, ErrUserNotFound
	}

	return api.LoyaltyGetBalanceResponse{Balance: int(balance.Load())}, nil
}

func (l *loyaltyService) AddDelta(_ context.Context, request api.LoyaltyAddDeltaRequest) (api.LoyaltyAddDeltaResponse, error) {
	return api.LoyaltyAddDeltaResponse{}, l.addDelta(request.UserID, request.Delta)
}

func (l *loyaltyService) Deduct(ctx context.Context, request api.LoyaltyDeductRequest) (api.LoyaltyDeductResponse, error) {
	return api.LoyaltyDeductResponse{}, l.addDelta(request.UserID, -request.BonusCount)
}

func (l *loyaltyService) Start(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()

		case message, ok := <-l.rollbackQueue:
			if !ok {
				return nil
			}

			err := l.addDelta(message.UserID, int(message.BonusCount))
			if err != nil {
				log.Println(err)
			}
		}
	}
}

func (l *loyaltyService) addDelta(userID uuid.UUID, delta int) error {
	balance, ok := l.balance.Get(userID)
	if !ok {
		balance = &atomic.Int64{}
		l.balance.Set(userID, balance)
	}

	stop := false
	for !stop {
		currentBalance := balance.Load()

		if currentBalance+int64(delta) < 0 {
			return ErrLoyaltyNotEnough
		}

		stop = balance.CompareAndSwap(currentBalance, currentBalance+int64(delta))
	}

	return nil
}
