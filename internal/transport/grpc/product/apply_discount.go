package grpcproduct

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/CodeOK1993/product_catalog_service/internal/app/product/usecases/apply_discount"
	pb "github.com/CodeOK1993/product_catalog_service/proto/product/v1"
)

func (h *Handler) ApplyDiscount(ctx context.Context, req *pb.ApplyDiscountRequest) (*pb.ApplyDiscountReply, error) {
	if req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}
	if req.DiscountPercent <= 0 {
		return nil, status.Error(codes.InvalidArgument, "discount_percent must be greater than 0")
	}
	if req.StartDate == nil || req.EndDate == nil {
		return nil, status.Error(codes.InvalidArgument, "start_date and end_date are required")
	}

	if err := h.applyDiscount.Execute(ctx, apply_discount.Request{
		ProductID:         req.ProductId,
		DiscountPercent:   req.DiscountPercent,
		DiscountStartDate: req.StartDate.AsTime(),
		DiscountEndDate:   req.EndDate.AsTime(),
	}); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &pb.ApplyDiscountReply{}, nil
}
