package sql

import (
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The MCP switch comes from the config file or the environment only: an option
// stored in the database does not turn the endpoint on.
func TestFillConfigFromDB_KeepsMCPOff(t *testing.T) {
	for _, tt := range []struct {
		name string
		mcp  *util.MCPConfig
	}{
		{"not in the file", nil},
		{"off in the file", &util.MCPConfig{Enabled: false}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			store := InitConfigCreateTestStore()
			require.NoError(t, store.SetOption("mcp.enabled", "true"))
			require.NoError(t, store.SetOption("max_parallel_tasks", "7"))
			util.Config.MCP = tt.mcp

			require.NoError(t, db.FillConfigFromDB(store))

			assert.Equal(t, 7, util.Config.MaxParallelTasks, "the other stored options are applied")
			assert.False(t, util.MCPEnabled())
		})
	}
}
