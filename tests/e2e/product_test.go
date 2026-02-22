package e2e

import (
	"context"
	"math/big"
	"os"
	"testing"
	"time"

	"cloud.google.com/go/spanner"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/domain"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/repo"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/usecases/activate_product"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/usecases/apply_discount"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/usecases/create_product"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/usecases/deactivate_product"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/usecases/remove_discount"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/usecases/update_product"
	"github.com/CodeOK1993/product_catalog_service/internal/pkg/clock"
	"github.com/CodeOK1993/product_catalog_service/internal/pkg/committer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupClient(t *testing.T) *spanner.Client {
	t.Helper()
	os.Setenv("SPANNER_EMULATOR_HOST", "localhost:9010")

	ctx := context.Background()
	client, err := spanner.NewClient(ctx,
		"projects/product-catalog/instances/product-catalog-instance/databases/product-catalog-db",
	)
	require.NoError(t, err)
	return client
}

func TestProductCreationFlow(t *testing.T) {
	client := setupClient(t)
	defer client.Close()

	ctx := context.Background()
	c := clock.NewRealClock()
	cm := committer.NewCommitter(client)
	productRepo := repo.NewProductRepository(client)
	createUsecase := create_product.NewInteractor(productRepo, cm, c)

	productID, err := createUsecase.Execute(ctx, create_product.Request{
		Name:        "Test Product",
		Description: "A test product",
		Category:    "electronics",
		BasePrice:   99.99,
	})

	require.NoError(t, err)
	assert.NotEmpty(t, productID)

	// Verify product exists
	product, err := productRepo.GetByID(ctx, productID)
	require.NoError(t, err)
	assert.Equal(t, "Test Product", product.Name())
	assert.Equal(t, domain.ProductStatusDraft, product.Status())
}

func TestDiscountApplicationFlow(t *testing.T) {
	client := setupClient(t)
	defer client.Close()

	ctx := context.Background()
	c := clock.NewRealClock()
	cm := committer.NewCommitter(client)
	productRepo := repo.NewProductRepository(client)

	// Create product
	createUsecase := create_product.NewInteractor(productRepo, cm, c)
	productID, err := createUsecase.Execute(ctx, create_product.Request{
		Name:      "Discount Product",
		Category:  "electronics",
		BasePrice: 100.00,
	})
	require.NoError(t, err)

	// Activate product
	activateUsecase := activate_product.NewInteractor(productRepo, cm, c)
	err = activateUsecase.Execute(ctx, activate_product.Request{ProductID: productID})
	require.NoError(t, err)

	// Apply discount
	applyUsecase := apply_discount.NewInteractor(productRepo, cm, c)
	err = applyUsecase.Execute(ctx, apply_discount.Request{
		ProductID:         productID,
		DiscountPercent:   20.0,
		DiscountStartDate: time.Now().Add(-time.Hour),
		DiscountEndDate:   time.Now().Add(24 * time.Hour),
	})
	require.NoError(t, err)

	// Verify discount applied
	product, err := productRepo.GetByID(ctx, productID)
	require.NoError(t, err)
	assert.NotNil(t, product.Discount())
	assert.Equal(t, big.NewRat(20, 1), product.Discount().Percentage())
}

func TestBusinessRuleValidation(t *testing.T) {
	client := setupClient(t)
	defer client.Close()

	ctx := context.Background()
	c := clock.NewRealClock()
	cm := committer.NewCommitter(client)
	productRepo := repo.NewProductRepository(client)

	// Create product (draft state)
	createUsecase := create_product.NewInteractor(productRepo, cm, c)
	productID, err := createUsecase.Execute(ctx, create_product.Request{
		Name:      "Inactive Product",
		Category:  "electronics",
		BasePrice: 50.00,
	})
	require.NoError(t, err)

	// Try applying discount to draft product — should fail
	applyUsecase := apply_discount.NewInteractor(productRepo, cm, c)
	err = applyUsecase.Execute(ctx, apply_discount.Request{
		ProductID:         productID,
		DiscountPercent:   10.0,
		DiscountStartDate: time.Now().Add(-time.Hour),
		DiscountEndDate:   time.Now().Add(24 * time.Hour),
	})

	assert.ErrorIs(t, err, domain.ErrProductNotActive)
}

func TestProductUpdateFlow(t *testing.T) {
	client := setupClient(t)
	defer client.Close()

	ctx := context.Background()
	c := clock.NewRealClock()
	cm := committer.NewCommitter(client)
	productRepo := repo.NewProductRepository(client)

	createUsecase := create_product.NewInteractor(productRepo, cm, c)
	productID, err := createUsecase.Execute(ctx, create_product.Request{
		Name:      "Old Name",
		Category:  "electronics",
		BasePrice: 50.00,
	})
	require.NoError(t, err)

	updateUsecase := update_product.NewInteractor(productRepo, cm, c)
	err = updateUsecase.Execute(ctx, update_product.Request{
		ProductID:   productID,
		Name:        "New Name",
		Description: "Updated desc",
		Category:    "gadgets",
	})
	require.NoError(t, err)

	product, err := productRepo.GetByID(ctx, productID)
	require.NoError(t, err)
	assert.Equal(t, "New Name", product.Name())
	assert.Equal(t, "gadgets", product.Category())
}

func TestProductDeactivationFlow(t *testing.T) {
	client := setupClient(t)
	defer client.Close()

	ctx := context.Background()
	c := clock.NewRealClock()
	cm := committer.NewCommitter(client)
	productRepo := repo.NewProductRepository(client)

	createUsecase := create_product.NewInteractor(productRepo, cm, c)
	productID, err := createUsecase.Execute(ctx, create_product.Request{
		Name:      "Deactivate Me",
		Category:  "electronics",
		BasePrice: 50.00,
	})
	require.NoError(t, err)

	activateUsecase := activate_product.NewInteractor(productRepo, cm, c)
	err = activateUsecase.Execute(ctx, activate_product.Request{ProductID: productID})
	require.NoError(t, err)

	deactivateUsecase := deactivate_product.NewInteractor(productRepo, cm, c)
	err = deactivateUsecase.Execute(ctx, deactivate_product.Request{ProductID: productID})
	require.NoError(t, err)

	product, err := productRepo.GetByID(ctx, productID)
	require.NoError(t, err)
	assert.Equal(t, domain.ProductStatusInactive, product.Status())
}

func TestRemoveDiscountFlow(t *testing.T) {
	client := setupClient(t)
	defer client.Close()

	ctx := context.Background()
	c := clock.NewRealClock()
	cm := committer.NewCommitter(client)
	productRepo := repo.NewProductRepository(client)

	// Create + activate
	createUsecase := create_product.NewInteractor(productRepo, cm, c)
	productID, err := createUsecase.Execute(ctx, create_product.Request{
		Name:      "Remove Discount Product",
		Category:  "electronics",
		BasePrice: 100.00,
	})
	require.NoError(t, err)

	activateUsecase := activate_product.NewInteractor(productRepo, cm, c)
	err = activateUsecase.Execute(ctx, activate_product.Request{ProductID: productID})
	require.NoError(t, err)

	// Apply discount
	applyUsecase := apply_discount.NewInteractor(productRepo, cm, c)
	err = applyUsecase.Execute(ctx, apply_discount.Request{
		ProductID:         productID,
		DiscountPercent:   10.0,
		DiscountStartDate: time.Now().Add(-time.Hour),
		DiscountEndDate:   time.Now().Add(24 * time.Hour),
	})
	require.NoError(t, err)

	// Remove discount
	removeUsecase := remove_discount.NewInteractor(productRepo, cm, c)
	err = removeUsecase.Execute(ctx, remove_discount.Request{ProductID: productID})
	require.NoError(t, err)

	product, err := productRepo.GetByID(ctx, productID)
	require.NoError(t, err)
	assert.Nil(t, product.Discount())
}

func TestOutboxEventCreation(t *testing.T) {
	client := setupClient(t)
	defer client.Close()

	ctx := context.Background()
	c := clock.NewRealClock()
	cm := committer.NewCommitter(client)
	productRepo := repo.NewProductRepository(client)

	createUsecase := create_product.NewInteractor(productRepo, cm, c)
	productID, err := createUsecase.Execute(ctx, create_product.Request{
		Name:      "Outbox Test Product",
		Category:  "electronics",
		BasePrice: 99.99,
	})
	require.NoError(t, err)

	// Verify outbox event was created
	stmt := spanner.Statement{
		SQL:    `SELECT event_type, aggregate_id, status FROM outbox_events WHERE aggregate_id = @id`,
		Params: map[string]interface{}{"id": productID},
	}
	iter := client.Single().Query(ctx, stmt)
	defer iter.Stop()

	row, err := iter.Next()
	require.NoError(t, err)

	var eventType, aggregateID, status string
	err = row.Columns(&eventType, &aggregateID, &status)
	require.NoError(t, err)

	assert.Equal(t, "product.created", eventType)
	assert.Equal(t, productID, aggregateID)
	assert.Equal(t, "pending", status)
}
