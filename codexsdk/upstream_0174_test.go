package codexsdk

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/ronhuafeng/llm-go/codexsdk/protocolv2"
)

func TestAccountVoiceSettings0174WireContract(t *testing.T) {
	for _, write := range []bool{false, true} {
		t.Run(map[bool]string{false: "read", true: "write"}[write], func(t *testing.T) {
			c := newTransportHarness()
			defer c.cancel()
			for _, method := range []string{"account/voiceSettings/read", "account/voiceSettings/write"} {
				if c.checkProtocolMethodAllowed(method) == nil {
					t.Fatal("experimental voice settings admitted without application opt-in")
				}
			}
			enabled := true
			c.options.Initialize.Capabilities = protocolv2.Value(protocolv2.InitializeCapabilities{ExperimentalAPI: &enabled})
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			done := make(chan error, 1)
			method := "account/voiceSettings/read"
			result := `{"selected":"marin","voices":[{"name":"Marin","voice":"marin","future":1}],"future":true}`
			if write {
				method = "account/voiceSettings/write"
				result = `{}`
			}
			go func() {
				if write {
					_, err := c.Accounts().VoiceSettingsWrite(ctx, protocolv2.AccountVoiceSettingsWriteParams{Voice: "marin"})
					done <- err
					return
				}
				response, err := c.Accounts().VoiceSettingsRead(ctx)
				if err == nil && (response.Selected != "marin" || len(response.Voices) != 1 || response.Voices[0].Voice != "marin") {
					t.Error("read response lost voice settings")
				}
				done <- err
			}()
			writer := c.stdin.(*recordingWriteCloser)
			id := waitForWrittenRequest(t, writer, method, 1)
			var envelope map[string]json.RawMessage
			if err := json.Unmarshal(writer.Bytes(), &envelope); err != nil {
				t.Fatal(err)
			}
			if write {
				if string(envelope["params"]) != `{"voice":"marin"}` {
					t.Fatalf("write params=%s", envelope["params"])
				}
			} else if _, present := envelope["params"]; present {
				t.Fatal("read sent unexpected params")
			}
			c.readLoop(strings.NewReader(`{"id":"` + id + `","result":` + result + "}\n"))
			if err := <-done; err != nil {
				t.Fatal(err)
			}
		})
	}
}
