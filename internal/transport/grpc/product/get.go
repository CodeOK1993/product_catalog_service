package grpcproduct

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/CodeOK1993/product_catalog_service/internal/app/product/queries/get_product"
	pb "github.com/CodeOK1993/product_catalog_service/proto/product/v1"
)

func (h *Handler) GetProduct(ctx context.Context, req *pb.GetProductRequest) (*pb.GetProductReply, error) {
	if req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	dto, err := h.getProduct.Execute(ctx, get_product.Request{
		ProductID: req.ProductId,
	})
	if err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pb.GetProductReply{
		Product: mapProductDetailToProto(dto),
	}, nil
}