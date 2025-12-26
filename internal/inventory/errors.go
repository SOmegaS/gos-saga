package inventory

import "errors"

var (
	ErrOrderNotFound      = errors.New("order not found")
	ErrInventoryNotEnough = errors.New("inventory not enough")
)
