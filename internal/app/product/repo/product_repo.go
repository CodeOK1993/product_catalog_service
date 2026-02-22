package repo

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"cloud.google.com/go/spanner"
	"google.golang.org/api/iterator"

	"github.com/CodeOK1993/product_catalog_service/internal/app/product/contracts"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/domain"
	m "github.com/CodeOK1993/product_catalog_service/internal/models/m_product"
)

type productRepo struct {
	client *spanner.Client
}

func NewProductRepository(client *spanner.Client) contracts.ProductRepository {
	return &productRepo{client: client}
}

func (r *productRepo) InsertMut(p *domain.Product) *spanner.Mutation {
	values := map[string]interface{}{
		m.ProductID:      p.ID(),
		m.Name:           p.Name(),
		m.Description:    p.Description(),
		m.Category:       p.Category(),
		m.BasePriceNum:   p.BasePrice().Numerator(),
		m.BasePriceDenom: p.BasePrice().Denominator(),
		m.Status:         string(p.Status()),
		m.CreatedAt:      p.CreatedAt(),
		m.UpdatedAt:      p.UpdatedAt(),
	}
	return m.InsertMut(values)
}

func (r *productRepo) UpdateMut(p *domain.Product) *spanner.Mutation {
	updates := map[string]interface{}{}

	if p.Changes().Dirty(domain.FieldName) {
		updates[m.Name] = p.Name()
	}
	if p.Changes().Dirty(domain.FieldDescription) {
		updates[m.Description] = p.Description()
	}
	if p.Changes().Dirty(domain.FieldCategory) {
		updates[m.Category] = p.Category()
	}
	if p.Changes().Dirty(domain.FieldStatus) {
		updates[m.Status] = string(p.Status())
		if p.ArchivedAt() != nil {
			updates[m.ArchivedAt] = p.ArchivedAt()
		}
	}
	if p.Changes().Dirty(domain.FieldDiscount) {
		if d := p.Discount(); d != nil {
			updates[m.DiscountPercent] = d.Percentage()
			updates[m.DiscountStartDate] = d.StartDate()
			updates[m.DiscountEndDate] = d.EndDate()
		} else {
			updates[m.DiscountPercent] = nil
			updates[m.DiscountStartDate] = nil
			updates[m.DiscountEndDate] = nil
		}
	}

	if len(updates) == 0 {
		return nil
	}

	updates[m.UpdatedAt] = time.Now()
	return m.UpdateMut(p.ID(), updates)
}

func (r *productRepo) GetByID(ctx context.Context, id string) (*domain.Product, error) {
	stmt := spanner.Statement{
		SQL: `SELECT product_id, name, description, category,
			base_price_numerator, base_price_denominator,
			discount_percent, discount_start_date, discount_end_date,
			status, created_at, updated_at, archived_at
			FROM products WHERE product_id = @id`,
		Params: map[string]interface{}{"id": id},
	}

	iter := r.client.Single().Query(ctx, stmt)
	defer iter.Stop()

	row, err := iter.Next()
	if err == iterator.Done {
		return nil, domain.ErrProductNotFound
	}
	if err != nil {
		return nil, err
	}

	return scanProduct(row)
}

func (r *productRepo) ListActive(ctx context.Context, category string, pageSize int, pageToken string) ([]*domain.Product, error) {
	if pageSize <= 0 {
		pageSize = 20
	}

	sql := `SELECT product_id, name, description, category,
		base_price_numerator, base_price_denominator,
		discount_percent, discount_start_date, discount_end_date,
		status, created_at, updated_at, archived_at
		FROM products WHERE status != 'archived'`

	params := map[string]interface{}{}

	if category != "" {
		sql += ` AND category = @category`
		params["category"] = category
	}
	if pageToken != "" {
		sql += ` AND product_id > @pageToken`
		params["pageToken"] = pageToken
	}

	sql += ` ORDER BY product_id LIMIT @limit`
	params["limit"] = pageSize + 1

	iter := r.client.Single().Query(ctx, spanner.Statement{SQL: sql, Params: params})
	defer iter.Stop()

	var products []*domain.Product
	for {
		row, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}
		p, err := scanProduct(row)
		if err != nil {
			return nil, err
		}
		products = append(products, p)
	}

	return products, nil
}

// shared scan helper — no duplication
func scanProduct(row *spanner.Row) (*domain.Product, error) {
	var (
		productID, name, description, category, status string
		basePriceNum, basePriceDenom                   int64
		discountPercent                                spanner.NullNumeric
		discountStartDate, discountEndDate             spanner.NullTime
		createdAt, updatedAt                           time.Time
		archivedAt                                     spanner.NullTime
	)

	if err := row.Columns(
		&productID, &name, &description, &category,
		&basePriceNum, &basePriceDenom,
		&discountPercent, &discountStartDate, &discountEndDate,
		&status, &createdAt, &updatedAt, &archivedAt,
	); err != nil {
		return nil, err
	}

	basePrice := domain.NewMoney(basePriceNum, basePriceDenom)

	var discount *domain.Discount
	if discountPercent.Valid && discountStartDate.Valid && discountEndDate.Valid {
		rat, ok := new(big.Rat).SetString(discountPercent.Numeric.String())
		if !ok {
			return nil, fmt.Errorf("invalid numeric conversion")
		}
		discount, _ = domain.NewDiscount(rat, discountStartDate.Time, discountEndDate.Time)
	}

	var archivedAtPtr *time.Time
	if archivedAt.Valid {
		archivedAtPtr = &archivedAt.Time
	}

	return domain.Reconstitute(
		productID, name, description, category,
		basePrice, discount,
		domain.ProductStatus(status),
		createdAt, updatedAt, archivedAtPtr,
	), nil
}
