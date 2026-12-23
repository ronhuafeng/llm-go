package protocolgen

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGeneratedUniqueStringArrays(t *testing.T) {
	root := t.TempDir()
	const schema = `{"type":"object","properties":{"keys":{"type":["array","null"],"items":{"type":"string"},"uniqueItems":true},"tags":{"type":"array","items":{"type":"string"},"uniqueItems":true}},"required":["tags"]}`
	if err := os.WriteFile(filepath.Join(root, "Payload.json"), []byte(schema), 0600); err != nil {
		t.Fatal(err)
	}
	matrix := CoverageMatrix{Types: []CoverageType{{Schema: "Payload.json", Type: "Payload", Stability: "stable"}}}
	for _, name := range []string{"keys", "tags"} {
		matrix.Fields = append(matrix.Fields, CoverageField{Field: name, Schema: "Payload.json", Path: "Payload.json#/properties/" + name, Required: name == "tags"})
	}
	plan, err := BuildProtocolTypePlanFromFacts(root, matrix, Manifest{Entries: []ManifestEntry{{Kind: "request", Direction: "client_to_server", Method: "payload/read", SourceSchema: "Payload.json"}}})
	if err != nil {
		t.Fatal(err)
	}
	runGeneratedContracts(t, "Payload", plan, []string{
		`{"tags":[]}`, `{"tags":["a","b"],"keys":null}`, `{"tags":["a"],"keys":[]}`, `{"tags":["a"],"keys":["a","b"]}`,
	}, []string{
		`{"tags":["a","a"]}`, `{"tags":[],"keys":["a","a"]}`, `{"tags":[],"keys":["a",1]}`,
	})
}
