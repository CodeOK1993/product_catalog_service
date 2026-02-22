package create_product

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/contracts"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/domain"
	"github.com/CodeOK1993/product_catalog_service/internal/models/m_outbox"
	"github.com/CodeOK1993/product_catalog_service/internal/pkg/clock"
	"github.com/CodeOK1993/product_catalog_service/internal/pkg/committer"
)

type Request struct {
	Name        string
	Description string
	Category    string
	BasePrice   float64
}

type Interactor struct {
	repo      contracts.ProductRepository
	committer *committer.Committer
	clock     clock.Clock
}

func NewInteractor(repo contracts.ProductRepository, committer *committer.Committer, clock clock.Clock) *Interactor {
	return &Interactor{repo: repo, committer: committer, clock: clock}
}

func (it *Interactor) Execute(ctx context.Context, req Request) (string, error) {
	basePrice := domain.NewMoneyFromFloat(req.BasePrice)
	product := domain.NewProduct(req.Name, req.Description, req.Category, basePrice, it.clock.Now())

	plan := committer.NewPlan()

	plan.Add(it.repo.InsertMut(product))

	for _, event := range product.DomainEvents() {
		payload, _ := json.Marshal(map[string]interface{}{
			"product_id": product.ID(),
			"name":       product.Name(),
			"category":   product.Category(),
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

	if err := it.committer.Apply(ctx, plan); err != nil {
		return "", err
	}

	return product.ID(), nil
}
