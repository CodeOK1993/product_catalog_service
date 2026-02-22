package grpcproduct

import (
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/queries/get_product"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/queries/list_products"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/usecases/activate_product"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/usecases/apply_discount"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/usecases/create_product"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/usecases/deactivate_product"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/usecases/remove_discount"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/usecases/update_product"
	pb "github.com/CodeOK1993/product_catalog_service/proto/product/v1"
)

type Handler struct {
	pb.UnimplementedProductServiceServer

	createProduct     *create_product.Interactor
	updateProduct     *update_product.Interactor
	activateProduct   *activate_product.Interactor
	deactivateProduct *deactivate_product.Interactor
	applyDiscount     *apply_discount.Interactor
	removeDiscount    *remove_discount.Interactor

	getProduct   get_product.Query
	listProducts list_products.Query
}

func NewHandler(
	createProduct *create_product.Interactor,
	updateProduct *update_product.Interactor,
	activateProduct *activate_product.Interactor,
	deactivateProduct *deactivate_product.Interactor,
	applyDiscount *apply_discount.Interactor,
	removeDiscount *remove_discount.Interactor,
	getProduct get_product.Query,
	listProducts list_products.Query,
) *Handler {
	return &Handler{
		createProduct:     createProduct,
		updateProduct:     updateProduct,
		activateProduct:   activateProduct,
		deactivateProduct: deactivateProduct,
		applyDiscount:     applyDiscount,
		removeDiscount:    removeDiscount,
		getProduct:        getProduct,
		listProducts:      listProducts,
	}
}
