package codexsdk

import (
	"context"
	"testing"

	"github.com/ronhuafeng/llm-go/codexsdk/protocolv2"
)

var _ func(Accounts, context.Context, protocolv2.DismissOrganizationMessageParams) (protocolv2.DismissOrganizationMessageResponse, error) = Accounts.OrganizationMessagesDismiss

func TestCompactFeatures0180TransportObservation(t *testing.T) {
	result := map[string]any{
		"data":   []any{},
		"states": []any{[]any{"feature", "beta", true, false}, map[string]any{"name": "displayed", "stage": "stable", "enabled": false, "defaultEnabled": true, "future": true}},
		"future": true,
	}
	var response protocolv2.ExperimentalFeatureListResponse
	if err := decodeProtocolResponse(protocolv2.MethodExperimentalFeatureList, result, &response); err != nil {
		t.Fatal(err)
	}
	if response.States == nil || len(*response.States) != 2 {
		t.Fatal("compact states lost")
	}
	tuple, ok := (*response.States)[0].AsArray()
	if !ok || tuple.Item0 != "feature" || !tuple.Item2 || tuple.Item3 {
		t.Fatalf("tuple positions changed: %+v", tuple)
	}
	record, ok := (*response.States)[1].AsObject()
	if !ok || record.Name != "displayed" {
		t.Fatalf("record lost: %+v", record)
	}
	result["states"] = []any{[]any{"feature", "beta", true}}
	if err := decodeProtocolResponse(protocolv2.MethodExperimentalFeatureList, result, &response); err == nil {
		t.Fatal("transport accepted short tuple")
	}
}

func TestOrganizationDismiss0180ResponseIdentity(t *testing.T) {
	var response protocolv2.DismissOrganizationMessageResponse
	if err := decodeProtocolResponse(protocolv2.MethodAccountOrganizationMessagesDismiss, map[string]any{"future": true}, &response); err != nil {
		t.Fatal(err)
	}
	// The added method must retain the same typed request/response identity checks.
	if err := decodeProtocolResponse(protocolv2.MethodAccountOrganizationMessagesDismiss, map[string]any{}, &protocolv2.ExperimentalFeatureListResponse{}); err == nil {
		t.Fatal("transport accepted a response for a different method")
	}
}
