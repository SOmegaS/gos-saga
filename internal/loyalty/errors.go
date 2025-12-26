package loyalty

import "errors"

var (
	ErrUserNotFound     = errors.New("user not found")
	ErrOrderNotFound    = errors.New("order not found")
	ErrLoyaltyNotEnough = errors.New("loyalty not enough")
	ErrInternal         = errors.New("internal error")
)
