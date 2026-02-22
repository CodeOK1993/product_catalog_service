

package m_outbox

import (
	"cloud.google.com/go/spanner"
)

const (
	StatusPending   = "pending"
	StatusProcessed = "processed"
)

func InsertMut(values map[string]interface{}) *spanner.Mutation {
	return spanner.InsertMap(Table, values)
}