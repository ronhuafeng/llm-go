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
	for _, mode := range []string{"read", "read-language", "write"} {
		t.Run(mode, func(t *testing.T) {
			write := mode == "write"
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
				var params []*protocolv2.Nullable[protocolv2.AccountVoiceSettingsReadParams]
				if mode == "read-language" {
					params = append(params, protocolv2.Value(protocolv2.AccountVoiceSettingsReadParams{SpokenLanguage: protocolv2.Value("zh-CN")}))
				}
				response, err := c.Accounts().VoiceSettingsRead(ctx, params...)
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
			} else if mode == "read-language" {
				if string(envelope["params"]) != `{"spokenLanguage":"zh-CN"}` {
					t.Fatalf("read params=%s", envelope["params"])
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
