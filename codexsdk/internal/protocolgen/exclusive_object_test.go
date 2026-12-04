package protocolgen

import (
	"strings"
	"testing"
)

const exclusiveFixture = `{"anyOf":[{"$ref":"#/definitions/Items"},{"type":"object","properties":{"data":true,"ok":{"type":"boolean"}},"required":["data","ok"]},{"type":"object","properties":{"error":{"type":"string"},"ok":{"type":"boolean","const":false}},"required":["error","ok"]}],"oneOf":[{"required":["items"]},{"required":["data"]},{"required":["error"]}],"definitions":{"Items":{"type":"object","properties":{"items":{"type":"array","items":{"type":"string"}},"ok":{"type":"boolean"}},"required":["items","ok"]}}}`

func TestGeneratedExclusiveObjectContracts(t *testing.T) {
	schema := mustParseSchema(t, exclusiveFixture)
	typ, err := planType(SchemaFile{Path: "Reply.json", TypeName: "Reply", Schema: schema})
	if err != nil {
		t.Fatal(err)
	}
	runGeneratedContracts(t, "Reply", ProtocolTypePlan{Types: []TypePlan{typ}}, []string{
		`{"items":[],"ok":true}`, `{"items":["x"],"ok":false}`,
		`{"data":null,"ok":true}`, `{"data":{"x":[1,null]},"ok":false}`,
		`{"error":"failed","ok":false}`,
	}, []string{
		`{}`, `{"ok":true}`, `{"items":null,"ok":true}`, `{"items":[3],"ok":true}`,
		`{"data":null}`, `{"data":{},"ok":null}`, `{"error":"failed","ok":true}`,
		`{"items":[],"data":null,"ok":true}`, `{"items":[],"data":3,"ok":false}`,
		`{"error":3,"data":{},"ok":false}`, `{"items":[],"error":"failed","ok":false}`,
		`{"data":{},"ok":true,"extra":1}`,
	})
}

func TestExclusiveObjectRejectsUnrepresentedConstraints(t *testing.T) {
	for _, schema := range []string{
		strings.Replace(exclusiveFixture, `"const":false`, `"const":null`, 1),
		strings.Replace(exclusiveFixture, `"const":false`, `"const":false,"futureConstraint":true`, 1),
		strings.Replace(exclusiveFixture, `"data":true`, `"data":{"type":"string","pattern":"x"}`, 1),
		strings.Replace(exclusiveFixture, `"required":["data"]`, `"required":["data"],"minProperties":2`, 1),
		strings.Replace(exclusiveFixture, `"required":["data","ok"]`, `"required":["data"]`, 1),
		strings.Replace(exclusiveFixture, `"required":["data","ok"]`, `"required":["data","ok"],"additionalProperties":false`, 1),
	} {
		typ, err := planType(SchemaFile{Path: "Reply.json", TypeName: "Reply", Schema: mustParseSchema(t, schema)})
		if err == nil {
			_, err = GenerateProtocolTypes(ProtocolTypePlan{Types: []TypePlan{typ}})
		}
		if err == nil {
			t.Fatalf("unrepresented constraint accepted: %s", schema)
		}
	}
}

func TestGeneratedArbitraryDiscriminator(t *testing.T) {
	schema := mustParseSchema(t, `{"oneOf":[{"type":"object","properties":{"speaker":{"type":"string","enum":["user"]},"text":{"type":"string"}},"required":["speaker","text"]},{"type":"object","properties":{"speaker":{"type":"string","enum":["assistant"]},"text":{"type":"string"}},"required":["speaker","text"]}]}`)
	typ, err := planType(SchemaFile{Path: "Message.json", TypeName: "Message", Schema: schema})
	if err != nil {
		t.Fatal(err)
	}
	runGeneratedContracts(t, "Message", ProtocolTypePlan{Types: []TypePlan{typ}}, []string{`{"speaker":"user","text":"hello"}`, `{"speaker":"assistant","text":"reply"}`}, []string{`{"speaker":"other","text":"x"}`, `{"speaker":"user"}`, `{"text":"x"}`, `{"speaker":"user","text":"x","extra":1}`})
}
