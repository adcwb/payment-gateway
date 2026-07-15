// Thin client for the payment-gateway management API.
// The console is a pure client of the documented public API — zero private
// endpoints (docs/design/09-web-console-and-checkout-widget.md).
//
// Unlike ai-gateway's hand-rolled {code,data,msg} envelope, this backend's
// HTTP surface is proto-generated (protoc-gen-go-http): a successful call
// returns the response message's JSON directly; a failed call returns
// Kratos's default error shape {code, reason, message, metadata}. int64
// proto fields (Money.amountMinor) are serialized as JSON strings — every
// amount in these types is `string`, parsed with BigInt/Number at the call site.
import { useCallback, useEffect, useRef, useState } from "react";
import type { DependencyList, Dispatch, SetStateAction } from "react";

const TOKEN_KEY = "paygw_admin_token";

export function getToken(): string {
  return localStorage.getItem(TOKEN_KEY) ?? "";
}

export function setToken(token: string) {
  localStorage.setItem(TOKEN_KEY, token);
}

export function clearToken() {
  localStorage.removeItem(TOKEN_KEY);
}

export class ApiError extends Error {
  constructor(
    public status: number,
    public reason: string,
    message: string,
  ) {
    super(message);
  }
}

interface KratosErrorBody {
  code?: number;
  reason?: string;
  message?: string;
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const headers: Record<string, string> = {
    "Content-Type": "application/json",
    ...(init?.headers as Record<string, string>),
  };
  const token = getToken();
  if (token) headers["Authorization"] = `Bearer ${token}`;

  const resp = await fetch(path, { ...init, headers });
  const text = await resp.text();
  const body = text ? JSON.parse(text) : {};
  if (!resp.ok) {
    const err = body as KratosErrorBody;
    throw new ApiError(err.code ?? resp.status, err.reason ?? "UNKNOWN", err.message ?? resp.statusText);
  }
  return body as T;
}

export const api = {
  get: <T>(path: string, init?: RequestInit) => request<T>(path, init),
  post: <T>(path: string, data?: unknown) => request<T>(path, { method: "POST", body: JSON.stringify(data ?? {}) }),
  put: <T>(path: string, data?: unknown) => request<T>(path, { method: "PUT", body: JSON.stringify(data ?? {}) }),
  del: <T>(path: string) => request<T>(path, { method: "DELETE" }),
};

// ---------------------------------------------------------------------------
// useAsync: race-safe data fetching with optional polling (same pattern as
// ai-gateway's frontend/src/api/client.ts).
// ---------------------------------------------------------------------------

export interface UseAsyncResult<T> {
  data: T | null;
  loading: boolean;
  error: string;
  errorReason: string;
  refresh: () => void;
  setData: Dispatch<SetStateAction<T | null>>;
}

export function useAsync<T>(
  fn: (signal: AbortSignal) => Promise<T>,
  deps: DependencyList,
  opts: { intervalMs?: number; skip?: boolean } = {},
): UseAsyncResult<T> {
  const { intervalMs, skip = false } = opts;
  const [data, setData] = useState<T | null>(null);
  const [loading, setLoading] = useState(!skip);
  const [error, setError] = useState("");
  const [errorReason, setErrorReason] = useState("");
  const [nonce, setNonce] = useState(0);
  const reqId = useRef(0);

  const refresh = useCallback(() => setNonce((n) => n + 1), []);

  useEffect(() => {
    if (skip) {
      setLoading(false);
      return;
    }
    const ac = new AbortController();
    const myId = ++reqId.current;
    setLoading(true);
    fn(ac.signal)
      .then((val) => {
        if (myId !== reqId.current) return;
        setData(val);
        setError("");
        setErrorReason("");
      })
      .catch((e: unknown) => {
        if (myId !== reqId.current || ac.signal.aborted) return;
        setError(e instanceof Error ? e.message : String(e));
        setErrorReason(e instanceof ApiError ? e.reason : "");
      })
      .finally(() => {
        if (myId !== reqId.current) return;
        setLoading(false);
      });
    return () => ac.abort();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [...deps, nonce, skip]);

  useEffect(() => {
    if (!intervalMs || skip) return;
    const id = window.setInterval(() => {
      if (document.hidden) return;
      setNonce((n) => n + 1);
    }, intervalMs);
    return () => window.clearInterval(id);
  }, [intervalMs, skip]);

  return { data, loading, error, errorReason, refresh, setData };
}

// ---------------------------------------------------------------------------
// Typed shapes mirroring api/payment/v1/*.proto (protojson camelCase)
// ---------------------------------------------------------------------------

export interface Money {
  currency: string;
  amountMinor: string; // int64 -> JSON string
}

export interface Merchant {
  id: string;
  name: string;
  defaultCountry: string;
  defaultCurrency: string;
  enabled: boolean;
  createdAt: string;
}

export interface Store {
  id: string;
  merchantId: string;
  name: string;
  country: string;
  createdAt: string;
}

export interface APIKey {
  id: string;
  merchantId: string;
  name: string;
  prefix: string;
  enabled: boolean;
  createdAt: string;
  lastUsedAt: string;
}

export interface APIKeyCreated {
  key: APIKey;
  secret: string;
}

// ChannelKind is a plain string (the adapter registry key, e.g. "stripe") —
// not a closed union — because the valid set is whatever ListChannelKinds
// returns at runtime, not something fixed at build time (design doc Part II
// §10: adding a channel kind must never require a frontend type change).
export type ChannelKind = string;

export type MethodType =
  | "METHOD_TYPE_CARD"
  | "METHOD_TYPE_APPLE_PAY"
  | "METHOD_TYPE_GOOGLE_PAY"
  | "METHOD_TYPE_ALIPAY"
  | "METHOD_TYPE_WECHAT_PAY"
  | "METHOD_TYPE_PAYPAL"
  | "METHOD_TYPE_CRYPTO";

export type CrossBorderScope =
  | "CROSS_BORDER_SCOPE_ANY"
  | "CROSS_BORDER_SCOPE_DOMESTIC_ONLY"
  | "CROSS_BORDER_SCOPE_CROSS_BORDER_ONLY";

export type PaymentStatus =
  | "PAYMENT_STATUS_CREATED"
  | "PAYMENT_STATUS_PENDING"
  | "PAYMENT_STATUS_AUTHORIZED"
  | "PAYMENT_STATUS_CAPTURED"
  | "PAYMENT_STATUS_SETTLED"
  | "PAYMENT_STATUS_FAILED"
  | "PAYMENT_STATUS_CANCELED"
  | "PAYMENT_STATUS_EXPIRED"
  | "PAYMENT_STATUS_REFUND_PENDING"
  | "PAYMENT_STATUS_PARTIALLY_REFUNDED"
  | "PAYMENT_STATUS_REFUNDED";

export interface Channel {
  id: string;
  merchantId: string;
  name: string;
  kind: ChannelKind;
  enabled: boolean;
  sandboxMode: boolean;
  supportedMethods: MethodType[];
  supportedRegions: string[];
  supportedCurrencies: string[];
  supportsCrossBorder: boolean;
  supportedIssuingRegions: string[];
  weight: number;
  createdAt: string;
  updatedAt: string;
  // configuredCredentialKeys names which credential keys are set (never
  // values) — drives the per-field "configured ✓ / not set" badge in the
  // edit form. credentialsUpdatedAt is the rotation-auditability signal.
  configuredCredentialKeys: string[];
  credentialsUpdatedAt: string;
  // breakerState is runtime health (closed/open/half_open), never
  // persisted config — a read-model projection from the circuit breaker.
  breakerState: string;
}

// CredentialFieldType mirrors channel.FieldType — the input shape the
// console renders one credential field as.
export type CredentialFieldType = "text" | "password" | "textarea" | "select" | "number" | "url";

export interface CredentialFieldInfo {
  key: string;
  label: string;
  type: CredentialFieldType;
  placeholder: string;
  example: string;
  description: string;
  group: string;
  secret: boolean;
  required: boolean;
  pattern: string;
  minLen: number;
  maxLen: number;
  options: string[];
}

// ChannelKindInfo is one channel kind's static, schema-driving description —
// fetched once from /v1/channel-kinds and used to render the create/edit
// form and seed capability defaults (design doc Part II §7-9).
export interface ChannelKindInfo {
  kind: string;
  displayName: string;
  iconKey: string;
  docsUrl: string;
  credentialFields: CredentialFieldInfo[];
  maxSupportedMethods: MethodType[];
  maxSupportedRegions: string[];
  maxSupportedCurrencies: string[];
  supportsCrossBorder: boolean;
  maxSupportedIssuingRegions: string[];
}

// PaymentAttempt is one channel candidate considered for one PaymentIntent's
// confirm — the routing-decision trace (design doc Part I §3).
export interface PaymentAttempt {
  id: number;
  paymentIntentId: string;
  channelId: string;
  routingRuleId: string;
  seq: number;
  outcome: string;
  failureReason: string;
  latencyMs: number;
  createdAt: string;
}

export interface RoutingRule {
  id: string;
  merchantId: string;
  region: string;
  methodType: MethodType;
  crossBorderScope: CrossBorderScope;
  channelChain: string[];
  priority: number;
  createdAt: string;
  updatedAt: string;
}

export interface PaymentIntent {
  id: string;
  merchantId: string;
  storeId: string;
  amount: Money;
  capturedAmount: Money | null;
  settlementAmount: Money | null;
  methodType: MethodType;
  cardNetwork: string;
  status: PaymentStatus;
  region: string;
  cardIssuingCountry: string;
  isCrossBorder: boolean;
  channel: string;
  channelReference: string;
  idempotencyKey: string;
  purposeCode: string;
  clientSecret: string;
  failureReason: string;
  createdAt: string;
  updatedAt: string;
}

export interface Refund {
  id: string;
  paymentIntentId: string;
  amount: Money;
  status: string;
  channelReference: string;
  reason: string;
  idempotencyKey: string;
  createdAt: string;
}

export interface AdminUser {
  id: string;
  email: string;
  displayName: string;
  isPlatformAdmin: boolean;
  merchantRoles: Record<string, string>;
  createdAt: string;
}

export interface AdminKey {
  id: string;
  name: string;
  prefix: string;
  isPlatformAdmin: boolean;
  createdAt: string;
}

export interface AdminKeyCreated {
  key: AdminKey;
  secret: string;
}

export interface Principal {
  subject: string;
  displayName: string;
  isPlatformAdmin: boolean;
  merchantRoles: Record<string, string>;
}

// ISO 4217 minor-unit exponents that differ from the default of 2 decimal
// places. amountMinor is always integer minor units of the currency
// (backend/internal/data/model/payment_intent.go) — dividing by a flat 100
// is wrong for zero-decimal currencies (JPY: amountMinor=100 is already
// ¥100, not ¥1.00) and three-decimal currencies (KWD: amountMinor=1000 is
// 1.000 KWD, not 10.00).
const CURRENCY_DECIMALS: Record<string, number> = {
  // zero-decimal
  BIF: 0, CLP: 0, DJF: 0, GNF: 0, JPY: 0, KMF: 0, KRW: 0, MGA: 0, PYG: 0,
  RWF: 0, UGX: 0, VND: 0, VUV: 0, XAF: 0, XOF: 0, XPF: 0,
  // three-decimal
  BHD: 3, IQD: 3, JOD: 3, KWD: 3, LYD: 3, OMR: 3, TND: 3,
};

export function money(m: Money | null | undefined): string {
  if (!m) return "-";
  const decimals = CURRENCY_DECIMALS[m.currency.toUpperCase()] ?? 2;
  const n = Number(m.amountMinor) / 10 ** decimals;
  return `${n.toFixed(decimals)} ${m.currency}`;
}
