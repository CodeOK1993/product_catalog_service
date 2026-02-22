package get_product

import (
	"context"

	"github.com/CodeOK1993/product_catalog_service/internal/app/product/contracts"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/domain/services"
	"github.com/CodeOK1993/product_catalog_service/internal/pkg/clock"
)

type Request struct {
	ProductID string
}

type Query interface {
	Execute(ctx context.Context, req Request) (*DTO, error)
}

type queryImpl struct {
	repo       contracts.ProductRepository
	calculator *services.PricingCalculator
	clock      clock.Clock
}

func NewQuery(repo contracts.ProductRepository, calculator *services.PricingCalculator, c clock.Clock) Query {
	return &queryImpl{repo: repo, calculator: calculator, clock: c}
}

func (q *queryImpl) Execute(ctx context.Context, req Request) (*DTO, error) {
	product, err := q.repo.GetByID(ctx, req.ProductID)
	if err != nil {
		return nil, err
	}

	ef, _ := q.calculator.EffectivePrice(product, q.clock.Now()).Float64()

	dto := &DTO{
		ProductID:      product.ID(),
		Name:           product.Name(),
		Description:    product.Description(),
		Category:       product.Category(),
		BasePrice:      product.BasePrice().Float64(),
		EffectivePrice: ef,
		Status:         string(product.Status()),
	}

	if d := product.Discount(); d != nil {
		dp, _ := d.Percentage().Float64()
		dto.Discount = &DiscountDTO{
			Percentage: dp,
			StartDate:  d.StartDate().String(),
			EndDate:    d.EndDate().String(),
		}
	}

	return dto, nil
}
