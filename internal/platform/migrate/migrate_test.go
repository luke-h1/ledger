package migrate

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"
)

func TestLoadSortsAndDetectsNoTransaction(t *testing.T) {
	got, err := Load(fstest.MapFS{
		"002_b.up.sql":   {Data: []byte("-- migrate:no-transaction\nCREATE INDEX CONCURRENTLY x ON t (a);")},
		"001_a.up.sql":   {Data: []byte("CREATE TABLE t (a int);")},
		"001_a.down.sql": {Data: []byte("DROP TABLE t;")},
	})
	require.NoError(t, err)
	require.Len(t, got, 2)
	require.Equal(t, "001_a", got[0].Version)
	require.False(t, got[0].NoTransaction)
	require.Equal(t, "002_b", got[1].Version)
	require.True(t, got[1].NoTransaction)
}

func TestStatementsSplitsAndDropsComments(t *testing.T) {
	sql := "-- migrate:no-transaction\nCREATE INDEX CONCURRENTLY a ON t (x);\n\n-- note\nCREATE INDEX CONCURRENTLY b\n  ON t (y);\n"
	require.Equal(t, []string{"CREATE INDEX CONCURRENTLY a ON t (x)", "CREATE INDEX CONCURRENTLY b\n  ON t (y)"}, statements(sql))
}
