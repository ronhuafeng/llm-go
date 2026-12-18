package protocolgen

import "testing"

func TestTaggedChoicePreservesOpenAlternatives(t *testing.T) {
	const schema = `{
	  "type":"object",
	  "properties":{"item":{"$ref":"#/definitions/Choice"}},
	  "required":["item"],
	  "definitions":{
	    "Choice":{"anyOf":[{"$ref":"#/definitions/Original"},{"oneOf":[
	      {"type":"object","properties":{"type":{"type":"string","enum":["image"]},"imageRef":{"type":"string"}},"required":["type","imageRef"]}
	    ]}]},
	    "Original":{"oneOf":[
	      {"type":"object","properties":{"type":{"type":"string","enum":["text"]},"text":{"type":"string"}},"required":["type","text"]},
	      {"type":"object","properties":{"type":{"type":"string","enum":["image"]}},"required":["type"],"anyOf":[
	        {"type":"object","properties":{"url":{"type":"string"}},"required":["url"]},
	        {"type":"object","properties":{"fileId":{"type":"string"}},"required":["fileId"]}
	      ]}
	    ]}
	  }
	}`
	plan := ProtocolTypePlan{Types: []TypePlan{{
		Kind: TypePlanObjectStructCandidate, TypeName: "Record", SchemaPath: "Record.json", Schema: mustParseSchema(t, schema),
		Fields: []FieldPlan{{FieldName: "item", GoType: "protocolv2.Choice", RefPath: "Record.json#/definitions/Choice", Kind: FieldPlanRef, Required: true}},
	}}}
	runGeneratedContracts(t, "Record", plan, []string{
		`{"item":{"type":"text","text":"ordinary"}}`,
		`{"item":{"type":"image","url":"old"}}`,
		`{"item":{"type":"image","fileId":"old"}}`,
		`{"item":{"type":"image","imageRef":"new"}}`,
		`{"item":{"type":"image","imageRef":1,"url":"old"}}`,
		`{"item":{"type":"image","imageRef":"new","url":false}}`,
	}, []string{
		`{"item":{"type":"image"}}`,
		`{"item":{"type":"image","imageRef":1,"url":false}}`,
		`{"item":{"type":"image","imageRef":"new","notDeclared":1}}`,
		`{"item":{"type":"text","imageRef":"new"}}`,
	})
}
