package loyalty

import "errors"

var (
	ErrUserNotFound     = errors.New("user not found")
	ErrLoyaltyNotEnough = errors.New("loyalty not enough")
)
