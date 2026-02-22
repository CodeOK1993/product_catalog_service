package grpcproduct

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/CodeOK1993/product_catalog_service/internal/app/product/usecases/create_product"
	pb "github.com/CodeOK1993/product_catalog_service/proto/product/v1"
)

func (h *Handler) CreateProduct(ctx context.Context, req *pb.CreateProductRequest) (*pb.CreateProductReply, error) {
	if req.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}
	if req.Category == "" {
		return nil, status.Error(codes.InvalidArgument, "category is required")
	}
	if req.BasePrice <= 0 {
		return nil, status.Error(codes.InvalidArgument, "base price must be greater than 0")
	}

	productID, err := h.createProduct.Execute(ctx, create_product.Request{
		Name:        req.Name,
		Description: req.Description,
		Category:    req.Category,
		BasePrice:   req.BasePrice,
	})
	if err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pb.CreateProductReply{ProductId: productID}, nil
}
