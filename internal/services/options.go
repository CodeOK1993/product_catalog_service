package services

import (
	"context"
	"log"

	"cloud.google.com/go/spanner"

	"github.com/CodeOK1993/product_catalog_service/internal/app/product/domain/services"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/queries/get_product"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/queries/list_products"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/repo"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/usecases/activate_product"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/usecases/apply_discount"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/usecases/create_product"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/usecases/deactivate_product"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/usecases/remove_discount"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/usecases/update_product"
	"github.com/CodeOK1993/product_catalog_service/internal/pkg/clock"
	"github.com/CodeOK1993/product_catalog_service/internal/pkg/committer"
	grpcproduct "github.com/CodeOK1993/product_catalog_service/internal/transport/grpc/product"
)

type Container struct {
	SpannerClient  *spanner.Client
	ProductHandler *grpcproduct.Handler
}

func NewContainer(ctx context.Context, projectID, instanceID, databaseID string) *Container {
	dsn := "projects/" + projectID + "/instances/" + instanceID + "/databases/" + databaseID

	client, err := spanner.NewClient(ctx, dsn)
	if err != nil {
		log.Fatalf("failed to create spanner client: %v", err)
	}

	c := clock.NewRealClock()
	cm := committer.NewCommitter(client)
	productRepo := repo.NewProductRepository(client)
	calculator := services.NewPricingCalculator()

	createProduct := create_product.NewInteractor(productRepo, cm, c)
	updateProduct := update_product.NewInteractor(productRepo, cm, c)
	activateProduct := activate_product.NewInteractor(productRepo, cm, c)
	applyDiscount := apply_discount.NewInteractor(productRepo, cm, c)
	getProduct := get_product.NewQuery(productRepo, calculator, c)
	listProducts := list_products.NewQuery(productRepo, calculator, c)
	deactivateProduct := deactivate_product.NewInteractor(productRepo, cm, c)
	removeDiscount := remove_discount.NewInteractor(productRepo, cm, c)

	handler := grpcproduct.NewHandler(
		createProduct,
		updateProduct,
		activateProduct,
		deactivateProduct,
		applyDiscount,
		removeDiscount,
		getProduct,
		listProducts,
	)

	return &Container{
		SpannerClient:  client,
		ProductHandler: handler,
	}
}
