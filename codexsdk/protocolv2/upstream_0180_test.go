package protocolv2

import (
	"encoding/json"
	"testing"
)

// These examples are checked against the unmodified official rust-v0.180.0
// export at cc8ab2ea5654c15673ca3095fee461c88429a0c3 before public overlays.
func TestCompactFeatures0180SourceContract(t *testing.T) {
	check0172Contract[ExperimentalFeatureListParams](t, compile0167Source(t, "ExperimentalFeatureListParams.json"), []string{
		`{}`, `{"compact":null,"names":null}`, `{"compact":true,"names":[]}`,
		`{"compact":false,"names":["one","two"]}`,
	}, []string{
		`{"names":["one","one"]}`, `{"names":[1]}`, `{"compact":1}`,
	}, `{"names":["one"],"future":true}`)
	const record = `{"name":"feature","stage":"beta","enabled":true,"defaultEnabled":false,"displayName":"Feature","description":null,"announcement":null}`
	check0172Contract[ExperimentalFeatureListResponse](t, compile0167Source(t, "ExperimentalFeatureListResponse.json"), []string{
		`{"data":[]}`, `{"data":[],"states":[]}`,
		`{"data":[],"states":[["feature","beta",true,false]]}`,
		`{"data":[],"states":[["one","stable",false,true],` + record + `]}`,
		`{"data":[` + record + `],"nextCursor":null}`,
	}, []string{
		`{"data":[],"states":null}`, `{"data":[],"states":[[]]}`,
		`{"data":[],"states":[["feature","beta",true]]}`,
		`{"data":[],"states":[["feature","beta",true,false,1]]}`,
		`{"data":[],"states":[["feature","bad-stage",true,false]]}`,
		`{"data":[],"states":[["feature","beta",null,false]]}`,
		`{"data":[],"states":[[false,"beta",true,false]]}`,
		`{"data":[],"states":[{"name":"feature"}]}`,
	}, `{"data":[],"states":[`+record+`],"future":true}`)
	row := ExperimentalFeatureStateArray{Item0: "feature", Item1: ExperimentalFeatureStageBeta, Item2: true, Item3: false}
	wire, err := json.Marshal(NewExperimentalFeatureStateArray(row))
	if err != nil || string(wire) != `["feature","beta",true,false]` {
		t.Fatalf("typed tuple: %s, %v", wire, err)
	}
	row.Item1 = "bad-stage"
	if _, err := json.Marshal(NewExperimentalFeatureStateArray(row)); err == nil {
		t.Fatal("encoded invalid tuple enum")
	}
	if _, err := json.Marshal(ExperimentalFeatureListParams{Names: Value([]string{"one", "one"})}); err == nil {
		t.Fatal("encoded duplicate names")
	}
}

func TestCompactFeatures0180ObservationPolicy(t *testing.T) {
	const wire = `{"data":[],"states":[{"name":"feature","stage":"beta","enabled":true,"defaultEnabled":false,"future":1}],"future":1}`
	source := compile0167Source(t, "ExperimentalFeatureListResponse.json")
	if err := source.Validate(decode0167JSON(t, []byte(wire))); err != nil {
		t.Fatal(err)
	}
	var response ExperimentalFeatureListResponse
	if err := json.Unmarshal([]byte(wire), &response); err == nil {
		t.Fatal("standalone value accepted unknown fields")
	}
	if err := unmarshalServerObservation([]byte(wire), &response); err != nil {
		t.Fatal(err)
	}
	if response.States == nil || len(*response.States) != 1 {
		t.Fatal("compact state lost")
	}
	record, ok := (*response.States)[0].AsObject()
	if !ok || record.Name != "feature" {
		t.Fatalf("record alternative lost: %+v", record)
	}
	for _, invalid := range []string{
		`{"data":[],"states":[["feature","beta",null,false]]}`,
		`{"data":[],"states":[{"name":"feature","stage":"bad-stage","enabled":true,"defaultEnabled":false,"future":1}]}`,
	} {
		if err := unmarshalServerObservation([]byte(invalid), &response); err == nil {
			t.Fatalf("observation accepted known-field defect: %s", invalid)
		}
	}
}

func TestOrganizationMessages0180SourceContract(t *testing.T) {
	check0172Contract[DismissOrganizationMessageParams](t, compile0167Source(t, "DismissOrganizationMessageParams.json"), []string{
		`{"messageId":"message","scopeId":"scope"}`,
	}, []string{`{"messageId":"message"}`, `{"messageId":null,"scopeId":"scope"}`}, `{"messageId":"message","scopeId":"scope","future":1}`)
	check0172Contract[GetWorkspaceMessagesResponse](t, compile0167Source(t, "GetWorkspaceMessagesResponse.json"), []string{
		`{"featureEnabled":true,"messages":[]}`, `{"featureEnabled":true,"messages":[],"gateway":null}`,
		`{"featureEnabled":true,"messages":[],"gateway":{"scopeId":"scope"}}`,
		`{"featureEnabled":true,"messages":[],"gateway":{"scopeId":"scope","dismissedMessageId":"message"}}`,
	}, []string{
		`{"featureEnabled":true,"messages":[],"gateway":{}}`,
		`{"featureEnabled":true,"messages":[],"gateway":{"scopeId":3}}`,
	}, `{"featureEnabled":true,"messages":[],"gateway":{"scopeId":"scope","future":1}}`)
}

func TestMessageMetadata0180SourceContract(t *testing.T) {
	check0172Contract[MessageFileEnvironment](t, compile0169Definition(t, "ThreadReadResponse.json", "MessageFileEnvironment"), []string{
		`{"environmentId":"env","workspaceRoots":[]}`,
		`{"environmentId":"env","workspaceRoots":["/workspace"],"cwd":null}`,
		`{"environmentId":"env","workspaceRoots":["C:\\work"],"cwd":"C:\\work"}`,
	}, []string{`{"environmentId":"env"}`, `{"environmentId":"env","workspaceRoots":[3]}`}, `{"environmentId":"env","workspaceRoots":[],"future":true}`)
	check0172Contract[ThreadItem](t, compile0169Definition(t, "ThreadReadResponse.json", "ThreadItem"), []string{
		`{"type":"agentMessage","id":"i","text":"ok","fileEnvironment":{"environmentId":"env","workspaceRoots":["/work"],"cwd":"/work"}}`,
		`{"type":"agentMessage","id":"i","text":"ok","fileEnvironment":null}`,
		`{"type":"functionCallOutput","id":"i","name":"tool","output":"text","kind":"delegation","isSteer":true}`,
		`{"type":"functionCallOutput","id":"i","name":"tool","output":"text","kind":"automation","isSteer":false}`,
		`{"type":"functionCallOutput","id":"i","name":"tool","output":"text","kind":null}`,
	}, []string{
		`{"type":"agentMessage","id":"i","text":"ok","fileEnvironment":{"environmentId":"env"}}`,
		`{"type":"functionCallOutput","id":"i","name":"tool","output":"text","kind":"other"}`,
		`{"type":"functionCallOutput","id":"i","name":"tool","output":"text","isSteer":null}`,
	}, `{"type":"agentMessage","id":"i","text":"ok","fileEnvironment":{"environmentId":"env","workspaceRoots":[],"future":1}}`)
	check0172Contract[TurnToolOutput](t, compile0169Definition(t, "TurnStartParams.json", "TurnToolOutput"), []string{
		`{"name":"tool","output":"text"}`, `{"name":"tool","output":"text","kind":null}`,
		`{"name":"tool","output":"text","kind":"toolResult"}`, `{"name":"tool","output":"text","kind":"automation"}`,
	}, []string{`{"name":"tool","output":"text","kind":"other"}`}, `{"name":"tool","output":"text","kind":"automation","future":true}`)
}

func TestConfigAndFeedback0180SourceContract(t *testing.T) {
	check0172Contract[ConfigReadParams](t, compile0167Source(t, "ConfigReadParams.json"), []string{
		`{}`, `{"excludeOrigins":null}`, `{"excludeOrigins":false}`, `{"excludeOrigins":true}`,
	}, []string{`{"excludeOrigins":"true"}`}, `{"excludeOrigins":true,"future":1}`)
	check0172Contract[FeedbackUploadParams](t, compile0167Source(t, "FeedbackUploadParams.json"), []string{
		`{"classification":"bug","includeLogs":true,"modelRequestShare":{"chatgptAccountId":"account","userId":"user"}}`,
		`{"classification":"bug","includeLogs":false,"modelRequestShare":null}`,
	}, []string{
		`{"classification":"bug","includeLogs":true,"modelRequestShare":{"userId":"user"}}`,
	}, `{"classification":"bug","includeLogs":true,"modelRequestShare":{"chatgptAccountId":"account","userId":"user","future":1}}`)
	check0172Contract[OtelRequirements](t, compile0169Definition(t, "ConfigRequirementsReadResponse.json", "OtelRequirements"), []string{
		`{"resource_attributes":{"service.name":"codex"}}`, `{"resource_attributes":null}`,
	}, []string{`{"resource_attributes":{"service.name":3}}`}, `{"resource_attributes":{},"future":1}`)
}

func TestImage0180OpenAnyOfSourceContract(t *testing.T) {
	check0172Contract[UserInput](t, compile0169Definition(t, "TurnStartParams.json", "UserInput"), []string{
		`{"type":"image","url":"ok"}`, `{"type":"image","fileId":"f"}`,
		`{"type":"image","url":"ok","fileId":"f"}`,
		`{"type":"image","url":"ok","fileId":3}`,
		`{"type":"image","url":false,"fileId":"f"}`,
		`{"type":"image","url":"ok","fileId":null}`,
	}, []string{
		`{"type":"image"}`, `{"type":"image","url":false,"fileId":3}`,
	}, `{"type":"image","url":"ok","future":true}`)
}
