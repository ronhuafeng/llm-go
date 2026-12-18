package codexsdk

import (
	"context"
	"strings"
	"testing"

	"github.com/ronhuafeng/llm-go/codexsdk/protocolv2"
)

// Preserve the function types, not just ordinary Go call syntax.
var (
	_ func(Accounts, context.Context) (protocolv2.AccountVoiceSettingsReadResponse, error)                         = Accounts.VoiceSettingsRead
	_ func(Threads, context.Context, protocolv2.ThreadItemsListParams) (protocolv2.ThreadItemsListResponse, error) = Threads.ItemsList
	_ func(Threads, context.Context, protocolv2.ThreadTurnsListParams) (protocolv2.ThreadTurnsListResponse, error) = Threads.TurnsList
	_ func(Threads, context.Context, protocolv2.ThreadItemsReadParams) (protocolv2.ThreadItemsReadResponse, error) = Threads.ItemsRead
)

func TestHistory0179FacadeRequiresExplicitView(t *testing.T) {
	ctx := context.Background()
	threads := (&Client{ctx: ctx}).Threads()
	deferImages := true
	_, err := threads.ItemsList(ctx, protocolv2.ThreadItemsListParams{ThreadID: "t", DeferImages: &deferImages})
	if err == nil || !strings.Contains(err.Error(), "ItemsListExtended") {
		t.Fatalf("inline history did not reject the deferred view: %v", err)
	}
	_, err = threads.ItemsListExtended(ctx, protocolv2.ThreadItemsListParams{ThreadID: "t", DeferImages: &deferImages})
	if err == nil || !strings.Contains(err.Error(), "ClientCapabilities.ExperimentalAPI") {
		t.Fatalf("extended history did not require the experimental capability: %v", err)
	}
}
