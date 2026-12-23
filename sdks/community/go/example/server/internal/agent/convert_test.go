package agent

import (
	"testing"

	aguitypes "github.com/ag-ui-protocol/ag-ui/sdks/community/go/pkg/core/types"
)

func TestToEinoMessages_ToolContent(t *testing.T) {
	for name, tc := range map[string]struct {
		content any
		want    string
	}{
		"string": {content: "plain result", want: "plain result"},
		"parts": {
			content: []any{
				map[string]any{"type": "text", "text": "shot"},
				map[string]any{"type": "image", "source": map[string]any{
					"type": "data", "value": "AAAA", "mimeType": "image/png",
				}},
			},
			want: "shot",
		},
	} {
		t.Run(name, func(t *testing.T) {
			got := toEinoMessages([]aguitypes.Message{
				{ID: "1", Role: aguitypes.RoleTool, ToolCallID: "c", Content: tc.content},
			}, "openai")
			if len(got) != 1 {
				t.Fatalf("got %d messages, want 1", len(got))
			}
			if got[0].Content != tc.want || got[0].ToolCallID != "c" {
				t.Errorf("got content %q for call %q, want %q for call %q", got[0].Content, got[0].ToolCallID, tc.want, "c")
			}
		})
	}
}
