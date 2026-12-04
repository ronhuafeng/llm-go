package protocolgen

import "testing"

func TestGeneratedDoubleMapContracts(t *testing.T) {
	schema := mustParseSchema(t, `{"type":"object","properties":{"scores":{"type":"object","additionalProperties":{"type":"number","format":"double"}}},"required":["scores"]}`)
	field, err := planField(CoverageField{Field: "scores", Schema: "Score.json", Path: "Score.json#/properties/scores", Required: true}, schema.Properties["scores"])
	if err != nil {
		t.Fatal(err)
	}
	typ := TypePlan{Kind: TypePlanObjectStructCandidate, TypeName: "Score", SchemaPath: "Score.json", Schema: schema, Fields: []FieldPlan{field}}
	runGeneratedContracts(t, "Score", ProtocolTypePlan{Types: []TypePlan{typ}}, []string{`{"scores":{}}`, `{"scores":{"a":0.75,"b":-2.5,"c":1}}`}, []string{`{}`, `{"scores":null}`, `{"scores":{"a":null}}`, `{"scores":{"a":"0.75"}}`, `{"scores":{},"extra":1}`})
}

func TestDoubleMapDoesNotEraseConstraints(t *testing.T) {
	for _, wire := range []string{
		`{"type":"object","additionalProperties":{"type":"number","format":"double","minimum":0}}`,
		`{"type":"object","additionalProperties":{"type":"number","format":"double","multipleOf":0.5}}`,
		`{"type":"object","additionalProperties":{"type":"number","format":"double"},"minProperties":1}`,
	} {
		schema := mustParseSchema(t, wire)
		if doubleMapCanPlanBeforeRecursiveConstraints(schema) {
			t.Fatalf("unrepresented constraints accepted: %s", wire)
		}
		field, err := planField(CoverageField{Field: "scores", Path: "Score.json#/properties/scores", Required: true}, schema)
		if err == nil && field.Kind != FieldPlanConstrainedDeferred {
			t.Fatalf("unrepresented constraints lost: %s", wire)
		}
	}
}
