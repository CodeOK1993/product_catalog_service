package grpcproduct

import (
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/CodeOK1993/product_catalog_service/internal/app/product/queries/get_product"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/queries/list_products"
	pb "github.com/CodeOK1993/product_catalog_service/proto/product/v1"
)

func mapProductDetailToProto(dto *get_product.DTO) *pb.ProductDetail {
	detail := &pb.ProductDetail{
		ProductId:      dto.ProductID,
		Name:           dto.Name,
		Description:    dto.Description,
		Category:       dto.Category,
		BasePrice:      dto.BasePrice,
		EffectivePrice: dto.EffectivePrice,
		Status:         dto.Status,
	}

	if dto.Discount != nil {
		detail.Discount = &pb.DiscountInfo{
			Percent: dto.Discount.Percentage,
		}
	}

	return detail
}

func mapProductItemToProto(dto list_products.ProductItemDTO) *pb.ProductItem {
	return &pb.ProductItem{
		ProductId:      dto.ProductID,
		Name:           dto.Name,
		Category:       dto.Category,
		BasePrice:      dto.BasePrice,
		EffectivePrice: dto.EffectivePrice,
		Status:         dto.Status,
	}
}

// silence unused import warning
var _ = timestamppb.Now
