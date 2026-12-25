package codexsdk

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/ronhuafeng/llm-go/codexsdk/protocolv2"
)

// Require the canonical facade signatures of the current protocol.
var (
	_ func(Accounts, context.Context, ...*protocolv2.Nullable[protocolv2.AccountVoiceSettingsReadParams]) (protocolv2.AccountVoiceSettingsReadResponse, error) = Accounts.VoiceSettingsRead
	_ func(Threads, context.Context, protocolv2.ThreadItemsListParams) (protocolv2.ThreadItemsListResponse, error)                                             = Threads.ItemsList
	_ func(Threads, context.Context, protocolv2.ThreadTurnsListParams) (protocolv2.ThreadTurnsListResponse, error)                                             = Threads.TurnsList
	_ func(Threads, context.Context, protocolv2.ThreadItemsReadParams) (protocolv2.ThreadItemsReadResponse, error)                                             = Threads.ItemsRead
)

func TestHistoryFacadeRequiresExperimentalCapabilityForDeferredImages(t *testing.T) {
	ctx := context.Background()
	threads := (&Client{ctx: ctx}).Threads()
	deferImages := true
	_, err := threads.ItemsList(ctx, protocolv2.ThreadItemsListParams{ThreadID: "t", DeferImages: &deferImages})
	if err == nil || !strings.Contains(err.Error(), "ClientCapabilities.ExperimentalAPI") {
		t.Fatalf("deferred history did not require the experimental capability: %v", err)
	}
}

func TestCurrentHistoryFacadeUsesSameRPCForInlineAndDeferred(t *testing.T) {
	for _, deferred := range []bool{false, true} {
		t.Run(map[bool]string{false: "inline", true: "deferred"}[deferred], func(t *testing.T) {
			c := newTransportHarness()
			defer c.cancel()
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			params := protocolv2.ThreadItemsListParams{ThreadID: "t"}
			result := `{"data":[{"turnId":"t","item":{"type":"agentMessage","id":"agent","text":"ok"}}]}`
			if deferred {
				c.options.Initialize.Capabilities = protocolv2.Value(protocolv2.InitializeCapabilities{ExperimentalAPI: &deferred})
				params.DeferImages = &deferred
				result = `{"data":[{"turnId":"t","item":{"type":"imageGeneration","id":"img","status":"completed","imageRef":{"turnId":"t","itemId":"img","index":0}}}]}`
			}
			done := make(chan error, 1)
			go func() {
				reply, err := c.Threads().ItemsList(ctx, params)
				if err == nil {
					if len(reply.Data) != 1 {
						t.Error("history page lost its item")
					} else if deferred {
						image, ok := reply.Data[0].Item.AsImageGeneration()
						if !ok || image.ImageRef == nil || image.Result != nil {
							t.Errorf("deferred image reference lost: %+v", image)
						}
					} else if reply.Data[0].Item.Kind() != protocolv2.ThreadListItemKindAgentMessage {
						t.Error("inline history lost its item type")
					}
				}
				done <- err
			}()
			writer := c.stdin.(*recordingWriteCloser)
			id := waitForWrittenRequest(t, writer, "thread/items/list", 1)
			var envelope map[string]json.RawMessage
			if err := json.Unmarshal(writer.Bytes(), &envelope); err != nil {
				t.Fatal(err)
			}
			want := `{"threadId":"t"}`
			if deferred {
				want = `{"deferImages":true,"threadId":"t"}`
			}
			if string(envelope["params"]) != want {
				t.Fatalf("params=%s, want %s", envelope["params"], want)
			}
			c.readLoop(strings.NewReader(`{"id":"` + id + `","result":` + result + "}\n"))
			if err := <-done; err != nil {
				t.Fatal(err)
			}
		})
	}
}
