package services

import (
	"math/big"
	"time"

	"github.com/CodeOK1993/product_catalog_service/internal/app/product/domain"
)

type PricingCalculator struct{}

func NewPricingCalculator() *PricingCalculator {
	return &PricingCalculator{}
}

// EffectivePrice returns the final price after discount (if any active discount)
func (pc *PricingCalculator) EffectivePrice(product *domain.Product, now time.Time) *big.Rat {
	base := product.BasePrice().Rat()

	discount := product.Discount()
	if discount == nil {
		return base
	}

	if !discount.IsValidAt(now) {
		return base
	}

	// discount amount = base * (percentage / 100)
	discountAmount := new(big.Rat).Mul(base, new(big.Rat).Quo(
		discount.Percentage(),
		big.NewRat(100, 1),
	))

	// effective price = base - discount amount
	return new(big.Rat).Sub(base, discountAmount)
}
