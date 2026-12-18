package protocolupgrade

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRequestMappingsWithSchemaHelperInvocations0179(t *testing.T) {
	// Reduced from def35dcf1e9d's common.rs: @schema helper invocations
	// precede the actual table and must not replace its wire mappings.
	const helpers = `macro_rules! client_request_definitions {
    () => {
        fn export() {
            <client_request_definitions!(@schema $response) as TS>::export_all_to(out_dir)?;
        }
        fn visit() { v.visit::<client_request_definitions!(@schema $response)>(); }
    };
}

`
	const table = `client_request_definitions! {
    Initialize => "initialize" {
        params: v1::InitializeParams,
        serialization: None,
        response: v1::InitializeResponse,
    },
}
server_request_definitions! {}
`
	path := filepath.Join(t.TempDir(), "common.rs")
	if err := os.WriteFile(path, []byte(helpers+table), 0600); err != nil {
		t.Fatal(err)
	}
	mappings, err := parseRequestMappings(path)
	if err != nil || len(mappings) != 1 || mappings["initialize"].responseType != "InitializeResponse" {
		t.Fatalf("mappings=%v err=%v", mappings, err)
	}
	// Helper invocations alone are not evidence that a wire table exists.
	if err := os.WriteFile(path, []byte(helpers+"server_request_definitions! {}"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := parseRequestMappings(path); err == nil {
		t.Fatal("missing client request table accepted")
	}
	// A real ambiguous mapping remains a defect.
	if err := os.WriteFile(path, []byte(helpers+table[:len(table)-len("server_request_definitions! {}\n")]+`server_request_definitions! {
    Other => "initialize" {
        response: v2::OtherResponse,
    },
}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := parseRequestMappings(path); err == nil {
		t.Fatal("duplicate wire mapping accepted")
	}
}

func TestRequestMappingUsesExportedStableSchemaName0179(t *testing.T) {
	path := filepath.Join(t.TempDir(), "common.rs")
	// common.rs exports both stable and experimental shapes using this name.
	const source = `client_request_definitions! {
    ThreadTurnsList => "thread/turns/list" {
        response: v2::ThreadTurnsListPage<v2::ThreadTurnRows>,
        stable_schema: v2::ThreadTurnsListResponse,
        experimental_schema: v2::ThreadTurnsListPage<Vec<v2::ThreadListTurn>>,
    },
}
server_request_definitions! {}`
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	mappings, err := parseRequestMappings(path)
	if err != nil || mappings["thread/turns/list"].responseType != "ThreadTurnsListResponse" {
		t.Fatalf("mappings=%v err=%v", mappings, err)
	}
}
