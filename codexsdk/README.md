# codexsdk

A Go SDK for driving an installed local Codex runtime through App Server.
This project is unofficial and experimental; it is not an OpenAI product.

```sh
go get github.com/ronhuafeng/llm-go@latest
```

## Runtime boundary

Install and configure the official `codex` executable before creating a client.
The SDK launches the configured command, normally
`codex app-server --listen stdio://`, and owns that child process and its stdio
connection. On Linux it also owns the command's inherited process group: graceful
shutdown first signals the command, then terminates remaining group members
and observes that its remaining members have stopped before a successful Close.
This bounded observation requires Linux `/proc` group/task visibility; unavailable
state or an expired containment bound produces a shutdown error. A caller's
CloseContext deadline can return earlier while owned cleanup continues.
`ShutdownResult.ProcessReaped` describes only the direct child;
descendants are not reaped by the SDK. Processes that deliberately detach into
another group are outside this ownership. Other platforms retain direct-child
cleanup. It does not install Codex, compile its Rust source, embed Core, or
reimplement the model/provider runtime.

`ClientOptions` supplies the working directory, command, initialization, and
application callbacks. Applications own credentials and execution policy.
Ordinary native Codex provider configuration is sufficient; the SDK does not
invent HTTP identity headers or require an llm-go proxy.

## Public API

`github.com/ronhuafeng/llm-go/codexsdk` provides client/process lifecycle,
generated typed facades, notifications, server requests, and `ThreadRunner`.
`github.com/ronhuafeng/llm-go/codexsdk/protocolv2` provides the generated App Server
v2 types and method registry.

`ThreadRunner.Start` and `Resume`, and their stream variants, compose thread
and turn operations. Direct facades expose Codex-specific operations such as
Fork. Applications provide admission decisions and server-request answers;
the SDK does not choose approval, permission, sandbox, user-input, or environment
policy for them.

Stream and result APIs preserve protocol observations and partial failure
information. In particular, final-answer absence and a present empty answer are
different facts. Do not infer a global non-empty-output requirement from an
individual live test that asks for a response.

Inbound newline-delimited JSON-RPC frames are limited to 16 MiB including the
newline delimiter.

## Turn completion and partial snapshots

At the selected Codex 0.163.0 source, [`turn/start`](https://github.com/openai/codex/blob/83086188ae0614bd882818ff1aa23f3194962012/codex-rs/app-server/src/request_processors/turn_processor.rs#L661-L734)
returns an `inProgress` Turn with empty items, including when input steers an
existing turn. `turn/steer` returns a turn ID. Normal Exact Run completion comes
from the matching `turn/completed` notification, whose status is `completed`,
`failed`, or `interrupted`; the SDK derives its final-response summary there.
A schema-valid terminal-looking `turn/start` response remains a snapshot and
does not replace that notification. Historical turns returned by thread read or
resume are not completion of new work: `ThreadRunner.Resume` resumes the thread
and then starts a new turn.

Terminal notifications may be admitted before or after response attachment;
the SDK preserves their order and partial evidence. This is not a promise of
delivery after disconnection. A caller deadline on `Stream.Wait(ctx)` returns
the current partial snapshot and the context error without canceling the shared
run; another wait can still observe a later matching terminal. Inspecting
`Run.Turn.Status` or an available `Stream.Result()` alone does not establish
successful completion. No inline-terminal fallback is provided.

## Rejected server requests and tool observations

For a valid JSON-RPC request envelope, the generated method registry determines
whether its method is an available server-to-client request. Unknown methods,
client-to-server methods, and notification methods used as requests receive
`-32601` (method not found). A known server request with invalid typed parameters
receives `-32602` (invalid params), following the
[JSON-RPC error categories](https://www.jsonrpc.org/specification#error_object).
Neither reaches `ServerRequestHandler`. Unvalidated payload IDs are not used to
guess a run, and rejection alone does not fail the client or an otherwise valid
turn. Failure to write the rejection is a client-global transport failure.
After successful decoding, application-handler failures retain their existing
typed, correlated Exact Run failure semantics.

In Codex 0.163.0, a failed dynamic-tool RPC can become a failed tool result while
the model continues and the overall turn completes. These are compatible facts,
not an automatic false success. Applications can observe emitted tool results
through `ClientOptions.ServerNotificationHandler`: use `AsItemCompleted()` and
then `Params.Item.AsDynamicToolCall()`, inspecting `Status`, optional `Success`,
and `ContentItems`. Exact Runs also retain typed observations in
`Run.Notifications` and terminal items in `Run.Turn.Items`.

These are tool-result observations, not a rejected-request audit hook. There is
no dedicated protocol-rejection callback; raw subscriptions cover notifications,
not server requests. Upstream may translate an RPC error into a generic tool
failure before it reaches Core, so neither these notifications nor saved session
files guarantee the original SDK rejection code or decode reason. Applications
own whether observed tool failure is acceptable for their task. See the selected
[dynamic-tool error handling](https://github.com/openai/codex/blob/83086188ae0614bd882818ff1aa23f3194962012/codex-rs/app-server/src/dynamic_tools.rs#L18-L57).

## Startup and shutdown deadlines

Use `NewContext(ctx, options)` to bound validation, child launch and initialize
with the caller's context. Caller-owned option memory is copied synchronously
before that work; this preserves environment/input ownership even when a deadline
returns before validation finishes. A context canceled before construction prevents
launch. Initialization/transport failures keep their cause; an incomplete
construction at its deadline returns the context error, with owned cleanup
continuing independently. Canceling the startup context after successful
construction does not close the client. `New(options)` uses a 15-second deadline
for launch/initialize, rather than starting its timeout only after launch.

`CloseContext(ctx)` closes the whole client's admission and returns
`(ShutdownResult, error)` within the caller's wait. `ProcessReaped` separately
reports owned-process cleanup; `CallbackWorkPending` counts admitted work still
executing or queued. `Cause` is the first client failure, or `ErrClientClosed`
when normal closure settled pending work. A nil error proves process cleanup
and all admitted callback work completed. `ShutdownError` uses a fixed safe error
string and retains deadline, first-cause and `ErrCallbackWorkPending` identities
through `errors.Is`. Applications own disclosure of unwrapped errors.

Normal shutdown publishes partial facts and settles pending RPC/Exact Run
observers before joining callbacks. It cancels server-request callbacks promptly
and lets accepted notification callbacks drain for up to two seconds. A caller
shutdown deadline or expiry of that grace cancels the client notification context
and discards queued work explicitly under the close/failure cause. Process cleanup
runs independently of callback joins and `writeMu`: once launch has completed,
it waits at most two seconds for callback grace, then closes transport, terminates
and reaps the child, escalating to kill after a further two seconds. Context
cancellation uses this same cleanup path, allowing an executable launcher to
forward Interrupt and join its native child before escalation. OS launch itself
is not preemptible; a canceled launch is killed/reaped when `os/exec`
returns. Caller return remains bounded while that owned cleanup proceeds.

A Go callback ignoring cancellation cannot be killed. It stays reported as
pending, and its retained notification remains charged until it returns. Queued
reservations are released on discard. Canceled cooperative callbacks get the
remaining grace to finish publishing delivery facts and releasing reservations;
pending work is decremented only after that cleanup. Readable Exact Run histories keep their
ordinary retention ownership. Late callbacks, EOF or terminal delivery cannot
replace the first close/failure cause or create a successful run. EOF during
teardown waits for the publisher's partial-evidence snapshot rather than racing
another terminal snapshot. Callback delivery failure during normal closure is
also reported explicitly by the shutdown API.

`Close()` uses a five-second caller deadline and joins normal cooperative work.
This replaces its prior potentially infinite callback join; callers needing
cleanup observations or another wait should use `CloseContext`. Concurrent close
calls share one cleanup and cannot reopen admission. A second call can observe
completed process cleanup while an uncooperative callback still remains pending.

`Stream.Wait(ctx)` and `Stream.Next(ctx)` remain caller-local observations:
canceling their contexts does not cancel the shared run or client. `Stream.Close`
interrupts the shared run; client close stops the entire client. Terminal
success still waits for all preceding admitted raw/typed callback delivery.
No request is retried or resubmitted by these APIs, and server-request decisions
remain application-owned.

## Child process environment

`ClientOptions.Env` follows Go's process environment contract. A nil slice
preserves ordinary parent inheritance, including `os/exec` working-directory
handling. A non-nil slice completely replaces the child environment; an empty
slice requests no application environment. Each entry is `KEY=value`, where
`KEY=` means present-empty. Omit a key from a replacement to remove it from the
child. Keys and values are not trimmed; values may contain `=`.

Duplicate keys use the last supplied value, matching `os/exec`. Matching is
case-sensitive on Unix and case-insensitive on Windows, including Windows
hidden drive-directory entries. Platform-required entries such as Windows
`SYSTEMROOT` may still be supplied by `os/exec`. Executable-name lookup uses the
parent's environment, as in Go; use an absolute `Command[0]` when selecting an
executable independently of the parent `PATH`.

The SDK validates and copies entries before launch. Missing separators, empty
ordinary keys and NUL bytes return `ErrInvalidEnvironment` without including
entry names or values. Caller slices must not be mutated concurrently with
construction; mutation after construction does not change client options.
To override inherited values, build a replacement from `os.Environ()` and append
the overrides. To remove inherited values, filter those keys from that copy.
The SDK never calls `os.Setenv` or `os.Unsetenv` for a child.

For isolated concurrent clients, provide distinct `CODEX_HOME` and credential
entries in each client's replacement. Credentials and all other process
configuration remain application-owned. Environment values are passed only
through the process environment, without argv additions or environment dumps in
SDK diagnostics. This changes neither initialization nor runtime identity
inference. The [compiled example](example_test.go) shows explicit replacement;
controlled process fixtures prove isolation without provider requests.

## Required raw notifications

Set `ClientOptions.RawNotifications` to a `RawNotificationSubscription` with
explicit `Methods` and a `Handler`. Generated server notification methods are
supported. Unknown notifications remain ignored when unsubscribed; unsupported
required methods, duplicate method entries, and missing handlers fail `New`
before launching the child.

`rawResponseItem/completed` is upstream internal-only at the selected baseline:
it has a standalone payload schema but is absent from the public notification
union. Subscribe using `RawResponseItemCompletedExtension` and explicitly set
`EnableRawResponseItemExtension: true`. This SDK extension validates the entire
payload against the checked-in standalone schema, without changing generated
protocol declarations or their provenance. Schema regeneration updates that
validation input; it must continue to compile and satisfy the extension tests.
This does not establish an official runtime emission guarantee. Applications
request raw emission through the existing `ThreadStartParams.ExperimentalRawEvents`
and experimental initialization settings when supported by their runtime.

```go
options.RawNotifications = &codexsdk.RawNotificationSubscription{
    Methods: []string{codexsdk.RawResponseItemCompletedExtension},
    EnableRawResponseItemExtension: true,
    Handler: func(ctx context.Context, event codexsdk.RawNotification) error {
        // Inspect event.Envelope privately; return an error to reject delivery.
        return nil
    },
}
```

`RawNotification.Envelope` retains JSON values, unknown fields, exact number
tokens, and omitted/null distinctions. `Method`, `ThreadID`, and `TurnID` expose
wire correlation. Raw and typed callbacks share the existing finite notification
queue (64 entries by default, configurable with `NotificationQueueCapacity`),
consume events in transport order, and run raw before typed for the same frame.
A duplicate emitted frame is a separate observation and is delivered once;
the SDK does not infer item deduplication from payload equality. Attachment and
replay do not dispatch a frame again. Observation is client-scoped: late frames
retain their wire identity without rewriting an already completed run snapshot.
Raw items go to the callback, without a
second raw history in `ThreadRunResult`.

Exact Run successful terminal completion waits for preceding admitted callback
work, including raw observation even if only raw-item methods were subscribed.
Direct typed facade responses can arrive before asynchronous callbacks complete;
their notifications do not require an Exact Run attachment or client closure.
Notification callbacks may synchronously call typed facades such as `Threads.Read`
on the same client. The transport reader keeps routing responses while ordered
callback delivery owns the terminal fence. Start/Resume stream construction does
not join callbacks; `Wait` and completed Run results still do. Once a matching
terminal is admitted, later frames remain client-scoped observations without
rewriting that run's terminal snapshot.
Exact Run evidence must match its turn and any present thread identity; a
conflicting frame remains a client-scoped observation without changing that run.
`Close` joins admitted callback work within the finite shutdown grace described
below. Callbacks should return promptly and avoid synchronous close on their own
client.
Invalid required payloads fail the client with `ErrRawNotificationDecode`;
callback error/panic uses `ErrRawNotificationDelivery` and `ErrHandlerFailed`;
queue saturation uses `ErrNotificationBackpressure`. Pending work receives the
first failure and Exact Run preserves available partial typed observations.
Raw callback errors retain cause identity for `errors.Is`/`errors.As`, while
their error strings and panic diagnostics omit private callback/payload values.
Applications control any disclosure of the delivered envelope or unwrapped cause.

A required subscription ensures SDK delivery or explicit failure for admitted
frames. A server that never emits an expected raw item is an application
acceptance decision; a clean SDK terminal alone does not prove that observation.
These fixture-tested delivery semantics do not expand the existing live scenarios.

## Notification retention

Every client has a finite `ClientOptions.NotificationRetention` budget with
`MaxCount` and `MaxBytes`. Zero selects `DefaultNotificationRetentionCount`
(65,536 representation slots) and `DefaultNotificationRetentionBytes` (64 MiB)
independently; negative limits fail before launch. Neither limit can be disabled.
Applications expecting larger histories must explicitly choose larger finite
limits. This is a compatibility change from unbounded Exact Run histories and
attachment buffers; ordinary history/cursor/result semantics stay intact.

The count covers retained representations, not just emitted frames. Byte charges
include Go value headers, pointed-to values, strings, slice capacity, and
conservative map/ownership overhead; shared backing storage is charged again.
They are deterministic admission charges, not measured heap size or JSON wire
length. The SDK reserves before storing evidence, using these owners:

| Owner | Representation slots and release |
| --- | --- |
| Callback queue, including executing callback | One typed slot and one raw slot when both exist; released after dispatch/discard. |
| Exact Run history | Three slots per typed observation, reserving the cloned history plus usage/terminal/error projections; retained with the run. |
| Pending turn / replay | Four slots for params and future history/projections; transferred to the run during replay without further allocation of budget. |
| Pending thread | Three slots including future history; transferred at attachment. |
| Decode diagnostics | One slot per retained reference, transferred to the matching run or released at failure. |
| Armed attachment identities | One slot per distinct thread/turn identity; released at attachment or client failure/closure. |

Conservative reservations remain charged after transfer even if fewer copies
are needed. All clients' concurrent runs share their own client budget; separate
clients have independent budgets. Buffer cleanup clears payload references and
releases its ownership. Completed/canceled `Stream` histories remain readable,
so they stay charged until the run and its cursors become unreachable; Go cleanup
then releases their reservations. Cleanup timing is controlled by Go, and delayed
collection can conservatively exhaust a budget. `Next` does not evict history;
its current value references that immutable SDK history. Returned results and
notification snapshots are copied and application-owned. Retaining arbitrarily
many application snapshots is outside this SDK budget.

Exhaustion fails the client with the fixed, payload-free
`ErrNotificationRetention`, settles pending RPCs and Exact Run observers, and
preserves admitted partial evidence. A later terminal cannot replace that cause.
No required event is silently evicted to permit success. This differs from
`ErrNotificationBackpressure`, which reports a full callback channel even when
retention budget remains. A missing/slow callback, direct typed facades, raw
subscriptions, late/duplicate events, and attachment races cannot bypass these
limits. The existing 16 MiB ingress-frame bound limits transient decoding;
retention limits constrain cumulative stored observations. This adds no durable
recorder and changes no application acceptance or server-request authority.

## Latest-only compatibility and evidence

The SDK targets the one recorded latest official stable Codex protocol. New
SDK releases may change Go signatures or remove historical shims as upstream
evolves. Pin an earlier module version if you need its historical contract.

`Threads.ItemsList`, `ItemsRead`, and `TurnsList` now return the full current
source-defined history view (including `ThreadListEntry`, `ThreadListItem` and
`ThreadListTurn`). The former `Extended` variants and legacy inline-only
response types are removed. Set `DeferImages` with
`ClientCapabilities.ExperimentalAPI` to defer eligible image data; use
`Threads.ImagesRead` to retrieve a reference. An
opaque `ItemsRevision` alone does not establish that pages can be reused across
resume; follow the server's before/read/resume/after revision checks.

`Accounts.RateLimitsRead` can now select a loaded thread by `ThreadID`.
Without it, the result is for the default provider, not necessarily that
thread. `SpendControlLimitSnapshot.Unit` distinguishes `usd` from `credit`;
an omitted unit is the older credits representation. `Accounts.VoiceSettingsRead` uses the current optional nullable params
signature; call it with no params or with the spoken-language preference.
The historical `VoiceSettingsReadWithParams` duplicate is removed.

At the `rust-v0.174.0` baseline, dynamic-tool replies use
`DynamicToolCallResult`; migrate the removed historical `DynamicToolCallResponse`
alias to that name. `ContentItems` / `Success` struct literals still work. Alternatively,
set `StructuredContent` to a `*JSONValue` (including `JSONNull()` for an explicit
null), or set `ErrorMessage` to a `*string` with `Success: false`. Exactly one
of these three result fields must be present; nil `ContentItems` means absent,
while a non-nil empty slice sends `[]`. `SupportedResultFormat` on tool-call
params indicates when the runtime supports structured results.

`ThreadGuardianReviewParams.ToolCall` is now a required `ResponseItem`:
provide the plaintext function/custom tool call to assess. Optional nullable
`RootEvidence` supplies parent messages through the `GuardianRootEvidenceMessage`
user/assistant variants. The SDK only forwards this evidence; the application
owns the review request and decision. `UsedRootEvidence` on the response records
whether Codex used it.

`ThreadRealtimeStartParams.Voice` is removed. Use `Accounts.VoiceSettingsRead`
and `VoiceSettingsWrite` for account voice settings. Other additions include
nullable `ConnectorID` on MCP status listing, `DurationMS` on MCP startup
notifications, `SavedSideChatIDs` on thread deletion, `AdditionalContextLimit`
on MCP hook handlers, wellbeing results with typed double scores, and image
metadata maps. These changes do not expand the live scenario guarantee.

At the `rust-v0.173.0` baseline, `ThreadGuardianReviewResponse.Assessment`
becomes a required `ThreadGuardianAssessment` value. Replace nullable-pointer
construction and reads with direct struct access; missing or null assessments
are rejected. `Config.ClientSearchProvider` and `WebSearchProvider` are removed
with upstream. `Config` still preserves undeclared configuration entries in
`DynamicProperties`, without assigning them the removed provider semantics.

Hook command and MCP-tool handlers gain optional nullable `OnFailure` with
`ConfiguredHookFailurePolicyContinue` / `ConfiguredHookFailurePolicyBlock`.
`FsGetMetadataResponse.SizeBytes` is `*Nullable[uint64]`: nil preserves older
servers' omission, null describes non-files, and a value carries the file size.
`GatewayOAuthLoginParams.Target` accepts `NewGatewayOAuthTargetConfigServer()`
inside `Value(...)` for the dedicated startup-OAuth connection. The standalone
startup-OAuth notification schema is not part of the public notification union.
These additions do not expand the live scenario guarantee.

For turn Start and Steer, omitted or null `AdditionalContext` keeps the current
context set; a map replaces it and an empty map clears it. The existing nullable
map representation preserves each of these wire choices.

At the `rust-v0.172.0` baseline, realtime history replaces
`ThreadRealtimeItemSessionEndInputSaved` with `ThreadRealtimeItemSessionInputSaved`.
Use `NewThreadRealtimeItemSessionInputSaved` / `AsSessionInputSaved` and supply
`Reason: ThreadRealtimeSessionInputReasonChunk` or
`ThreadRealtimeSessionInputReasonSessionEnd`. The former wire discriminator
`sessionEndInputSaved` is replaced by `sessionInputSaved`; the new `reason` field
is required. The existing opaque JSONValue representation for realtime lifecycle
notification items remains unchanged.

At the `rust-v0.169.0` baseline,
`FunctionCallOutputContentItemInputAudio.AudioURL` becomes `*protocolv2.JSONValue`,
alongside a new `FileID` field of the same type. Construct a URL with
`url := protocolv2.JSONString("data:audio/...")` and set `AudioURL: &url`.
At least one field must be a
string; the other branch's field may retain any JSON value. Decoding and encoding
preserve that value, including explicit null.

Facades with optional nullable parameters accept zero or one
`*protocolv2.Nullable[T]` argument. For example,
`client.Accounts().GatewayOAuthLogin(ctx)` preserves omission;
`client.Accounts().GatewayOAuthLogin(ctx, protocolv2.Null[protocolv2.GatewayOAuthLoginParams]())`
sends explicit null; and
`client.Accounts().GatewayOAuthLogin(ctx, protocolv2.Value(protocolv2.GatewayOAuthLoginParams{}))`
sends an object. The same rule applies to gateway OAuth reads, account usage and
rate-limit reads, and remote-control enable/disable. Existing calls without
parameters still compile. Code storing one of these methods in an explicitly
typed function variable must include its new variadic parameter type.

At the `rust-v0.167.0` protocol baseline, upstream removes detached review
delivery and the generated `ReviewDeliveryDetached` constant. To review on a
separate thread, create that thread first and pass its ID to `Reviews.Start`;
omit `Delivery`, pass null, or use `Value(ReviewDeliveryInline)`. The SDK rejects
the removed `"detached"` wire value on both encoding and decoding.

The same baseline changes `UserInputAudio.URL` and
`ContentItemInputAudio.AudioURL` from `string` to `*protocolv2.JSONValue`;
both audio payloads also gain `FileID`. To construct URL input:

```go
url := protocolv2.JSONString("...")
input := protocolv2.NewUserInputAudio(protocolv2.UserInputAudio{URL: &url})
content := protocolv2.NewContentItemInputAudio(protocolv2.ContentItemInputAudio{AudioURL: &url})
```

For file input, set `FileID` to a pointer to `protocolv2.JSONString("...")`
stored in a variable instead. On reads, nil means absent; check `AsString()`
before treating a present value as text. Encoding and decoding require at least
one string URL or file-ID branch. The other field can be null or another JSON
kind when that branch matches and is preserved. This representation follows
the upstream open `anyOf`; it does not expand the live scenario guarantee.

`AccountSessionsSwitchResponse` is an open `anyOf`: a response can contain
sessions, browser-login fields (`auth_url` and `login_id`), or both. The generated
union validates each complete alternative and preserves fields left open by a
matching alternative, including mixed types in the other branch. Typed accessors
expose the selected matching branch; encoding retains the full accepted value.

At the `rust-v0.164.0` protocol baseline, `ThreadItemImageGeneration` accepts
either a string `result` or a string `fileId`. Each alternative leaves the other
field open, so `Result` is now `*protocolv2.JSONValue` instead of `string`, and
`FileID` uses the same representation. To construct a result, use
`result := protocolv2.JSONString("...")` and set `Result: &result`. To read it,
check for nil and call `Result.AsString()`; nil means absent, while a present
value can have another JSON kind when the `fileId` branch matches. Encoding and
decoding require at least one string branch and preserve both fields, including
null and mixed types. Optional `InputImages` records the local inputs observed
for that image-generation request. This public type migration follows the
source schema and does not expand the live scenario guarantee.

At the `rust-v0.171.0` protocol baseline, `AgentMessageDisplay` becomes a
`mode` union. Replace the former `Action`, `BlockType`, `CheckTrustedContacts`,
and `CyberTrustedAccess` fields with `NewAgentMessageDisplayShow`,
`NewAgentMessageDisplayHide`, or `NewAgentMessageDisplayBlock`, and use
`AsShow`, `AsHide`, or `AsBlock` on reads. Every alternative requires
`Version: 1`; encoding and decoding reject other versions. For example:

```go
display := protocolv2.NewAgentMessageDisplayShow(protocolv2.AgentMessageDisplayShow{
    Version: 1,
    TrustedContacts: protocolv2.TrustedContactsSkip,
})
```

The same source removes `Project.Position`; consume the server's project order
and use `Projects.Move` with `BeforeProjectID` to reorder projects. It also
removes the `currentTime/read` server request, its generated types/constants and
the `CurrentTimeResponse` helper. Remove that case from application handlers;
an incoming removed method receives the normal method-not-found response.
New facades include `Threads.SearchStream`, `SearchCancel`, `SearchStreamCancel`,
`RealtimeList`, and `ModelProviders.DefaultSet`. Search partial notifications
carry the initiating request ID; the final search response owns the final page.
These additions do not expand the live scenario guarantee.

At the `rust-v0.180.0` baseline, `ExperimentalFeatures.List` accepts `Compact`
and a unique `Names` filter. A compact response uses `States`; inspect each
`ExperimentalFeatureState` with `AsArray` or `AsObject`. The array alternative
is `ExperimentalFeatureStateArray`, with `Item0` (name), `Item1` (stage), `Item2`
(enabled), and `Item3` (default enabled), in wire order. Tuple decoding rejects
wrong lengths and invalid positions; encoding rejects an invalid stage. Duplicate
names are rejected on encoding and decoding.

`Accounts.OrganizationMessagesDismiss` takes explicit message and scope IDs;
workspace messages may include `Gateway` delivery state. Optional message
`FileEnvironment` describes the originating computer's paths and grants no file
access. Optional tool-output `Kind` classifies display and grants no authority.
`FeedbackUploadParams.ModelRequestShare` is experimental and requires the
existing `ClientCapabilities.ExperimentalAPI` opt-in; omit it for existing
stable feedback calls. `ConfigReadParams.ExcludeOrigins` and telemetry
`OtelRequirements.ResourceAttributes` retain omission versus null.

The generated surface follows the selected source in
[`baseline_metadata.json`](internal/protocolschema/appserver/v2/baseline_metadata.json).
Live verification resolves the official latest Codex CLI once per execution and
records its exact observed version separately from that schema source.

Generated API availability and live runtime coverage are different. Our live
guarantee is the behavior exercised and asserted by active integration
scenarios; untested combinations are not implied by the presence of a method.
No separate capability registry is maintained. Protocol-generation manifests
and coverage data remain generator inputs/projections, not a live guarantee set.

`GeneratedBaseline` and `Client.Provenance()` preserve source and runtime facts.
Initialization identity does not establish whole-surface compatibility;
`RuntimeCompatibilityUnknown` must not be turned into a positive verdict just
because a version matches or one scenario passes.

## Verification

Run owner-local deterministic checks with:

```sh
go vet ./codexsdk/...
go test -race ./codexsdk/...
```

The accepted real-runtime suite uses two integration stories rather than one
test per RPC. The composed structured call covers ordinary Start. The direct
thread story continues through persistent Start, Resume, Fork, and new work on
the fork. It does not test conversational recall or other Core-owned history
semantics.

See [`Live Codex integration`](../docs/live-codex.md) for the canonical test
environment, scenario assertions, and implementation status. Scenario retirement
must be explicit in the PR and changelog/release notes.

[`example_test.go`](example_test.go) is the compile-checked client setup example.
Use [`llmcaller/codex`](../llmcaller/codex) for provider-neutral typed results.
Protocol evolution is in [`protocol-sync.md`](../docs/protocol-sync.md);
acceptance is in [`verify.md`](../docs/verify.md); platform scope and reporting
are in [`SUPPORT.md`](../SUPPORT.md).
