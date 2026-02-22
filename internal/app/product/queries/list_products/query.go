package list_products

import (
	"context"

	"github.com/CodeOK1993/product_catalog_service/internal/app/product/contracts"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/domain/services"
	"github.com/CodeOK1993/product_catalog_service/internal/pkg/clock"
)

type Request struct {
	Category  string
	PageSize  int
	PageToken string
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
	products, err := q.repo.ListActive(ctx, req.Category, req.PageSize, req.PageToken)
	if err != nil {
		return nil, err
	}

	now := q.clock.Now()
	items := make([]ProductItemDTO, 0, len(products))

	for _, p := range products {
		ef, _ := q.calculator.EffectivePrice(p, now).Float64()
		items = append(items, ProductItemDTO{
			ProductID:      p.ID(),
			Name:           p.Name(),
			Category:       p.Category(),
			BasePrice:      p.BasePrice().Float64(),
			EffectivePrice: ef,
			Status:         string(p.Status()),
		})
	}

	nextPageToken := ""
	if len(items) > 0 && len(products) > req.PageSize {
		nextPageToken = items[len(items)-1].ProductID
	}

	return &DTO{
		Products:   items,
		TotalCount: len(items),
		PageToken:  nextPageToken,
	}, nil
}
