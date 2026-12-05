package anime

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// The upsert's SQL text must be the same on every call, else Postgres
// re-prepares it each time instead of reusing the connection's cached
// statement.
func TestWriteBulkRecordIdMapsOnConflictSet(t *testing.T) {
	for _, anchorColumnName := range []string{
		IdMapColumn.AniDB,
		IdMapColumn.AniList,
		IdMapColumn.AniSearch,
		IdMapColumn.AnimePlanet,
		IdMapColumn.Kitsu,
		IdMapColumn.LiveChart,
		IdMapColumn.MAL,
		IdMapColumn.NotifyMoe,
	} {
		t.Run(anchorColumnName, func(t *testing.T) {
			build := func() string {
				var query strings.Builder
				writeBulkRecordIdMapsOnConflictSet(&query, anchorColumnName)
				return query.String()
			}

			set := build()
			for range 20 {
				assert.Equal(t, set, build())
			}

			// Every id column except the anchor is assigned exactly once.
			assignments := strings.Split(strings.TrimPrefix(set, ", "), ", ")
			assert.Len(t, assignments, len(query_bulk_record_id_maps_on_conflict_set_by_column)-1)
			for columnName, setColumnValue := range query_bulk_record_id_maps_on_conflict_set_by_column {
				if columnName == anchorColumnName {
					assert.NotContains(t, assignments, setColumnValue)
				} else {
					assert.Contains(t, assignments, setColumnValue)
				}
			}
		})
	}
}
