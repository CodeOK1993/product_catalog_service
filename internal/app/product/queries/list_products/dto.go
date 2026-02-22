package list_products

type DTO struct {
	Products   []ProductItemDTO
	TotalCount int
	PageToken  string
}

type ProductItemDTO struct {
	ProductID      string
	Name           string
	Category       string
	BasePrice      float64
	EffectivePrice float64
	Status         string
}