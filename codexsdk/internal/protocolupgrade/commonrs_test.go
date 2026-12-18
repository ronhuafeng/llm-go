package protocolupgrade

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRequestMappingsUsePublicSchemaNames(t *testing.T) {
	const source = `
macro_rules! client_request_definitions {
    ($response:ty) => {
        type Response = client_request_definitions!(@schema $response);
    };
}
client_request_definitions! {
    Initialize => "initialize" {
        params: v1::InitializeParams,
        serialization: None,
        response: v1::InitializeResponse,
    },
    ThreadTurnsList => "thread/turns/list" {
        params: v2::ThreadTurnsListParams,
        serialization: None,
        response: v2::ThreadTurnsListPage<v2::ThreadTurnRows>,
        stable_schema: v2::ThreadTurnsListResponse,
        experimental_schema: v2::ThreadTurnsListPage<Vec<v2::ThreadListTurn>>,
    },
}
server_request_definitions! {}
`
	p := filepath.Join(t.TempDir(), "common.rs")
	if err := os.WriteFile(p, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	mappings, err := parseRequestMappings(p)
	if err != nil {
		t.Fatal(err)
	}
	for method, want := range map[string]string{
		"initialize":        "InitializeResponse",
		"thread/turns/list": "ThreadTurnsListResponse",
	} {
		if got := mappings[method].responseType; got != want {
			t.Errorf("%s response schema = %q, want %q", method, got, want)
		}
	}
}
