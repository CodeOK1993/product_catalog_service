package committer


import (
    "context"
    "cloud.google.com/go/spanner"
)

// Plan holds a list of mutations to apply atomically
type Plan struct {
    mutations []*spanner.Mutation
}

func NewPlan() *Plan {
    return &Plan{mutations: make([]*spanner.Mutation, 0)}
}

func (p *Plan) Add(mut *spanner.Mutation) {
    if mut == nil {
        return
    }
    p.mutations = append(p.mutations, mut)
}

func (p *Plan) IsEmpty() bool {
    return len(p.mutations) == 0
}

// Committer applies the plan to Spanner
type Committer struct {
    client *spanner.Client
}

func NewCommitter(client *spanner.Client) *Committer {
    return &Committer{client: client}
}

func (c *Committer) Apply(ctx context.Context, plan *Plan) error {
    if plan.IsEmpty() {
        return nil
    }
    _, err := c.client.Apply(ctx, plan.mutations)
    return err
}