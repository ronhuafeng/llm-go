package protocolgen

import "testing"

func TestGeneratedPositionalTupleUnionContracts(t *testing.T) {
	const schema = `{"type":"object","properties":{"choice":{"$ref":"#/definitions/Choice"}},"required":["choice"],"definitions":{"Stage":{"type":"string","enum":["ready","done"]},"Record":{"type":"object","properties":{"label":{"type":"string"}},"required":["label"]},"Choice":{"anyOf":[{"type":"array","minItems":3,"maxItems":3,"items":[{"type":"string"},{"$ref":"#/definitions/Stage"},{"type":"boolean"}]},{"$ref":"#/definitions/Record"}]}}}`
	plan := ProtocolTypePlan{Types: []TypePlan{{Kind: TypePlanObjectStructCandidate, GeneratedRoot: true, TypeName: "Payload", SchemaPath: "Payload.json", Schema: mustParseSchema(t, schema), GeneratedDefinitions: map[string]bool{"Choice": true, "Stage": true, "Record": true}, Fields: []FieldPlan{{FieldName: "choice", GoType: "Choice", Kind: FieldPlanRef, Required: true, RefPath: "Payload.json#/definitions/Choice"}}}}}
	runGeneratedContracts(t, "Payload", plan, []string{
		`{"choice":["one","ready",true]}`, `{"choice":["two","done",false]}`, `{"choice":{"label":"full"}}`,
	}, []string{
		`{"choice":[]}`, `{"choice":["one","ready"]}`, `{"choice":["one","ready",true,1]}`,
		`{"choice":["one","unknown",true]}`, `{"choice":["one","ready",null]}`,
		`{"choice":[null,"ready",true]}`, `{"choice":{"label":"full","future":1}}`,
	})
}

func TestFixedTupleRejectsUnrepresentedConstraints(t *testing.T) {
	for _, schema := range []string{
		`{"type":"array","items":[{"type":"string"}]}`,
		`{"type":"array","minItems":0,"maxItems":1,"items":[{"type":"string"}]}`,
		`{"type":"array","minItems":1,"maxItems":2,"items":[{"type":"string"}]}`,
		`{"type":"array","minItems":1,"maxItems":1,"items":[{"type":"string"}],"uniqueItems":true}`,
		`{"type":"array","minItems":1,"maxItems":1,"items":[{"type":"string"}],"additionalItems":false}`,
		`{"type":"array","minItems":0,"maxItems":0,"items":[]}`,
	} {
		parsed := mustParseSchema(t, schema)
		if isFixedTupleSchema(parsed) || parsed.IsUnconstrained() || isSupportedScalarUnion([]*Schema{parsed, mustParseSchema(t, `{"type":"string"}`)}) {
			t.Fatalf("unsupported tuple accepted: %s", schema)
		}
	}
}

func TestTupleItemConstraintsFailBeforeGeneration(t *testing.T) {
	for _, constraint := range []string{`{"type":"string","pattern":"x"}`, `{"type":"string","enum":[]}`, `{"anyOf":[]}`, `{"oneOf":[]}`, `{"type":"string","enum":["x"]}`, `false`} {
		schema := mustParseSchema(t, `{"anyOf":[{"type":"array","minItems":1,"maxItems":1,"items":[`+constraint+`]},{"type":"string"}]}`)
		_, err := GenerateProtocolTypes(ProtocolTypePlan{Types: []TypePlan{{Kind: TypePlanScalarUnionCandidate, GeneratedRoot: true, TypeName: "Choice", SchemaPath: "Choice.json", Schema: schema}}})
		if err == nil {
			t.Fatalf("unrepresented item accepted: %s", constraint)
		}
	}
}
