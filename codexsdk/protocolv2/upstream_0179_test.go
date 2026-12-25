package protocolv2

import (
	"encoding/json"
	"strings"
	"testing"
)

// Wire examples checked against the official rust-v0.179.0 export at
// def35dcf1e9d26e96d542cbe87d9db15d088cb6b.
func TestAccount0179SourceContract(t *testing.T) {
	for _, plan := range []string{"pro", "hc_consumption", "law", "finserv", "bad-plan"} {
		t.Run(plan, func(t *testing.T) {
			raw := []byte(`{"account":{"type":"chatgpt","email":null,"planType":"` + plan + `"},"requiresOpenaiAuth":true}`)
			want := plan != "bad-plan"
			source := compile0167Source(t, "GetAccountResponse.json")
			if got := source.Validate(decode0167JSON(t, raw)) == nil; got != want {
				t.Fatalf("upstream accepted=%v, want %v", got, want)
			}
			var result GetAccountResponse
			if err := unmarshalServerObservation(raw, &result); (err == nil) != want {
				t.Fatalf("server observation: accepted=%v, want %v: %v", err == nil, want, err)
			}
		})
	}
	check0172Contract[SpendControlLimitSnapshot](t, compile0169Definition(t, "GetAccountRateLimitsResponse.json", "SpendControlLimitSnapshot"), []string{
		`{"limit":"2.50","remainingPercent":100,"resetsAt":1,"used":"0"}`,
		`{"limit":"2.50","remainingPercent":60,"resetsAt":1,"unit":"usd","used":"1.00"}`,
		`{"limit":"unlimited","remainingPercent":100,"resetsAt":1,"unit":"credit","used":"3"}`,
	}, []string{
		`{"limit":"2.50","remainingPercent":60,"resetsAt":1,"unit":"points","used":"1.00"}`,
	}, "")
	check0172Contract[CodexErrorInfo](t, compile0169Definition(t, "ThreadReadResponse.json", "CodexErrorInfo"), []string{
		`"gatewaySpendLimitExceeded"`, `"futureErrorCode"`,
	}, []string{`55`}, "")
	wire, err := json.Marshal(GetAccountRateLimitsParams{ThreadID: Value("thread-with-its-own-provider")})
	if err != nil || string(wire) != `{"threadId":"thread-with-its-own-provider"}` {
		t.Fatalf("thread quota params: %s, %v", wire, err)
	}
}

func TestHistory0179SourceContract(t *testing.T) {
	const agent = `{"turnId":"t","item":{"type":"agentMessage","id":"agent","text":"ok"}}`
	const generated = `{"turnId":"t","item":{"type":"imageGeneration","id":"img","status":"completed","imageRef":{"turnId":"t","itemId":"img","index":0}}}`
	const user = `{"turnId":"t","item":{"type":"userMessage","id":"user","content":[{"type":"image","url":"data:image/png;base64,AA=="},{"type":"image","imageRef":{"turnId":"t","itemId":"user","index":1}}]}}`
	const mixed = `{"data":[` + agent + `,` + generated + `,` + user + `],"nextCursor":"next"}`
	const broken = `{"data":[{"turnId":"t","item":{"type":"imageGeneration","id":"img","status":"completed","imageRef":{"turnId":"t","itemId":"img"}}}]}`
	check0172Contract[ThreadItemsListResponse](t, compile0167Source(t, "ThreadItemsListResponse.json"), []string{
		`{"data":[]}`, `{"data":[` + agent + `]}`, mixed,
	}, []string{broken, `{"data":null}`}, "")
	var history ThreadItemsListResponse
	if err := unmarshalServerObservation([]byte(mixed), &history); err != nil || len(history.Data) != 3 {
		t.Fatalf("history view: %+v, %v", history, err)
	}
	payload, ok := history.Data[1].Item.AsImageGeneration()
	if !ok || payload.ImageRef == nil || payload.Result != nil {
		t.Fatalf("reference became a different image payload: %+v", payload)
	}
	var turns ThreadTurnsListResponse
	const turnPage = `{"data":[{"id":"t","status":"completed","items":[]}],"itemsRevision":"opaque"}`
	if err := unmarshalServerObservation([]byte(turnPage), &turns); err != nil || turns.ItemsRevision == nil || turns.ItemsRevision.Value == nil || *turns.ItemsRevision.Value != "opaque" {
		t.Fatalf("turn page revision lost: %+v, %v", turns, err)
	}
}

func TestHistory0179NoUnrecognizedFieldsInStandaloneValue(t *testing.T) {
	var result ThreadItemsListResponse
	err := json.Unmarshal([]byte(`{"data":[],"future":true}`), &result)
	if err == nil || !strings.Contains(err.Error(), "future") {
		t.Fatalf("expected explicit unknown field error, got %v", err)
	}
}
