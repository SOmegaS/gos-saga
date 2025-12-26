package order

import (
	"fmt"

	"github.com/google/uuid"

	atomicmap "saga/pkg/atomic/map"
)

type orderStore struct {
	atomicmap.AtomicMap[uuid.UUID, Order]
}

func NewOrderStore() orderStore {
	return orderStore{
		AtomicMap: atomicmap.NewAtomicMap[uuid.UUID, Order](),
	}
}

func (o *orderStore) Save(order Order) {
	o.AtomicMap.Set(order.ID, order)
}

func (o *orderStore) Get(id uuid.UUID) (Order, error) {
	order, ok := o.AtomicMap.Get(id)
	if !ok {
		return Order{}, fmt.Errorf("%w: %s", ErrOrderNotFound, id)
	}

	return order, nil
}
