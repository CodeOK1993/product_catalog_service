package activate_product

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/CodeOK1993/product_catalog_service/internal/app/product/contracts"
	"github.com/CodeOK1993/product_catalog_service/internal/models/m_outbox"
	"github.com/CodeOK1993/product_catalog_service/internal/pkg/clock"
	"github.com/CodeOK1993/product_catalog_service/internal/pkg/committer"
)

type Request struct {
	ProductID string
}

type Interactor struct {
	repo      contracts.ProductRepository
	committer *committer.Committer
	clock     clock.Clock
}

func NewInteractor(repo contracts.ProductRepository,  committer *committer.Committer, clock clock.Clock) *Interactor {
	return &Interactor{repo: repo, committer: committer, clock: clock}
}

func (it *Interactor) Execute(ctx context.Context, req Request) error {
	// 1. Load aggregate
	product, err := it.repo.GetByID(ctx, req.ProductID)
	if err != nil {
		return err
	}

	// 2. Call domain method
	if err := product.Activate(it.clock.Now()); err != nil {
		return err
	}

	// 3. Build commit plan
	plan := committer.NewPlan()

	// 4. Add product mutation
	plan.Add(it.repo.UpdateMut(product))

	// 5. Add outbox events
	for _, event := range product.DomainEvents() {
		payload, _ := json.Marshal(map[string]interface{}{
			"product_id": product.ID(),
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

	// 6. Apply plan
	return it.committer.Apply(ctx, plan)
}
