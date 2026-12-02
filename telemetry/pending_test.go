package telemetry

import (
	"encoding/json"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
)

// Handler results may not yet carry the SDK's result type.
func TestClassifyPendingResultFields(t *testing.T) {
	for name, newResult := range map[string]func() mcp.Result{
		"tool":     func() mcp.Result { return &mcp.CallToolResult{} },
		"prompt":   func() mcp.Result { return &mcp.GetPromptResult{} },
		"resource": func() mcp.Result { return &mcp.ReadResourceResult{} },
	} {
		for state, data := range map[string]string{
			"empty_input": `{"inputRequests":{}}`,
			"state_only":  `{"requestState":"continue"}`,
			"wire_type":   `{"resultType":"input_required"}`,
			"complete":    `{}`,
		} {
			t.Run(name+"/"+state, func(t *testing.T) {
				res := newResult()
				require.NoError(t, json.Unmarshal([]byte(data), res))
				got, cause := classify(res, nil)
				require.NoError(t, cause)
				want := OutcomeInputRequired
				if state == "complete" {
					want = OutcomeOK
				}
				require.Equal(t, want, got)
			})
		}
	}
}
