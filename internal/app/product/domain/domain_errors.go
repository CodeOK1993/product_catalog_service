package domain

import "errors"

var (
	ErrProductNotActive          = errors.New("product is not active")
	ErrProductAlreadyActive      = errors.New("product is already active")
	ErrProductArchived           = errors.New("product is archived")
	ErrInvalidDiscountPercentage = errors.New("discount percentage must be between 0 and 100")
	ErrInvalidDiscountPeriod     = errors.New("discount end date must be after start date")
	ErrNoActiveDiscount          = errors.New("product has no active discount")
	ErrProductNotFound           = errors.New("product not found")
)
