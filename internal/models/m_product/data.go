package m_product

import (
	"time"

	"cloud.google.com/go/spanner"
)

type ProductRow struct {
	ProductID         string
	Name              string
	Description       string
	Category          string
	BasePriceNum      int64
	BasePriceDenom    int64
	DiscountPercent   *float64
	DiscountStartDate *time.Time
	DiscountEndDate   *time.Time
	Status            string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	ArchivedAt        *time.Time
}

func InsertMut(values map[string]interface{}) *spanner.Mutation {
	return spanner.InsertMap(Table, values)
}

func UpdateMut(productID string, values map[string]interface{}) *spanner.Mutation {
	values[ProductID] = productID
	return spanner.UpdateMap(Table, values)
}
