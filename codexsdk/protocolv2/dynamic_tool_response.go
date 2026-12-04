package protocolv2

// DynamicToolCallResponse preserves the response name used before rust-v0.174.0.
// Upstream now titles the same RPC response DynamicToolCallResult, including
// content-item, structured-content and error-message results.
type DynamicToolCallResponse = DynamicToolCallResult
