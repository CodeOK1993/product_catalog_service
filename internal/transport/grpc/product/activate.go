package grpcproduct

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/CodeOK1993/product_catalog_service/internal/app/product/usecases/activate_product"
	pb "github.com/CodeOK1993/product_catalog_service/proto/product/v1"
)

func (h *Handler) ActivateProduct(ctx context.Context, req *pb.ActivateProductRequest) (*pb.ActivateProductReply, error) {
	if req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	if err := h.activateProduct.Execute(ctx, activate_product.Request{
		ProductID: req.ProductId,
	}); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pb.ActivateProductReply{}, nil
}
