# Payment Gateway Architecture Design v4

> Design spec, v4. Supersedes v1–v3 of the payment-channel refactor spec; three review passes are folded in: a channel-module architecture review (Part II), a whole-flow review of the payment/routing/webhook chain (Parts I–II), and a platform-level review centered on PaymentIntent (Part I, Architecture Principles, Platform Evolution).
>
> Code scope: `internal/biz/channel/*`, `internal/biz/channel_admin.go`, `internal/biz/routing_admin.go`, `internal/biz/payment.go`, `internal/biz/auth.go` (audit call sites), `internal/data/model/*`, `api/payment/v1/*.proto`, `internal/service/*`, `frontend/src/pages/Channels.tsx` + `RoutingRules.tsx` + `Transactions.tsx`, `frontend/src/api/client.ts`, `frontend/src/i18n.ts`.

## Context

This project is a **payment gateway**, not (yet) a payment platform: it accepts a payment through exactly one channel per intent, records the movement, and notifies the merchant. The domain core is the **PaymentIntent** and its lifecycle; payment channels, routing, adapters, and the console are infrastructure serving that core.

The work specified here started from the console's channel page — one raw JSON textarea serving seven channel kinds' wildly different credential shapes, free-text region/currency lists, no edit/delete/enable, no delete protection — and successive reviews widened the lens: the whole-flow pass found enforcement gaps behind the UI (capabilities never re-checked at authorize time, sandbox/live channels mixable in one failover chain, zero-value clobbering on update), and the platform pass found that the domain core itself has the weakest guarantees in the system (no single authority for legal state transitions — with a live webhook-path hole that can flip a refunded intent back to captured — and no capture of audit or per-attempt history, the one class of gap that can never be backfilled).

v4 therefore has two parts of equal standing: **Part I** hardens the domain core (unified state transitions, PaymentAttempt, audit, webhook event identity); **Part II** rebuilds channel management (metadata-driven schema, validation, credential lifecycle, routing guards, console). A closing **Platform Evolution** chapter is the architecture roadmap — design commitments about *how* future capabilities will attach, explicitly not authorization to build them now.

## Scope of this version

**Current Scope (this version implements):** everything in Parts I and II, the Consequences section, and nothing else.

**Platform Evolution (design only):** everything in the final chapter. Items there describe extension points, evolution paths, and trigger conditions. *A capability appearing in that chapter is not a commitment to implement it — the chapter exists precisely so that "the design doc mentions it" never becomes an argument for building it early.* Implementation of any roadmap item requires its trigger condition to be met and its own spec.

---

## Part I — Domain core: the PaymentIntent lifecycle

### 1. Domain model and boundaries

The chain today, with each object's single responsibility:

```text
Merchant/Store  — who is being paid; scoping for keys, channels, rules
PaymentIntent   — THE domain core: one checkout, one lifecycle, business-state authority
PaymentAttempt  — (new, §3) one row per channel candidate tried for an intent
RoutingRule     — declarative match (region × method × cross-border) → ordered channel chain
PayChannel      — one configured PSP/wallet/crypto account: credentials + account capabilities
Adapter         — stateless protocol translator for one channel kind; owns no state (§2)
Webhook (in)    — the channel's async voice, normalized to WebhookEvent (§5)
EventBus (out)  — merchant notification; durable log + cursor, deliberately fail-open
Ledger          — append-only journal of money movements (journal today; see Platform Evolution)
```

Boundary review findings, settled here:

- **The God-object risk is `PaymentUseCase`, not `PayChannel`.** `PayChannel`'s fields (credentials, capabilities, weight, enabled) are all *configuration of one thing*; runtime state (breaker) already lives in Redis, surfaced only as a read-model projection (§17). No split. `PaymentUseCase`, by contrast, accretes every lifecycle feature by default; the mitigation now is the transition table (§2) as a shared spine, and the split plan (settlement/dispute as sibling use-cases) is recorded in Platform Evolution — not executed early.
- **Config state vs. runtime state:** configuration is what an admin writes (channel rows, rules); runtime is what the system observes (breaker state, latency, success rates). Runtime state never persists on config rows — it lives in Redis (breaker), in `pay_payment_attempts` (§3, observed facts), or in read-model projections (`breaker_state`, §17).

### 2. Unified state transitions

**Problem (found live in the code):** legal status transitions are currently enforced by scattered inline checks across four write paths — `ConfirmPaymentIntent`, `CapturePaymentIntent`, `CancelPaymentIntent`/`RefundPayment`, and `ApplyWebhookEvent`. They already disagree: the webhook path's `payment.captured` handler checks only `status != captured`, so a late or replayed capture webhook flips a **canceled, refunded, or failed** intent back to `captured` — a refunded order resurrected as collected money.

**Design:** one authoritative transition table plus one mutation helper; every status write goes through it.

```go
// internal/biz/lifecycle.go (new)

// paymentTransitions is the single authority on legal PaymentIntent status
// transitions. Terminal states (failed, canceled, expired, refunded) have no
// exits. refund_pending is reserved for async refund flows (currently
// unreachable — refund state lives on PayRefund) and gains transitions when
// first used.
var paymentTransitions = map[string][]string{
    model.PaymentStatusCreated:           {model.PaymentStatusPending, model.PaymentStatusCanceled, model.PaymentStatusExpired},
    model.PaymentStatusPending:           {model.PaymentStatusAuthorized, model.PaymentStatusCaptured, model.PaymentStatusFailed, model.PaymentStatusCanceled},
    model.PaymentStatusAuthorized:        {model.PaymentStatusCaptured, model.PaymentStatusCanceled, model.PaymentStatusFailed},
    model.PaymentStatusCaptured:          {model.PaymentStatusSettled, model.PaymentStatusPartiallyRefunded, model.PaymentStatusRefunded},
    model.PaymentStatusSettled:           {model.PaymentStatusPartiallyRefunded, model.PaymentStatusRefunded},
    model.PaymentStatusPartiallyRefunded: {model.PaymentStatusPartiallyRefunded, model.PaymentStatusRefunded},
}

func CanTransition(from, to string) bool
```

Rules:

- **Synchronous paths** (Confirm/Capture/Cancel/Refund): an illegal transition returns `ErrPaymentStateInvalid` to the caller, as today — but decided by the table, not by each path's own `switch`.
- **Webhook path** (`ApplyWebhookEvent`): an illegal transition is **logged and dropped**, never an error — late and replayed deliveries are normal channel behavior, and the correct response to "capture event for a refunded intent" is to ignore it, which this design makes automatic. This closes the canceled/refunded→captured hole.
- **Adapters never own state.** An adapter returns an outcome (`channel.Status*` strings); it has no reference to the intent and no way to write one. This is already true in the code and is now a stated invariant (Architecture Principles #3). The mapping from adapter outcome to intent status — today duplicated as three inline switches in Confirm, Capture, and ApplyWebhookEvent — collapses into one function beside the table:

```go
// IntentStatusFromChannel maps an adapter outcome to the intent status it
// implies. The transition table then decides whether that status is legal
// from the intent's current state.
func IntentStatusFromChannel(channelStatus string) string
```

- The existing atomic claim in Confirm (`UPDATE ... WHERE status = 'created'` → `pending`) is itself a guarded transition and stays; it is the concurrency-safe form of `created → pending`.

Deliberately **not** in scope: an FSM framework, transition hooks/callbacks, a workflow engine. Eleven states and one table are the entire requirement; see Rejected.

### 3. PaymentAttempt — a first-class domain object

**Why it exists:** between "an intent was confirmed" and "this channel answered" lies the routing plane — which rule matched, which candidates were considered in what order, which were skipped and why, how long the chosen channel took. Today none of that is recorded anywhere (only the final `channel_id` survives). PaymentAttempt is **the bridge between PaymentIntent and Routing**: the only record where the routing decision and the channel's verdict are visible together, per payment.

It is not a retry log. It is simultaneously:

- **Routing decision trace** — which rule, which order, why each skip happened; makes "no eligible channel could authorize this payment" diagnosable.
- **Channel quality history** — per-channel success rate, decline rate, latency: the data source for the observability roadmap (D08) and the *precondition* for future least-latency/least-cost routing (a strategy cannot order by latency it never measured).
- **Evidence** — for future dispute handling and merchant support ("your payment failed because…").

```go
// internal/data/model/payment_attempt.go (new)
type PayPaymentAttempt struct {
    ID              uint      `gorm:"primaryKey;autoIncrement"`
    CreatedAt       time.Time `gorm:"autoCreateTime"`
    PaymentIntentID string    `gorm:"type:varchar(40);not null;index"`
    MerchantID      string    `gorm:"type:varchar(40);index"`
    ChannelID       string    `gorm:"type:varchar(40);index"`
    RoutingRuleID   string    `gorm:"type:varchar(40)"` // the rule whose chain produced this candidate
    Seq             int       // position in the ordered candidate list, 1-based
    Outcome         string    // authorized|captured|pending|declined|transport_error|
                              // skipped_breaker|skipped_disabled|skipped_capability|skipped_config
    FailureReason   string    `gorm:"type:varchar(256)"`
    LatencyMs       int64     // adapter call duration; 0 for skips
}
```

Recording rules:

- One row per **candidate considered** in the Confirm loop — including skips (`skipped_*`), which cost one insert and are exactly what makes failures explainable. Chains are short; volume is bounded by chain length per confirm.
- Writes are best-effort relative to the payment (a failed attempt-insert logs a warning, never fails the payment) but are written *before* moving to the next candidate, so a crash mid-chain still leaves the trail.
- Read surface, current scope: `GET /v1/payment-intents/{id}/attempts` (admin, proto-first like everything else) + an attempts list in the console's transaction detail modal. Aggregation (success-rate dashboards, latency percentiles) is Platform Evolution — the point now is that the data exists.

### 4. Management-plane audit: wire the existing mechanism

`PayAdminAuditLog` (table), its AutoMigrate registration, and `AuthUseCase.WriteAudit` all exist — and `WriteAudit` has **zero call sites**. For a payment system, "who changed the production channel's credentials and when" must have an answer; today it does not.

Current scope: call `WriteAudit` from **every management-plane mutation** — channel create/update/delete/enable-toggle, routing rule create/update/delete, merchant/store mutations, API-key and admin-key issuance/revocation. Conventions:

- `Principal` from the admin auth context (already resolved by `AdminAuth` middleware).
- `Action`/`EntityType`/`EntityID` per mutation; `Metadata` carries a compact summary of what changed.
- **Credential changes record key names only, never values** — same rule as `configuredCredentialKeys` (§13); together with `credentials_updated_at` this gives rotation auditability with zero secret exposure.
- Audit writes are non-fatal (log-warn on failure), matching `WriteAudit`'s existing behavior — an audit outage must not block payments operations, and the gap itself is visible in logs.

An audit *read* API/console page is deliberately deferred (Platform Evolution) — capture is the time-critical half; querying a table that exists is cheap to add later.

### 5. Inbound webhook event identity

`channel.WebhookEvent` — the normalized shape every adapter's `ParseWebhookEvent` produces — gains two fields **now**, while all seven implementations live in this repo:

```go
type WebhookEvent struct {
    EventID          string    // provider's own event id (Stripe evt_...); "" if the provider has none
    OccurredAt       time.Time // provider-reported event time; zero if unknown
    Type             string
    ChannelReference string
    Status           string
    SettlementAmount Money
    FailureReason    string
}
```

Rationale: event *identity* is a contract property; retrofitting it after external adapters exist means touching every implementation. The consumers of identity — an inbound event store, dedup, replay — are Platform Evolution; the contract must not wait for them. Stripe fills `EventID` from `event.ID`; mocks echo an id from the payload or generate one. `ApplyWebhookEvent` ignores the new fields for now beyond logging.

---

## Part II — Channel management (infrastructure plane)

### 6. Adapter domain model: interface composition, metadata on the adapter

Metadata is **not** extracted into a parallel `ProviderDefinition` registry. The credential keys an adapter declares are consumed by that same adapter's code (`cfg.Credentials["secret_key"]`); they change for the same reason the adapter changes, so they belong in the same module. A second registry would create a register-adapter-but-forget-definition drift mode — the same two-sources-of-truth failure this design exists to remove.

Separation of concerns is expressed with interface composition instead (zero extra registration):

```go
// Descriptor is the static, side-effect-free description of a channel kind.
type Descriptor interface {
    Kind() string
    Metadata() Metadata
}

// Operations are the runtime payment calls against a configured account.
// Operations return outcomes; they never see or write PaymentIntent state (§2).
type Operations interface {
    Authorize(ctx context.Context, cfg Config, req AuthorizeRequest) (*AuthorizeResult, error)
    Capture(ctx context.Context, cfg Config, req CaptureRequest) (*CaptureResult, error)
    Void(ctx context.Context, cfg Config, req VoidRequest) (*VoidResult, error)
    Refund(ctx context.Context, cfg Config, req RefundRequest) (*RefundResult, error)
    QueryStatus(ctx context.Context, cfg Config, channelReference string) (*StatusResult, error)
    VerifyWebhook(cfg Config, r *http.Request, body []byte) error
    ParseWebhookEvent(body []byte) (*WebhookEvent, error)
}

type Adapter interface {
    Descriptor
    Operations
}
```

`Capabilities(cfg Config) Capabilities` is removed from the interface: it was already static in every implementation, and its role is replaced by `Metadata().MaxCapabilities` (§8). `ListChannelKinds` depends only on `Descriptor`.

`Registry` gains `Metadata(kind string) (Metadata, bool)` and `All() []Metadata` (sorted by kind for stable output), mirroring the existing `Get`.

**Optional interface, deferred:** `CredentialVerifier { VerifyCredentials(ctx, cfg) error }` — a live "test connection" call, discovered by type assertion so it never fattens the required interface. Documented for placement; not implemented in this increment (only Stripe could implement it truthfully).

### 7. `Metadata` and `CredentialField`

```go
type FieldType string // "text" | "password" | "textarea" | "select" | "number" | "url"

type CredentialField struct {
    Key         string
    Label       string   // English fallback only — console i18n overrides by (kind, key), see §18
    Type        FieldType
    Placeholder string   // short in-input format hint
    Example     string   // full sample value, shown in help text
    Description string   // English fallback, same i18n rule as Label
    Group       string   // semantic grouping key (e.g. "certificate"); rendering is the frontend's decision
    Secret      bool     // masked input, never echoed back
    Required    bool
    Pattern     string   // conservative regex (prefix assertions, not exact lengths), "" = none
    MinLen      int      // 0 = no bound
    MaxLen      int
    Options     []string // for Type == "select"
}

type Metadata struct {
    DisplayName      string
    IconKey          string // stable key the console maps to a locally-bundled icon; never a URL or binary
    DocsURL          string // provider's own integration docs
    CredentialFields []CredentialField
    MaxCapabilities  Capabilities // provider-level ceiling, see §8
}
```

Locked-in review outcomes:

- **Field order is slice order.** No `Order` field — a second ordering channel would just be something to keep in sync.
- **No `DefaultValue`** — credentials have no legitimate defaults.
- **No file upload.** Certificates/keys are pasted PEM text (`Type: "textarea"` + a PEM-shaped `Pattern`), matching how Stripe/Adyen dashboards work.
- **Patterns stay conservative** — prefix assertions like `^sk_(test|live)_`, never exact-length locks. Stripe has changed key formats before; an over-tight regex becomes a production incident on the provider's schedule, not ours.

Per-kind credential declarations (field names sourced from each provider's actual API docs). Every mock kind additionally declares an optional `webhook_secret` (password) — see §17's mock-fidelity note:

| Kind | Credential fields |
| --- | --- |
| Stripe | `secret_key` (required, password, pattern `^(sk\|rk)_(test\|live)_`), `webhook_secret` (password, pattern `^whsec_`) |
| Alipay | `app_id` (required, text), `private_key` (required, textarea, secret, PEM), `alipay_public_key` (required, textarea, PEM) |
| WeChat Pay | `appid` (required), `mchid` (required), `api_v3_key` (required, password), `cert_serial_no` (required, group `certificate`), `private_key` (required, textarea, secret, PEM, group `certificate`) |
| PayPal | `client_id` (required), `client_secret` (required, password) |
| UnionPay | `mer_id` (required), `sign_cert` (required, textarea, secret, PEM, group `certificate`) |
| Cross-border specialist | `api_key` (required, password), `account_id` (required) |
| Crypto processor | `api_key` (required, password) |

### 8. Provider capabilities vs. account capabilities

Two layers, named and validated as a pair:

- **Provider capabilities** (`Metadata.MaxCapabilities`, static, in code): the ceiling of what this channel *kind* can ever do — the maximum method/region/currency/cross-border envelope. Denominator of the subset validation in §11; seed for the create form's defaults.
- **Account capabilities** (the `supported_*` columns on `PayChannel`, per configured account): what *this merchant account* is actually enabled for — a function of contract, KYC status, account country. Always validated as a subset of the provider ceiling (unless the ceiling list is `["*"]`).

Routing reads the **account** layer (`ChannelUseCase.Capabilities`) — routing eligibility is an account property, not a kind property.

Recorded for evolution (see Platform Evolution for triggers): an optional `AccountCapabilitySyncer` adapter interface to populate the account layer from a real PSP's API instead of admin-picked chips; and **operation capabilities** (`SupportsRefund`/`SupportsVoid`/`SupportsPartialCapture`) — routing eligibility is modeled, operation support is not, and real crypto processors commonly don't support programmatic refunds. Operation bits belong on the provider layer when the lifecycle grows branches for them.

### 9. `ListChannelKinds` RPC

```protobuf
rpc ListChannelKinds(ListChannelKindsRequest) returns (ListChannelKindsReply) {
  option (google.api.http) = {get: "/v1/channel-kinds"};
}

message CredentialFieldInfo {
  string key = 1;
  string label = 2;           // English fallback; console i18n overrides by (kind, key)
  string type = 3;            // "text" | "password" | "textarea" | "select" | "number" | "url"
  string placeholder = 4;
  string example = 5;
  string description = 6;
  string group = 7;
  bool secret = 8;
  bool required = 9;
  string pattern = 10;
  uint32 min_len = 11;
  uint32 max_len = 12;
  repeated string options = 13;
}

message ChannelKindInfo {
  string kind = 1;            // registry key, e.g. "stripe" — see §10
  string display_name = 2;
  string icon_key = 3;
  string docs_url = 4;
  repeated CredentialFieldInfo credential_fields = 5;
  repeated MethodType max_supported_methods = 6;
  repeated string max_supported_regions = 7;      // ISO country codes, or "*"
  repeated string max_supported_currencies = 8;   // ISO 4217, or "*"
  bool supports_cross_border = 9;
  repeated string max_supported_issuing_regions = 10;
}

message ListChannelKindsRequest {}
message ListChannelKindsReply {
  repeated ChannelKindInfo items = 1;
}
```

Same admin-only auth surface as the rest of `ChannelService`. Static registry data, no DB round-trip.

### 10. `kind` becomes a string in the API

The `ChannelKind` proto enum is removed; `Channel.kind`, `CreateChannelRequest.kind` and `ChannelKindInfo.kind` are plain strings, validated server-side against the registry (which is already string-keyed, as are the DB column and `model.ChannelKind*` constants). The enum was the one place that made "adding a provider = implement `Adapter` + one `Register` call" false — it forced a proto change, codegen, and a frontend type edit per provider. Pre-release, with no external API consumers, is the last cheap moment to make the extension story true. `MethodType` **stays** an enum — a genuinely closed set with routing semantics attached.

Frontend: the `ChannelKind` union type becomes `string`; the valid set at runtime is whatever `ListChannelKinds` returns.

### 11. Channel validation

All validation is authoritative in `ChannelUseCase`; frontend validation (§18) is UX only. Using the kind's `Metadata()`:

- **Kind check** (existing): `Kind` must be registered.
- **Required credential fields**: every `Required` key must be present and non-empty — on create, in the submitted map; on update, in the **merged** map (§13).
- **Declarative field validation**: each submitted credential value is checked against its field's `Pattern`/`MinLen`/`MaxLen`/`Options`. Unknown keys are rejected — they'd be silently dead weight in the encrypted blob otherwise.
- **Capability subset check**: submitted `SupportedMethods`/`SupportedRegions`/`SupportedCurrencies`/`SupportedIssuingRegions` must each be a subset of `MaxCapabilities`' corresponding list, unless that list is `["*"]`. Violations are hard rejections naming the offending kind + value. Ceilings for mock kinds stay deliberately broad — a hard check is only as good as its ceiling data.

Every mutation here also writes an audit row (§4).

### 12. Partial-update semantics for `UpdateChannel`

The current `UpdateChannel` is a zero-value clobbering trap: `applyCapabilityFields` unconditionally overwrites all four capability lists (an update omitting `supportedMethods` wipes them to `[]`), and `Enabled`/`SandboxMode` are always overwritten — proto3 can't distinguish "false" from "absent". The new console's **Enabled toggle** would naturally send `{id, enabled}` and silently destroy the channel's capability configuration.

Fix, taken together with the §10 proto break:

- `UpdateChannelRequest` scalar fields become `optional` (proto3 field presence): `optional string name`, `optional bool enabled`, `optional bool sandbox_mode`, `optional bool supports_cross_border`, `optional int32 weight`. Absent = unchanged.
- Repeated capability fields: **empty = unchanged**; to change a list, submit the complete desired list. Clearing a list to empty is not expressible — deliberately: empty `supported_methods` would make the channel unroutable, and empty `supported_issuing_regions` already has a distinct meaning fixed at create time. Documented limitation.
- `credentials`: per-key merge, §13.
- Validation (§11) runs against the **merged result** of every field, not the request in isolation.

### 13. Credential lifecycle: per-key merge, presence echo, rotation

**Per-key merge (correctness fix).** The old contract — "non-empty credentials map replaces the whole encrypted blob" — was safe only while the UI was a single JSON textarea. With a per-field form, an admin rotating only `webhook_secret` would submit a one-key map and silently wipe `secret_key`, killing a live channel. New `UpdateChannel` semantics:

- Decrypt the existing blob, overlay the submitted keys, re-encrypt the merged map.
- A key submitted with an **empty string value** is an explicit clear (deletes that key).
- Keys absent from the submission are untouched.
- Required-field and pattern validation run on the merged result.

**Presence echo.** Secrets are never returned, but admins must see *which* credentials are configured. `Channel` (proto + JSON) gains:

```protobuf
repeated string configured_credential_keys = 15; // key names only, never values
string credentials_updated_at = 16;
```

backed by a new nullable `credentials_updated_at` column on `pay_channels` (additive, existing `AutoMigrate` path), set whenever the credential blob changes. Credential mutations also write an audit row carrying the changed key names (§4).

**Secret rotation.**

- *Now:* per-key merge **is** the rotation primitive — any single credential can be replaced without touching the others or bouncing the channel; `credentials_updated_at` + the audit row give rotation auditability. Runbook: paste new value into the one field, save, verify a payment, done.
- *Planned (P1, documented not built):* zero-downtime webhook-secret rotation via a dual-secret window — adapters that verify webhooks accept an optional `<key>_previous` companion credential and try both during rotation; declared like any other optional `CredentialField`, no new machinery. Automated rotation schedules are out of scope.

### 14. Routing-rule validation: capability-consistent, sandbox-homogeneous chains

`CreateRoutingRule`/`UpdateRoutingRule` currently validate only that the chain is non-empty. Two consequences:

- An admin can author `region=US, method=alipay → [stripe-channel]` and nothing objects until a customer's payment fails.
- A chain can mix a **live** and a **sandbox** channel. With failover, a real customer's payment can silently fail over from the live channel onto the sandbox one, "authorize" successfully (sandbox always approves), and the merchant ships goods against money that never moved. The most dangerous latent behavior found in review.

New validation on rule create/update, reusing `ChannelUseCase.GetChannelsByIDs` + account capabilities:

- Every chain member must **exist**.
- Every chain member must **support the rule's `method_type`**, and its regions must cover the rule's `region` (a `"*"` on either side satisfies the other).
- `cross_border_scope = cross_border_only` requires every chain member to have `supports_cross_border = true`.
- All chain members must share the **same `sandbox_mode`** — mixed chains are rejected (`ErrRoutingChainMixedMode`).
- Chain members may be disabled (a temporary operational state, not a configuration error) — the confirm loop skips disabled channels.

First-class `livemode` on payment intents is the eventual right answer — see Platform Evolution; chain homogeneity is the cheap guard that makes the single-universe model safe until then. Rule mutations write audit rows (§4).

### 15. Runtime enforcement in the confirm loop

`adapter.go`'s documented invariant — *"an adapter method is never called for a (method, region, currency, cross-border) combination it didn't declare"* — is **currently false**: the attempt loop checks the breaker, `Enabled`, adapter existence, and decryptability, but never re-checks capabilities; `ResolveChannelChain` matches only the *rule's* dimensions. §14 fixes the front door, but rules validated yesterday can reference channels whose capabilities were narrowed today.

Defense in depth — the attempt loop gains one capability check per candidate:

```go
caps := uc.channels.Capabilities(ch)
if !caps.SupportsMethod(channel.MethodType(pi.MethodType)) ||
    !caps.SupportsRegion(pi.Region) ||
    !caps.SupportsCurrency(pi.Currency) ||
    (crossBorder && !ch.SupportsCrossBorder) {
    // recorded as a skipped_capability PaymentAttempt (§3), then continue
    continue
}
```

This also closes the **currency hole**: routing rules have no currency dimension (by design — currency is a capability, not a routing key), so nothing previously prevented a CNY payment from reaching a channel that declared only `["USD","EUR"]`.

Every iteration of this loop — skip or adapter call — records a `PaymentAttempt` row (§3), and every status write in this path goes through the transition helper (§2).

### 16. Delete protection

`DeleteChannel(ctx, id)` refuses to delete when the channel is still referenced:

- **Routing rules**: a new `RoutingUseCase.RulesReferencingChannel(ctx, channelID)` fetches rules and unmarshals each `ChannelChain` in Go — consistent with how this column is read everywhere else, never DB-side JSON operators (MySQL/Postgres/SQLite behind one GORM code path). If non-empty, return `ErrChannelInUse` carrying **structured references** in error metadata: `{id, merchantId, region, methodType, crossBorderScope, priority}` per rule. (Rules have no name field — the match tuple *is* their identity.)
- **Payment history**: if any `PaymentIntent` references the channel (`WHERE channel_id = ? LIMIT 1`), return `ErrChannelHasHistory` steering the admin to **disable** instead — soft-deleting a channel with history degrades channel-name resolution on the Transactions page and any future reconciliation.

Channels never used and never routed remain freely deletable. Deletions write audit rows (§4).

### 17. Operational surfacing: health, webhook endpoint, mock fidelity

- **Breaker state becomes visible.** `RouterManager.StateOf` exists but is surfaced nowhere. `Channel` gains `string breaker_state = 17` (`"closed" | "open" | "half_open"`), populated by `ChannelService` on `Get`/`List` (Redis absent → `"closed"`, consistent with fail-open). This is runtime state riding on a read model as a projection — it is never persisted on the channel row (§1's config/runtime rule).
- **Webhook endpoint surfacing.** Inbound webhooks arrive at `POST /webhooks/{channelId}`, but the console never shows this URL. The channel list/edit view shows a copyable webhook URL built client-side from the current origin + channel ID, with a hint that a publicly reachable deployment origin may differ.
- **Mock webhook verification becomes real.** `MockAdapter.VerifyWebhook` currently accepts anything. Each mock kind declares an optional `webhook_secret` credential (§7); when configured, `VerifyWebhook` requires a valid `HMAC-SHA256(body, webhook_secret)` signature header, staying permissive when unset. This exercises the credential schema end-to-end and closes the gap-analysis TODO.

### 18. Console frontend

- `client.ts` gains `ChannelKindInfo`/`CredentialFieldInfo` types and a `/v1/channel-kinds` fetch, loaded once on page mount alongside channels and routing rules; `kind` becomes `string` throughout.
- **Shared `ChannelForm`** (inline for create, in the existing `Modal` for edit):
  - Selecting a kind swaps in its `CredentialFields`: rendered by `Type` (`textarea` for PEM, `password` with show/hide toggle, `select` from `Options`), `Required` marked, `Pattern`/`MinLen`/`MaxLen` checked inline for early feedback (server authoritative), `Example`/`Description` as help text, `Group`ed fields under section headings (layout is the frontend's decision — the backend supplies only semantic grouping).
  - Methods/regions/currencies render as toggle-chip pickers seeded from the kind's `MaxCapabilities`; a `["*"]` ceiling swaps in a free-text add-chip control. The raw JSON textarea is gone.
  - **Merchant scope selector**: `CreateChannelRequest.merchant_id` has always existed and the routing resolver already prefers merchant-scoped rules, but the console never sends it — the feature is unreachable from the UI. The form gains an optional merchant dropdown (fed by the existing merchants API), defaulting to platform-level; the list gains a scope column. The same gap exists on the routing-rules form and gets the same selector.
  - **Edit**: non-credential fields prefill; each credential field starts blank with a "configured ✓ / not set" badge from `configuredCredentialKeys` and a "leave blank to keep, submit empty to clear" hint matching §13.
- **i18n contract**: the console's existing zh/en table is the primary source for field labels/descriptions, keyed by `(kind, fieldKey)`; backend English `Label`/`Description` are the fallback. Backend metadata stays single-language by design.
- **Icons**: `IconKey` maps to locally-bundled assets; unknown keys fall back to a generic icon.
- **Channel list** gains: kind icon + `DisplayName`, Edit/Delete row actions, an Enabled toggle (safe per §12), a Sandbox/Live `Pill`, a **health pill** from `breakerState`, the copyable webhook URL, and a "used by N routing rules" count computed client-side, deep-linking to `/routing-rules`. **Delete is disabled (with tooltip) when the reference count is > 0** — §16's backend guard is defense-in-depth, not the primary UX. `ErrChannelInUse`/`ErrChannelHasHistory` metadata renders legibly via the existing `ErrorBanner`.
- **Routing rules page**: the chain picker shows each channel's Sandbox/Live badge (making §14's homogeneity rejection predictable) and surfaces the new validation errors; plus the merchant selector. Otherwise structurally unchanged.
- **Transactions page**: resolves channel ID → name + kind icon via the channels list (falling back to the raw ID for deleted channels), and the detail modal lists the intent's `PaymentAttempt` rows (§3): channel, outcome, failure reason, latency.
- New i18n keys follow the existing `t()` pattern.

---

## Consequences

- **Schema changes are additive only**: one new table (`pay_payment_attempts`), one nullable column (`pay_channels.credentials_updated_at`), both via the existing `AutoMigrate` path. No existing rows change shape.
- **Breaking API changes** (deliberate, pre-release, no external consumers): `ChannelKind` enum removed in favor of strings; `UpdateChannelRequest` scalars become `optional`. After this, adding a provider touches only `internal/biz/channel/` — the extension story becomes literally true.
- **Behavior changes**: §11's subset validation and §14's rule validation catch pre-existing out-of-bound rows on their next update, not retroactively (none expected in this environment). §2's transition table changes the webhook path from "capture wins over anything" to "illegal transitions are dropped and logged" — strictly safer.
- **Hot-path cost**: §15 adds four in-memory checks per candidate; §3 adds one insert per candidate. Negligible against a network call to a PSP, and it converts a class of misconfiguration from customer-visible failures into diagnosable skips.
- The per-key credential merge changes `UpdateChannel` from replace-all to patch; the old behavior remains reachable (submit every key), so no caller loses expressiveness.
- Adding metadata fields later (operation-capability bits, `Category` once kinds exceed ~10) is backward-compatible in both Go and proto3 — nothing is pre-reserved on speculation.

---

## Architecture Principles

Normative for all future development in this repository:

1. **PaymentIntent is the domain core.** This is a payment gateway; every other object — channels, rules, adapters, the console — is infrastructure serving the intent's lifecycle. New capabilities are evaluated by what they do to that lifecycle first.
2. **PaymentAttempt records every try.** Any code path that considers a channel candidate for an intent — call, decline, or skip — leaves a `pay_payment_attempts` row. No silent attempts.
3. **Adapters never own state.** An adapter translates protocol and returns outcomes; it never reads or writes PaymentIntent status, never persists anything, and never sees the database.
4. **State transitions are centrally decided.** Every PaymentIntent status write goes through the transition table (§2). Sync paths error on illegal transitions; the webhook path drops and logs them. No inline status switches.
5. **Configuration and runtime state stay separate.** Admin-written config lives on config rows; system-observed state lives in Redis, `pay_payment_attempts`, or read-model projections. Runtime state is never persisted onto config rows.
6. **History first.** Data that future capabilities will need — audit rows, attempts, routing decisions, channel metrics, timelines — is captured **now**, even when nothing reads it yet. Code can be refactored later; history that wasn't recorded is gone. When weighing scope cuts, data capture survives the cut before features do.
7. **Proto is the single source of truth for the API.** Every externally visible surface is proto-first (Kratos); generated OpenAPI/clients derive from proto and from nothing else.
8. **Provider metadata describes provider schema, never API schema.** `Metadata`/`CredentialField` drive the admin form and server-side validation of provider credentials. They are orthogonal to the API contract and must never become a second schema system for it.
9. **Platform evolution stays backward compatible.** Roadmap capabilities attach through the extension points named in this document — additive fields, optional interfaces, new tables — never through breaking rewrites of shipped surfaces. A breaking change requires the pre-release window (now closed by the first external consumer) or a versioned API.

---

## Platform Evolution

This chapter is the architecture roadmap: for each future capability, why it is **not** built now, which extension points this version already leaves for it, how it should attach, and what event triggers its introduction. Nothing here is authorized for implementation by this document.

### E1. Ledger-centric architecture

**Today:** `PayLedgerEntry` is an append-only, idempotent *journal* — it records money movements (authorize/capture/refund) per intent, with settlement columns. It is evidence, not authority: business truth lives in `PaymentIntent.Status`, and nothing computes balances from entries.

**Why not now:** a funds source-of-truth ledger (double-entry accounts, balance invariants, derived-only balances) is valuable exactly when the system *holds or owes* money across time — merchant balances, platform fees receivable, pending payouts. This gateway holds nothing: each payment settles PSP→merchant directly, so a full ledger would add write-side complexity with zero readers. Building it before its consumers exist is the textbook premature abstraction.

**Extension points already in place:** entries are append-only with idempotency keys (safe to re-derive from); settlement amount/currency/FX are captured per capture; `PaymentAttempt` (§3) and the audit log (§4) capture the surrounding history a future migration will want.

**Evolution path:** when triggered, the ledger gains accounts (merchant balance, platform fee, PSP receivable/clearing) and every entry becomes a balanced double-entry set. Division of labor after the transition:

- **PaymentIntent** remains the authority on *business* state — what the customer and merchant see (authorized/captured/refunded). It never answers "how much money."
- **Ledger** becomes the authority on *funds* — every balance is derived from entries and only from entries; no balance columns on business objects.
- **Settlement** (E5) mediates between them: it consumes captured intents and channel settlement reports, writes ledger entries, and never touches intent status.

Existing journal rows migrate by backfilling account legs — possible precisely because the journal is append-only and idempotent.

**Trigger:** the first capability that must answer "what is the balance right now" — settlement batches (E5), payouts (E6), or platform fee billing (E4). Whichever lands first brings the ledger with it.

### E2. Dispute / Chargeback

**Why not now:** requires a real card-acquirer integration delivering dispute webhooks; only mocks and one sandbox adapter exist.
**Extension points:** the transition table (§2) makes new statuses (`disputed`, `chargeback_lost`, …) a table edit plus handlers, not a hunt through inline switches; `WebhookEvent.Type` is an open string set (`dispute.*` events slot in); `PaymentAttempt` rows and the audit log are the evidence trail.
**Evolution:** a `PayDispute` entity referencing the intent, its own small status set, fed by webhook events; ledger legs for reserve/reversal arrive with E1.
**Trigger:** first production card acquirer, or the first merchant dispute that has to be handled by hand.

### E3. Inbound webhook event store, dedup, replay

**Why not now:** at current volume (one sandbox channel), at-least-once redelivery is already tolerated by idempotent handlers plus the transition table's drop-and-log rule; a store would have no distinct reader.
**Extension points:** `WebhookEvent.EventID`/`OccurredAt` are in the adapter contract **now** (§5) precisely so this can be added without touching adapters.
**Evolution:** a `received_webhooks` table (channel ID, event ID unique, payload, processing status) written before `ApplyWebhookEvent`; dedup by `(channel, EventID)`; console replay for stuck events.
**Trigger:** first high-volume production PSP, or the first incident traced to a duplicate/lost inbound event.

### E4. Fee engine

**Why not now:** the platform charges no fees; there is nothing to compute.
**Extension points:** ledger entry types are an open set; `PaymentAttempt` records per-channel usage that pricing will want.
**Evolution:** fee schedules per merchant/channel/method → fee entries written alongside capture entries (double-entry once E1 lands). **Least-cost routing depends on this existing** — cost-aware candidate ordering is meaningless before per-channel cost data exists.
**Trigger:** platform monetization, or a merchant contract requiring itemized fees.

### E5. Settlement & reconciliation

**Why not now:** requires channel settlement reports; mocks produce none, and Stripe sandbox settlement is not representative.
**Extension points:** settlement amount/currency/FX already captured per capture; `channel_reference` links every intent to the channel's own records; an optional adapter interface (shape: `ReportFetcher`) follows the same type-assertion pattern as `CredentialVerifier` (§6).
**Evolution:** settlement batch entity ← fetched reports; reconciliation compares batch lines against captured intents/ledger entries and flags mismatches. Brings E1 with it.
**Trigger:** first real PSP account with settlement reporting, or a merchant asking "when do I get my money."

### E6. Payout

**Why not now / evolution:** strictly downstream of E1 + E5 — payouts move a *balance*, which requires the ledger to define one. Attaches as its own aggregate writing ledger entries.
**Trigger:** the platform holding merchant funds (a licensing event as much as a technical one).

### E7. Smart routing strategies (least-latency, least-cost, canary, A/B, sticky)

**Why not now:** one real channel exists; every strategy degenerates to "the one healthy candidate". The ai-gateway precedent deliberately cut these at P0 for the same reason.
**Extension points:** `OrderCandidates` is **the** strategy seam — already a pure function `(chain, weightOf) → ordered`; latency history comes from `PaymentAttempt` (§3, being collected from day one per Principle 6); cost data comes from E4.
**Evolution:** promote `OrderCandidates` to an interface with the current weighted-random as the first implementation — a local refactor, safe to defer until a second strategy actually exists.
**Trigger:** more than one real channel serving the same (method, region) with meaningful volume.

### E8. Risk engine

**Why not now:** no fraud exposure with mock channels; a risk hook with no rules is dead weight.
**Extension points:** the natural insertion point is documented: in `ConfirmPaymentIntent`, **after** the atomic claim, **before** the candidate loop — the only moment with full context (amount, merchant, method, region, cross-border) and no external side effects yet. A rejection there is a clean `pending → failed` transition through the table.
**Trigger:** first real fraud loss, or a compliance requirement (velocity checks, sanctions screening).

### E9. Outbound event delivery upgrade (transactional outbox)

**Why not now:** `Bus.Publish`'s fail-open, possibly-lossy semantics are a *documented decision* in the code ("an outbound webhook notification is not a payment-safety guarantee, the ledger and payment intent status are") — and the reasoning holds while merchants reconcile via API.
**Extension points:** every `Publish` call site sits adjacent to the DB write it announces; the durable-log + cursor + sink machinery is already exactly an outbox's delivery half.
**Evolution:** move the `pay_event_log` append into the caller's transaction (replacing the buffered channel), leaving sinks untouched.
**Trigger:** the first merchant integration that drives fulfillment from webhooks alone, or a delivery-guarantee SLA.

### E10. Runtime channel states (maintenance window, compliance hold)

**Why not now:** `Enabled` + the breaker cover today's two real cases (operator intent, observed health).
**Evolution:** `Enabled bool` → a `status` enum (`active/paused/disabled`, optionally `paused_until`) — a one-column migration; §15's loop gains one more skip reason (recorded as an attempt, per Principle 2).
**Trigger:** the first real provider maintenance window or compliance hold that `Enabled` can't express (needs an end time or a distinct audit meaning).

### E11. Live/test mode separation (`livemode`)

**Why not now:** doubles every read model and API surface (Stripe-style parallel universes); §14's sandbox-homogeneous chains give the safety property at a fraction of the cost.
**Evolution:** `livemode` on intents + API keys, filtering all queries; sandbox channels become the test universe's channels.
**Trigger:** one deployment needing live and test traffic simultaneously with shared merchant accounts — typically the first external merchant onboarding.

### E12. Scope hierarchy (Merchant → Store → Terminal → Application)

**Why not now:** two levels exist and suffice; `merchant_id empty = platform` plus `store_id` covers every current query. A generic Scope object now is speculation about a third level's shape.
**Evolution:** if/when a third level arrives (POS terminals, per-app API keys), introduce a scope path (`merchant/store/terminal`) at the API-key and channel level; additive columns.
**Trigger:** a POS/terminal integration or per-application key requirement — not before.

### Rejected (settled decisions — do not reopen without new evidence)

- **FSM framework / workflow engine / event sourcing / CQRS for the intent** — eleven states and one transition table are the entire requirement; money movement demands a plainly auditable call graph, and each of these abstractions raises the cost of answering "how did the money move."
- **Ledger-first architecture now** — see E1; a funds ledger without a consumer is write-side complexity with zero readers.
- **Splitting `PayChannel` into Config/Account/Runtime aggregates** — premise doesn't hold (§1); runtime state already lives outside the row.
- **`RoutingPolicy`/`CandidateSelector`/`LoadBalancer` interface framework** — one strategy exists; the seam (`OrderCandidates`) is already isolated; frameworks before the second implementation guess interfaces (E7 defines the upgrade moment).
- **In-process domain-event bus between use-cases** — same-process use-case structs with a direct call graph beat subscription indirection for auditability; event *names* already exist as constants serving the outbound bus.
- **Webhook Dispatcher/Handler framework** — `adapter.Verify/Parse → normalized event → ApplyWebhookEvent` *is* dispatcher+handler at the right scale; new event families are new cases, not a new framework.
- **Separate `ProviderDefinition` registry** — double-registration drift; interface composition (§6) achieves the separation at zero cost.
- **`Order`/`DefaultValue`/file-upload credential field types** — slice order suffices; credentials have no defaults; certificates are pasted PEM.
- **Executable custom validators in metadata** — not serializable, wrong layer; declarative `Pattern`/length + server-side checks cover it; `CredentialVerifier` covers live verification.
- **Layout metadata (columns/collapse) in backend** — `Group` is semantic and ships; presentation belongs to the frontend.
- **Speculative provider fields** (`Logo` binary/URL, `RiskLevel`, `Version`, `ProviderFamily`) — `IconKey`+`DocsURL` cover the real needs; the rest is additive later if ever.
- **Schema-driven generation of OpenAPI/CLI/SDK from channel metadata** — violates Principles 7 and 8; the API surface is proto-first and stays so.
- **Currency as a routing-rule dimension** — currency is an account capability enforced at §15's runtime check; putting it in rules doubles the rule matrix for no expressiveness gain.
- **Real third-party API integration in this increment** — no sandbox credentials exist for any non-Stripe provider; the metadata/validation layer is built so a real adapter is a drop-in when credentials arrive.
