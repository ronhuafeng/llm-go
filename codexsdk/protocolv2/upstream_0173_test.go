package protocolv2

import "testing"

// These examples come from the unmodified rust-v0.173.0 schemas at
// fcff6f6317b59220fa4a928b10c8f75cc706960d. The shared contract checker also
// checks lossless round trips and the accepted public closed-record overlay.
func TestGatewayOAuthTarget0173SourceContract(t *testing.T) {
	check0172Contract[GatewayOAuthLoginParams](t, compile0169Definition(t, "NullableGatewayOAuthLoginParams.json", "GatewayOAuthLoginParams"), []string{
		`{}`, `{"target":null}`, `{"target":{"kind":"configServer"}}`,
		`{"deviceAuth":true,"target":{"kind":"configServer"}}`,
	}, []string{
		`{"target":{}}`, `{"target":{"kind":"other"}}`, `{"target":3}`,
	}, `{"target":{"kind":"configServer","future":true}}`)
}

func TestHookFailurePolicy0173SourceContract(t *testing.T) {
	check0172Contract[ConfiguredHookHandler](t, compile0169Definition(t, "ConfigRequirementsReadResponse.json", "ConfiguredHookHandler"), []string{
		`{"type":"command","async":false,"command":"check"}`,
		`{"type":"command","async":false,"command":"check","onFailure":null}`,
		`{"type":"command","async":false,"command":"check","onFailure":"continue"}`,
		`{"type":"command","async":false,"command":"check","onFailure":"block"}`,
		`{"type":"mcp_tool","server":"s","tool":"t","input":{},"onFailure":"block"}`,
		`{"type":"mcp_tool","server":"s","tool":"t","input":{},"onFailure":null}`,
	}, []string{
		`{"type":"command","async":false,"command":"check","onFailure":"other"}`,
		`{"type":"mcp_tool","server":"s","tool":"t","input":{},"onFailure":false}`,
	}, `{"type":"command","async":false,"command":"check","onFailure":"block","future":true}`)
}

func TestFilesystemSize0173SourceContract(t *testing.T) {
	check0172Contract[FsGetMetadataResponse](t, compile0167Source(t, "FsGetMetadataResponse.json"), []string{
		`{"createdAtMs":0,"modifiedAtMs":0,"isDirectory":false,"isFile":true,"isSymlink":false}`,
		`{"createdAtMs":0,"modifiedAtMs":0,"isDirectory":true,"isFile":false,"isSymlink":false,"sizeBytes":null}`,
		`{"createdAtMs":0,"modifiedAtMs":0,"isDirectory":false,"isFile":true,"isSymlink":false,"sizeBytes":0}`,
		`{"createdAtMs":0,"modifiedAtMs":0,"isDirectory":false,"isFile":true,"isSymlink":false,"sizeBytes":18446744073709551615}`,
	}, []string{
		`{"createdAtMs":0,"modifiedAtMs":0,"isDirectory":false,"isFile":true,"isSymlink":false,"sizeBytes":-1}`,
		`{"createdAtMs":0,"modifiedAtMs":0,"isDirectory":false,"isFile":true,"isSymlink":false,"sizeBytes":"3"}`,
	}, `{"createdAtMs":0,"modifiedAtMs":0,"isDirectory":false,"isFile":true,"isSymlink":false,"sizeBytes":3,"future":true}`)
}

func TestGuardianAssessment0173SourceContract(t *testing.T) {
	check0172Contract[ThreadGuardianReviewResponse](t, compile0167Source(t, "ThreadGuardianReviewResponse.json"), []string{
		`{"callId":"c","assessment":{"outcome":"allow","rationale":"reviewed","riskLevel":"low","userAuthorization":"high"}}`,
		`{"callId":"c","assessment":{"outcome":"deny","rationale":"reviewed","riskLevel":"critical","userAuthorization":"unknown"}}`,
	}, []string{
		`{"callId":"c"}`, `{"callId":"c","assessment":null}`,
		`{"callId":"c","assessment":{"outcome":"allow","riskLevel":"low","userAuthorization":"high"}}`,
		`{"callId":"c","assessment":{"outcome":"other","rationale":"reviewed","riskLevel":"low","userAuthorization":"high"}}`,
	}, `{"callId":"c","assessment":{"outcome":"allow","rationale":"reviewed","riskLevel":"low","userAuthorization":"high","future":true}}`)
}

func TestAdditionalContext0173SourceContract(t *testing.T) {
	check0172Contract[TurnStartParams](t, compile0167Source(t, "TurnStartParams.json"), []string{
		`{"threadId":"t","input":[]}`, `{"threadId":"t","input":[],"additionalContext":null}`,
		`{"threadId":"t","input":[],"additionalContext":{}}`,
		`{"threadId":"t","input":[],"additionalContext":{"source":{"kind":"application","value":"context"}}}`,
	}, []string{
		`{"threadId":"t","input":[],"additionalContext":[]}`,
		`{"threadId":"t","input":[],"additionalContext":{"source":{"kind":"application"}}}`,
	}, `{"threadId":"t","input":[],"additionalContext":{"source":{"kind":"application","value":"context","future":true}}}`)
	check0172Contract[TurnSteerParams](t, compile0167Source(t, "TurnSteerParams.json"), []string{
		`{"threadId":"t","expectedTurnId":"u","input":[]}`,
		`{"threadId":"t","expectedTurnId":"u","input":[],"additionalContext":null}`,
		`{"threadId":"t","expectedTurnId":"u","input":[],"additionalContext":{}}`,
	}, []string{
		`{"threadId":"t","expectedTurnId":"u","input":[],"additionalContext":false}`,
	}, "")
}
