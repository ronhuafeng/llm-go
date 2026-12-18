package codexsdk

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/ronhuafeng/llm-go/codexsdk/protocolv2"
)

func TestDeferredItems0179WireContract(t *testing.T) {
	for _, malformed := range []bool{false, true} {
		t.Run(map[bool]string{false: "deferred image observation", true: "invalid known image reference"}[malformed], func(t *testing.T) {
			c := newTransportHarness()
			defer c.cancel()
			enabled := true
			c.options.Initialize.Capabilities = protocolv2.Value(protocolv2.InitializeCapabilities{ExperimentalAPI: &enabled})
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			done := make(chan error, 1)
			go func() {
				response, err := c.Threads().ItemsList(ctx, protocolv2.ThreadItemsListParams{ThreadID: "t", TurnID: protocolv2.Value("u"), DeferImages: &enabled})
				if err == nil {
					if len(response.Data) != 1 || response.Data[0].Item.Kind() != protocolv2.ThreadListItemKindImageGeneration {
						t.Error("deferred item lost")
					}
					wire, marshalErr := json.Marshal(response)
					if marshalErr != nil || !strings.Contains(string(wire), `"imageRef"`) {
						t.Errorf("image ref lost: %s %v", wire, marshalErr)
					}
				}
				done <- err
			}()
			writer := c.stdin.(*recordingWriteCloser)
			id := waitForWrittenRequest(t, writer, "thread/items/list", 1)
			var envelope struct {
				Params json.RawMessage `json:"params"`
			}
			if err := json.Unmarshal(writer.Bytes(), &envelope); err != nil {
				t.Fatal(err)
			}
			if string(envelope.Params) != `{"deferImages":true,"threadId":"t","turnId":"u"}` {
				t.Fatalf("params=%s", envelope.Params)
			}
			index := "0"
			if malformed {
				index = "-1"
			}
			result := `{"data":[{"turnId":"u","item":{"id":"i","type":"imageGeneration","status":"completed","imageRef":{"turnId":"u","itemId":"i","index":` + index + `,"future":true},"future":true},"future":true}],"future":true}`
			c.readLoop(strings.NewReader(`{"id":"` + id + `","result":` + result + "}\n"))
			if err := <-done; (err != nil) != malformed {
				t.Fatalf("malformed=%v err=%v", malformed, err)
			}
		})
	}
}

func TestVoiceSettingsRead0179Presence(t *testing.T) {
	for _, supplied := range []bool{false, true} {
		c := newTransportHarness()
		enabled := true
		c.options.Initialize.Capabilities = protocolv2.Value(protocolv2.InitializeCapabilities{ExperimentalAPI: &enabled})
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		done := make(chan error, 1)
		go func() {
			var err error
			if supplied {
				_, err = c.Accounts().VoiceSettingsRead(ctx, protocolv2.Null[protocolv2.AccountVoiceSettingsReadParams]())
			} else {
				_, err = c.Accounts().VoiceSettingsRead(ctx)
			}
			done <- err
		}()
		writer := c.stdin.(*recordingWriteCloser)
		id := waitForWrittenRequest(t, writer, "account/voiceSettings/read", 1)
		var envelope map[string]json.RawMessage
		if err := json.Unmarshal(writer.Bytes(), &envelope); err != nil {
			t.Fatal(err)
		}
		params, present := envelope["params"]
		if present != supplied || supplied && string(params) != "null" {
			t.Fatalf("supplied=%v params=%s", supplied, params)
		}
		c.readLoop(strings.NewReader(`{"id":"` + id + `","result":{"selected":"marin","voices":[]}}` + "\n"))
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		cancel()
		c.cancel()
	}
}
