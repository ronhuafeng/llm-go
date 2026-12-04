package protocolv2

import (
	"encoding/json"
	"testing"
)

// These examples follow the unmodified rust-v0.174.0 schemas at
// 2d42293d1d32079068f1e4ed8aa70fdbf146ec01 and the existing public closed-record
// overlay. Validity is checked against the source before the generated API.
func TestDynamicToolResult0174SourceContract(t *testing.T) {
	check0172Contract[DynamicToolCallResult](t, compile0167Source(t, "../DynamicToolCallResponse.json"), []string{
		`{"contentItems":[],"success":true}`,
		`{"contentItems":[{"type":"inputText","text":"done"}],"success":false}`,
		`{"structuredContent":null,"success":true}`,
		`{"structuredContent":{},"success":true}`,
		`{"structuredContent":[1,"x",false,null],"success":false}`,
		`{"structuredContent":3,"success":true}`,
		`{"errorMessage":"failed","success":false}`,
	}, []string{
		`{}`, `{"success":true}`, `{"contentItems":[],"success":null}`,
		`{"contentItems":null,"success":true}`, `{"structuredContent":null}`,
		`{"errorMessage":"failed","success":true}`, `{"errorMessage":null,"success":false}`,
		`{"contentItems":[],"structuredContent":null,"success":true}`,
		`{"contentItems":[],"structuredContent":3,"success":false}`,
		`{"errorMessage":3,"structuredContent":{},"success":false}`,
		`{"errorMessage":"failed","contentItems":[],"success":false}`,
		`{"errorMessage":"failed","contentItems":[],"structuredContent":{},"success":false}`,
	}, `{"structuredContent":{},"success":true,"future":1}`)
	for _, value := range []DynamicToolCallResult{
		{Success: true}, {Success: true, ErrorMessage: ptr0174("failed")},
		{Success: true, ContentItems: []DynamicToolCallOutputContentItem{}, StructuredContent: ptr0174(JSONNull())},
	} {
		if _, err := json.Marshal(value); err == nil {
			t.Fatalf("invalid result encoded: %#v", value)
		}
	}
	// The pre-upgrade public name and its content-item struct literal still work.
	if _, err := json.Marshal(DynamicToolCallResponse{ContentItems: []DynamicToolCallOutputContentItem{}, Success: true}); err != nil {
		t.Fatal(err)
	}
	check0172Contract[DynamicToolCallParams](t, compile0167Source(t, "../DynamicToolCallParams.json"), []string{
		`{"arguments":{},"callId":"c","threadId":"t","tool":"tool","turnId":"u"}`,
		`{"arguments":{},"callId":"c","threadId":"t","tool":"tool","turnId":"u","supportedResultFormat":null}`,
		`{"arguments":{},"callId":"c","threadId":"t","tool":"tool","turnId":"u","supportedResultFormat":"structuredContent"}`,
	}, []string{
		`{"arguments":{},"callId":"c","threadId":"t","tool":"tool","turnId":"u","supportedResultFormat":"other"}`,
	}, "")
}

func ptr0174[T any](value T) *T { return &value }

func TestWellbeing0174SourceContract(t *testing.T) {
	check0172Contract[AgentMessageModeration](t, compile0169Definition(t, "TurnStartResponse.json", "AgentMessageModeration"), []string{
		`{"moderated":false}`, `{"moderated":true,"promptWellbeingResults":null}`,
		`{"moderated":false,"promptWellbeingResults":[]}`,
		`{"moderated":false,"promptWellbeingResults":[{"inputItemId":"i","labels":["a"],"scores":{"a":0.75,"b":-1.5}}]}`,
	}, []string{
		`{"moderated":false,"promptWellbeingResults":[{"inputItemId":"i","labels":[],"scores":{"a":"0.75"}}]}`,
		`{"moderated":false,"promptWellbeingResults":[{"inputItemId":"i","labels":[],"scores":{"a":null}}]}`,
		`{"moderated":false,"promptWellbeingResults":[{"inputItemId":"i","labels":[]}]}`,
	}, `{"moderated":false,"promptWellbeingResults":[{"inputItemId":"i","labels":[],"scores":{},"future":1}]}`)
}

func TestGuardian0174SourceContract(t *testing.T) {
	check0172Contract[GuardianRootEvidence](t, compile0169Definition(t, "ThreadGuardianReviewParams.json", "GuardianRootEvidence"), []string{
		`{"messages":[],"missingAssistantContext":false,"missingUserInstructions":true}`,
		`{"messages":[{"role":"user","text":"task"},{"role":"assistant","text":"context"}],"missingAssistantContext":false,"missingUserInstructions":false}`,
	}, []string{
		`{"messages":[],"missingAssistantContext":false}`,
		`{"messages":[{"role":"system","text":"task"}],"missingAssistantContext":false,"missingUserInstructions":false}`,
		`{"messages":[{"role":"user"}],"missingAssistantContext":false,"missingUserInstructions":false}`,
		`{"messages":[{"role":"user","text":"task","future":true}],"missingAssistantContext":false,"missingUserInstructions":false}`,
	}, "")
	check0172Contract[ThreadGuardianReviewParams](t, compile0167Source(t, "ThreadGuardianReviewParams.json"), []string{
		`{"threadId":"t","toolCall":{"type":"function_call","name":"tool","arguments":"{}","call_id":"c"}}`,
		`{"threadId":"t","toolCall":{"type":"function_call","name":"tool","arguments":"{}","call_id":"c"},"rootEvidence":null}`,
	}, []string{
		`{"threadId":"t"}`, `{"threadId":"t","toolCall":null}`,
	}, `{"threadId":"t","toolCall":{"type":"function_call","name":"tool","arguments":"{}","call_id":"c"},"future":true}`)
}

func TestVoiceSettings0174SourceContract(t *testing.T) {
	check0172Contract[AccountVoiceSettingsReadResponse](t, compile0167Source(t, "AccountVoiceSettingsReadResponse.json"), []string{
		`{"selected":"marin","voices":[]}`, `{"selected":"marin","voices":[{"name":"Marin","voice":"marin"}]}`,
	}, []string{`{"selected":"marin"}`, `{"voices":[]}`, `{"selected":"marin","voices":[{"voice":"marin"}]}`}, `{"selected":"marin","voices":[{"name":"Marin","voice":"marin","future":true}]}`)
	check0172Contract[AccountVoiceSettingsWriteParams](t, compile0167Source(t, "AccountVoiceSettingsWriteParams.json"), []string{`{"voice":"marin"}`}, []string{`{}`, `{"voice":null}`}, `{"voice":"marin","future":true}`)
	var start ThreadRealtimeStartParams
	if err := json.Unmarshal([]byte(`{"threadId":"t","outputModality":"audio","voice":"marin"}`), &start); err == nil {
		t.Fatal("removed realtime Start voice accepted")
	}
}

func TestOptionalFields0174SourceContract(t *testing.T) {
	check0172Contract[ListMcpServerStatusParams](t, compile0167Source(t, "ListMcpServerStatusParams.json"), []string{`{}`, `{"connectorId":null}`, `{"connectorId":"c"}`}, []string{`{"connectorId":3}`}, `{"connectorId":"c","future":1}`)
	check0172Contract[ThreadDeleteParams](t, compile0167Source(t, "ThreadDeleteParams.json"), []string{`{"threadId":"t"}`, `{"threadId":"t","savedSideChatIds":null}`, `{"threadId":"t","savedSideChatIds":[]}`, `{"threadId":"t","savedSideChatIds":["side"]}`}, []string{`{"threadId":"t","savedSideChatIds":[3]}`}, `{"threadId":"t","savedSideChatIds":[],"future":1}`)
	check0172Contract[McpServerStatusUpdatedNotification](t, compile0167Source(t, "McpServerStatusUpdatedNotification.json"), []string{`{"name":"s","status":"ready"}`, `{"name":"s","status":"ready","durationMs":null}`, `{"name":"s","status":"ready","durationMs":18446744073709551615}`}, []string{`{"name":"s","status":"ready","durationMs":-1}`, `{"name":"s","status":"ready","durationMs":"3"}`}, `{"name":"s","status":"ready","durationMs":3,"future":1}`)
	check0172Contract[ConfiguredHookHandler](t, compile0169Definition(t, "ConfigRequirementsReadResponse.json", "ConfiguredHookHandler"), []string{`{"type":"mcp_tool","server":"s","tool":"t","input":{},"additionalContextLimit":null}`, `{"type":"mcp_tool","server":"s","tool":"t","input":{},"additionalContextLimit":0}`}, []string{`{"type":"mcp_tool","server":"s","tool":"t","input":{},"additionalContextLimit":-1}`}, `{"type":"mcp_tool","server":"s","tool":"t","input":{},"additionalContextLimit":0,"future":1}`)
	check0172Contract[ThreadItem](t, compile0169Definition(t, "ThreadReadResponse.json", "ThreadItem"), []string{`{"id":"i","type":"imageGeneration","status":"completed","result":"image","imageMetadata":{"score":0.5,"extra":[1,null]}}`}, []string{`{"id":"i","type":"imageGeneration","status":"completed","result":"image","imageMetadata":null}`}, `{"id":"i","type":"imageGeneration","status":"completed","result":"image","imageMetadata":{},"future":1}`)
}
