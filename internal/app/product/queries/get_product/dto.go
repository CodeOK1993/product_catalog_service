package get_product

type DTO struct {
	ProductID      string
	Name           string
	Description    string
	Category       string
	BasePrice      float64
	EffectivePrice float64
	Discount       *DiscountDTO
	Status         string
	CreatedAt      string
	UpdatedAt      string
}

type DiscountDTO struct {
	Percentage float64
	StartDate  string
	EndDate    string
}