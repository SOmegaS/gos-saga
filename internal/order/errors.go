package order

import "errors"

var (
	ErrOrderNotFound       = errors.New("order not found")
	ErrUnknownOrderStatus  = errors.New("unknown order status")
	ErrInvalidProductCount = errors.New("invalid product count")
	ErrInvalidBonusCount   = errors.New("invalid bonus count")
)
