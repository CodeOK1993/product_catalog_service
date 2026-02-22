package apply_discount

import (
	"context"
	"encoding/json"
	"math/big"
	"time"

	"github.com/google/uuid"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/contracts"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/domain"
	"github.com/CodeOK1993/product_catalog_service/internal/models/m_outbox"
	"github.com/CodeOK1993/product_catalog_service/internal/pkg/clock"
	"github.com/CodeOK1993/product_catalog_service/internal/pkg/committer"
)

type Request struct {
	ProductID         string
	DiscountPercent   float64
	DiscountStartDate time.Time
	DiscountEndDate   time.Time
}

type Interactor struct {
	repo      contracts.ProductRepository
	committer *committer.Committer
	clock     clock.Clock
}

func NewInteractor(
	repo contracts.ProductRepository,
	committer *committer.Committer,
	clock clock.Clock,
) *Interactor {
	return &Interactor{repo: repo, committer: committer, clock: clock}
}

func (it *Interactor) Execute(ctx context.Context, req Request) error {
	product, err := it.repo.GetByID(ctx, req.ProductID)
	if err != nil {
		return err
	}

	discount, err := domain.NewDiscount(
		new(big.Rat).SetFloat64(req.DiscountPercent),
		req.DiscountStartDate,
		req.DiscountEndDate,
	)
	if err != nil {
		return err
	}

	if err := product.ApplyDiscount(discount, it.clock.Now()); err != nil {
		return err
	}

	plan := committer.NewPlan()

	plan.Add(it.repo.UpdateMut(product))

	for _, event := range product.DomainEvents() {
		payload, _ := json.Marshal(map[string]interface{}{
			"product_id":       product.ID(),
			"discount_percent": req.DiscountPercent,
		})
		plan.Add(m_outbox.InsertMut(map[string]interface{}{
			m_outbox.EventID:     uuid.New().String(),
			m_outbox.EventType:   event.EventType(),
			m_outbox.AggregateID: event.AggregateID(),
			m_outbox.Payload:     string(payload),
			m_outbox.Status:      m_outbox.StatusPending,
			m_outbox.CreatedAt:   time.Now(),
		}))
	}

	return it.committer.Apply(ctx, plan)
}
