package contracts

import (
	"context"

	"cloud.google.com/go/spanner"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/domain"
)

type ProductRepository interface {
	InsertMut(p *domain.Product) *spanner.Mutation
	UpdateMut(p *domain.Product) *spanner.Mutation
	GetByID(ctx context.Context, id string) (*domain.Product, error)
	ListActive(ctx context.Context, category string, pageSize int, pageToken string) ([]*domain.Product, error)
}
