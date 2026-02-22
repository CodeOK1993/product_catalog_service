package domain

import (
	"math/big"
	"time"
)

type Discount struct {
	percentage *big.Rat
	startDate  time.Time
	endDate    time.Time
}

func NewDiscount(percentage *big.Rat, startDate, endDate time.Time) (*Discount, error) {
	if percentage.Cmp(big.NewRat(0, 1)) <= 0 || percentage.Cmp(big.NewRat(100, 1)) > 0 {
		return nil, ErrInvalidDiscountPercentage
	}
	if !endDate.After(startDate) {
		return nil, ErrInvalidDiscountPeriod
	}
	return &Discount{
		percentage: percentage,
		startDate:  startDate,
		endDate:    endDate,
	}, nil
}

func (d *Discount) Percentage() *big.Rat {
	return d.percentage
}
func (d *Discount) StartDate() time.Time {
	return d.startDate
}
func (d *Discount) EndDate() time.Time {
	return d.endDate
}

func (d *Discount) IsValidAt(t time.Time) bool {
	return !t.Before(d.startDate) && t.Before(d.endDate)
}
