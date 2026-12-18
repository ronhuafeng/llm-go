package protocolv2

import "testing"

// Expected validity comes from the unmodified rust-v0.179.0 schemas at
// def35dcf1e9d26e96d542cbe87d9db15d088cb6b. Check the source first, then the
// public closed-record overlay and lossless round trip through native Go.
func TestDeferredImage0179SourceContract(t *testing.T) {
	check0172Contract[ThreadListInput](t, compile0169Definition(t, "ThreadItemsListResponse.json", "ThreadListInput"), []string{
		`{"type":"image","url":"ok"}`,
		`{"type":"image","fileId":"file"}`,
		`{"type":"image","url":"ok","fileId":3}`,
		`{"type":"image","imageRef":{"turnId":"u","itemId":"i","index":0}}`,
		`{"type":"image","url":"ok","imageRef":{"turnId":"u","itemId":"i","index":0}}`,
		`{"type":"image","url":"ok","imageRef":3}`,
		`{"type":"image","url":null,"fileId":false,"imageRef":{"turnId":"u","itemId":"i","index":0}}`,
	}, []string{
		`{"type":"image"}`, `{"type":"image","url":3,"fileId":false,"imageRef":3}`,
		`{"type":"image","imageRef":{"turnId":"u","itemId":"i","index":-1}}`,
		`{"type":"image","imageRef":{"turnId":"u","index":0}}`,
	}, `{"type":"image","url":"ok","future":true}`)
	check0172Contract[ThreadListItem](t, compile0169Definition(t, "ThreadItemsListResponse.json", "ThreadListItem"), []string{
		`{"id":"i","type":"imageGeneration","status":"completed","result":"ok"}`,
		`{"id":"i","type":"imageGeneration","status":"completed","imageRef":{"turnId":"u","itemId":"i","index":0}}`,
		`{"id":"i","type":"imageGeneration","status":"completed","result":"ok","imageRef":3}`,
		`{"id":"i","type":"imageGeneration","status":"completed","fileId":false,"result":null,"imageRef":{"turnId":"u","itemId":"i","index":0}}`,
		`{"id":"i","type":"userMessage","content":[{"type":"image","imageRef":{"turnId":"u","itemId":"i","index":0}}]}`,
	}, []string{
		`{"id":"i","type":"imageGeneration","status":"completed"}`,
		`{"id":"i","type":"imageGeneration","status":"completed","result":null,"imageRef":3}`,
		`{"id":"i","type":"userMessage","content":[{"type":"image","imageRef":3}]}`,
	}, `{"id":"i","type":"imageGeneration","status":"completed","result":"ok","future":true}`)
}

func TestOptionalFields0179SourceContract(t *testing.T) {
	check0172Contract[ThreadStartParams](t, compile0167Source(t, "ThreadStartParams.json"), []string{
		`{}`, `{"isolatedDynamicTools":false,"useSearchMcp":null}`,
		`{"isolatedDynamicTools":true,"useSearchMcp":false}`,
		`{"dynamicTools":[{"type":"function","name":"f","description":"d","inputSchema":{},"outputSchema":null}]}`,
		`{"dynamicTools":[{"type":"function","name":"f","description":"d","inputSchema":{},"outputSchema":{"type":"object"}}]}`,
	}, []string{`{"isolatedDynamicTools":null}`, `{"useSearchMcp":3}`}, `{"useSearchMcp":false,"future":true}`)
	check0172Contract[AccountVoiceOption](t, compile0169Definition(t, "AccountVoiceSettingsReadResponse.json", "AccountVoiceOption"), []string{
		`{"name":"Marin","voice":"marin"}`, `{"name":"Marin","voice":"marin","accent":null,"previewUrl":"url"}`,
	}, []string{`{"name":"Marin","voice":"marin","accent":3}`}, `{"name":"Marin","voice":"marin","future":true}`)
	check0172Contract[ThreadSampleTextDeltaNotification](t, compile0167Source(t, "ThreadSampleTextDeltaNotification.json"), []string{
		`{"requestId":"r","delta":"text"}`, `{"requestId":9007199254740993,"delta":""}`,
	}, []string{`{"delta":"text"}`, `{"requestId":null,"delta":"text"}`}, `{"requestId":"r","delta":"text","future":true}`)
}
