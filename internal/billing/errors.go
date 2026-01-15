package billing

import "errors"

var (
	ErrBillingNotEnough = errors.New("billing not enough")
	ErrUserNotFound     = errors.New("user not found")
)
