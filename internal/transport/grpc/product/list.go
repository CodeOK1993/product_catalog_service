package grpcproduct

import (
	"context"

	"github.com/CodeOK1993/product_catalog_service/internal/app/product/queries/list_products"
	pb "github.com/CodeOK1993/product_catalog_service/proto/product/v1"
)

func (h *Handler) ListProducts(ctx context.Context, req *pb.ListProductsRequest) (*pb.ListProductsReply, error) {
	dto, err := h.listProducts.Execute(ctx, list_products.Request{
		Category:  req.Category,
		PageSize:  int(req.PageSize),
		PageToken: req.PageToken,
	})
	if err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	items := make([]*pb.ProductItem, 0, len(dto.Products))
	for _, p := range dto.Products {
		items = append(items, mapProductItemToProto(p))
	}

	return &pb.ListProductsReply{
		Products:      items,
		TotalCount:    int32(dto.TotalCount),
		NextPageToken: dto.PageToken,
	}, nil
}
