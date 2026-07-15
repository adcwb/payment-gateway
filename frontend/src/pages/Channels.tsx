import { useMemo, useState } from "react";
import {
  api,
  useAsync,
  type Channel,
  type ChannelKindInfo,
  type CredentialFieldInfo,
  type Merchant,
  type RoutingRule,
} from "../api/client";
import { Button, Card, EmptyState, ErrorBanner, Field, FormGrid, Modal, Pill, TableSkeleton, TableWrap, Topbar } from "../components/ui";
import { t, type Lang } from "../i18n";

// ---------------------------------------------------------------------------
// Form state shared between the inline create form and the edit modal.
// ---------------------------------------------------------------------------

interface FormState {
  name: string;
  merchantId: string;
  sandboxMode: boolean;
  enabled: boolean;
  methods: string[];
  regions: string[];
  currencies: string[];
  crossBorder: boolean;
  weight: string;
  // credEdits only contains keys the admin actually touched — absent keys
  // are left unchanged on update (per-key merge, design doc Part II §13).
  // An explicit "" value clears that credential.
  credEdits: Record<string, string>;
}

function emptyForm(): FormState {
  return { name: "", merchantId: "", sandboxMode: false, enabled: true, methods: [], regions: [], currencies: [], crossBorder: false, weight: "100", credEdits: {} };
}

function formFromKindDefaults(kindInfo: ChannelKindInfo | undefined, base: FormState): FormState {
  if (!kindInfo) return base;
  return {
    ...base,
    methods: kindInfo.maxSupportedMethods.slice(),
    regions: kindInfo.maxSupportedRegions.includes("*") ? [] : kindInfo.maxSupportedRegions.slice(),
    currencies: kindInfo.maxSupportedCurrencies.includes("*") ? [] : kindInfo.maxSupportedCurrencies.slice(),
    crossBorder: false,
    credEdits: {},
  };
}

function formFromChannel(ch: Channel): FormState {
  return {
    name: ch.name,
    merchantId: ch.merchantId,
    sandboxMode: ch.sandboxMode,
    enabled: ch.enabled,
    methods: ch.supportedMethods.slice(),
    regions: ch.supportedRegions.slice(),
    currencies: ch.supportedCurrencies.slice(),
    crossBorder: ch.supportsCrossBorder,
    weight: String(ch.weight),
    credEdits: {},
  };
}

// ---------------------------------------------------------------------------
// Small reusable pickers
// ---------------------------------------------------------------------------

function methodLabel(m: string) {
  return m.replace("METHOD_TYPE_", "");
}

function ChipToggle({ options, value, onChange }: { options: string[]; value: string[]; onChange: (v: string[]) => void }) {
  const toggle = (o: string) => onChange(value.includes(o) ? value.filter((x) => x !== o) : [...value, o]);
  return (
    <div className="flex gap-2" style={{ flexWrap: "wrap", marginTop: 6 }}>
      {options.map((o) => (
        <label key={o} className="checkbox">
          <input type="checkbox" checked={value.includes(o)} onChange={() => toggle(o)} />
          {methodLabel(o)}
        </label>
      ))}
    </div>
  );
}

// Bounded ceilings (e.g. Alipay's 4 regions) render as checkboxes; a "*"
// ceiling is genuinely open-ended, so it falls back to a free-text list —
// design doc Part II §18.
function CapabilityListField({
  label,
  ceiling,
  value,
  onChange,
}: {
  label: string;
  ceiling: string[];
  value: string[];
  onChange: (v: string[]) => void;
}) {
  const openEnded = ceiling.length === 0 || ceiling.includes("*");
  if (openEnded) {
    return (
      <Field label={label}>
        <input
          value={value.join(",")}
          onChange={(e) =>
            onChange(
              e.target.value
                .split(",")
                .map((s) => s.trim().toUpperCase())
                .filter(Boolean),
            )
          }
          placeholder="US,CA or *"
        />
      </Field>
    );
  }
  return (
    <Field label={label}>
      <ChipToggle options={ceiling} value={value} onChange={onChange} />
    </Field>
  );
}

function CredentialInput({
  field,
  value,
  configured,
  onChange,
}: {
  field: CredentialFieldInfo;
  value: string | undefined;
  configured: boolean;
  onChange: (v: string) => void;
}) {
  const [show, setShow] = useState(false);
  const placeholder = configured ? "•••••••• (leave blank to keep)" : field.placeholder || field.example;
  const label = (
    <>
      {field.label || field.key}
      {field.required ? " *" : ""} {configured && <Pill tone="ok">✓</Pill>}
    </>
  );
  return (
    <Field label={label}>
      {field.type === "textarea" ? (
        <textarea rows={3} value={value ?? ""} onChange={(e) => onChange(e.target.value)} placeholder={placeholder} style={{ fontFamily: "var(--font-mono)" }} />
      ) : field.type === "select" ? (
        <select value={value ?? ""} onChange={(e) => onChange(e.target.value)}>
          <option value="">—</option>
          {field.options.map((o) => (
            <option key={o} value={o}>
              {o}
            </option>
          ))}
        </select>
      ) : (
        <div className="flex gap-2">
          <input
            type={field.secret && !show ? "password" : field.type === "number" ? "number" : "text"}
            value={value ?? ""}
            onChange={(e) => onChange(e.target.value)}
            placeholder={placeholder}
          />
          {field.secret && (
            <Button type="button" size="sm" onClick={() => setShow((s) => !s)}>
              {show ? "🙈" : "👁"}
            </Button>
          )}
          {configured && (
            <Button type="button" size="sm" variant="danger" onClick={() => onChange("")} title="Clear this credential">
              ✕
            </Button>
          )}
        </div>
      )}
      {field.description && (
        <p className="muted" style={{ fontSize: 11 }}>
          {field.description}
        </p>
      )}
    </Field>
  );
}

// Fields sharing a Group render under one heading — grouping is semantic
// (declared by the adapter, design doc Part II §7); layout is ours.
function groupFields(fields: CredentialFieldInfo[]): { group: string; fields: CredentialFieldInfo[] }[] {
  const out: { group: string; fields: CredentialFieldInfo[] }[] = [];
  for (const f of fields) {
    const last = out[out.length - 1];
    if (last && last.group === f.group) last.fields.push(f);
    else out.push({ group: f.group, fields: [f] });
  }
  return out;
}

// ---------------------------------------------------------------------------
// Shared form body
// ---------------------------------------------------------------------------

function ChannelFormBody({
  lang,
  form,
  setForm,
  kindInfo,
  merchants,
  configuredKeys,
  isEdit,
}: {
  lang: Lang;
  form: FormState;
  setForm: (f: FormState) => void;
  kindInfo: ChannelKindInfo | undefined;
  merchants: Merchant[];
  configuredKeys: string[];
  isEdit: boolean;
}) {
  const patch = (p: Partial<FormState>) => setForm({ ...form, ...p });
  const methodOptions = kindInfo?.maxSupportedMethods ?? [];
  const credentialFields = kindInfo?.credentialFields ?? [];
  const groups = useMemo(() => groupFields(credentialFields), [credentialFields]);

  return (
    <>
      <FormGrid>
        <Field label={t("name", lang)}>
          <input value={form.name} onChange={(e) => patch({ name: e.target.value })} required />
        </Field>
        {isEdit ? (
          <Field label={t("merchantId", lang)}>
            <input value={merchants.find((m) => m.id === form.merchantId)?.name ?? t("platformLevel", lang)} readOnly />
          </Field>
        ) : (
          <Field label={t("merchantId", lang)}>
            <select value={form.merchantId} onChange={(e) => patch({ merchantId: e.target.value })}>
              <option value="">{t("platformLevel", lang)}</option>
              {merchants.map((m) => (
                <option key={m.id} value={m.id}>
                  {m.name}
                </option>
              ))}
            </select>
          </Field>
        )}
        <Field label={t("weight", lang)}>
          <input type="number" min={1} value={form.weight} onChange={(e) => patch({ weight: e.target.value })} />
        </Field>
      </FormGrid>
      <br />
      <div className="flex gap-2" style={{ flexWrap: "wrap" }}>
        <label className="checkbox">
          <input type="checkbox" checked={form.sandboxMode} onChange={(e) => patch({ sandboxMode: e.target.checked })} />
          {t("sandboxMode", lang)}
        </label>
        {isEdit && (
          <label className="checkbox">
            <input type="checkbox" checked={form.enabled} onChange={(e) => patch({ enabled: e.target.checked })} />
            {t("enabled", lang)}
          </label>
        )}
        {(kindInfo?.supportsCrossBorder ?? true) && (
          <label className="checkbox">
            <input type="checkbox" checked={form.crossBorder} onChange={(e) => patch({ crossBorder: e.target.checked })} />
            {t("supportsCrossBorder", lang)}
          </label>
        )}
      </div>
      <br />
      <div className="field-label">{t("supportedMethods", lang)}</div>
      <ChipToggle options={methodOptions} value={form.methods} onChange={(v) => patch({ methods: v })} />
      <br />
      <FormGrid>
        <CapabilityListField
          label={t("supportedRegions", lang)}
          ceiling={kindInfo?.maxSupportedRegions ?? ["*"]}
          value={form.regions}
          onChange={(v) => patch({ regions: v })}
        />
        <CapabilityListField
          label={t("supportedCurrencies", lang)}
          ceiling={kindInfo?.maxSupportedCurrencies ?? ["*"]}
          value={form.currencies}
          onChange={(v) => patch({ currencies: v })}
        />
      </FormGrid>
      {credentialFields.length > 0 && (
        <>
          <br />
          <div className="field-label">{t("credentials", lang)}</div>
          {groups.map((g, i) => (
            <div key={i} style={{ marginTop: 8 }}>
              {g.group && (
                <div className="muted" style={{ fontSize: 11.5, fontWeight: 600, marginBottom: 4, textTransform: "uppercase" }}>
                  {g.group}
                </div>
              )}
              <FormGrid>
                {g.fields.map((f) => (
                  <CredentialInput
                    key={f.key}
                    field={f}
                    value={form.credEdits[f.key]}
                    configured={configuredKeys.includes(f.key)}
                    onChange={(v) => patch({ credEdits: { ...form.credEdits, [f.key]: v } })}
                  />
                ))}
              </FormGrid>
            </div>
          ))}
        </>
      )}
    </>
  );
}

function buildCreatePayload(form: FormState, kind: string) {
  return {
    merchantId: form.merchantId,
    name: form.name,
    kind,
    sandboxMode: form.sandboxMode,
    supportedMethods: form.methods,
    supportedRegions: form.regions,
    supportedCurrencies: form.currencies,
    supportsCrossBorder: form.crossBorder,
    weight: Number(form.weight) || 0,
    credentials: form.credEdits,
  };
}

// UpdateChannelRequest has no `kind` field — it's immutable after create —
// and its scalar fields are proto3 `optional`, so omitting one here (rather
// than sending its zero value) means "leave unchanged" server-side.
function buildUpdatePayload(form: FormState) {
  return {
    name: form.name,
    enabled: form.enabled,
    sandboxMode: form.sandboxMode,
    supportedMethods: form.methods,
    supportedRegions: form.regions,
    supportedCurrencies: form.currencies,
    supportsCrossBorder: form.crossBorder,
    weight: Number(form.weight) || 0,
    credentials: form.credEdits,
  };
}

// ---------------------------------------------------------------------------
// Page
// ---------------------------------------------------------------------------

export default function Channels({ lang }: { lang: Lang }) {
  const channels = useAsync((signal) => api.get<{ items?: Channel[] }>("/v1/channels", { signal }), []);
  const kinds = useAsync((signal) => api.get<{ items?: ChannelKindInfo[] }>("/v1/channel-kinds", { signal }), []);
  const rules = useAsync((signal) => api.get<{ items?: RoutingRule[] }>("/v1/routing-rules", { signal }), []);
  const merchants = useAsync((signal) => api.get<{ items?: Merchant[] }>("/v1/merchants?pageSize=200", { signal }), []);

  const kindList = kinds.data?.items ?? [];
  const kindByKey = useMemo(() => Object.fromEntries(kindList.map((k) => [k.kind, k])), [kindList]);
  const merchantList = merchants.data?.items ?? [];

  const [kind, setKind] = useState("");
  const [form, setForm] = useState<FormState>(emptyForm());
  const [err, setErr] = useState("");
  const [editing, setEditing] = useState<Channel | null>(null);

  // Seed the create form's defaults the first time kinds finish loading, and
  // whenever the admin switches kind.
  const onKindChange = (k: string) => {
    setKind(k);
    setForm((f) => formFromKindDefaults(kindByKey[k], f));
  };
  if (!kind && kindList.length > 0) {
    onKindChange(kindList[0].kind);
  }

  const refCount = (channelId: string) => (rules.data?.items ?? []).filter((r) => r.channelChain.includes(channelId)).length;

  const create = async (e: React.FormEvent) => {
    e.preventDefault();
    setErr("");
    try {
      await api.post("/v1/channels", buildCreatePayload(form, kind));
      setForm(formFromKindDefaults(kindByKey[kind], emptyForm()));
      channels.refresh();
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e));
    }
  };

  const toggleEnabled = async (ch: Channel) => {
    try {
      await api.put(`/v1/channels/${ch.id}`, { enabled: !ch.enabled });
      channels.refresh();
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e));
    }
  };

  const remove = async (ch: Channel) => {
    if (refCount(ch.id) > 0) return;
    if (!window.confirm(`${t("delete", lang)} "${ch.name}"?`)) return;
    try {
      await api.del(`/v1/channels/${ch.id}`);
      channels.refresh();
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e));
    }
  };

  return (
    <div>
      <Topbar eyebrow="payment-gateway" title={t("channels", lang)} />
      <Card>
        <form onSubmit={create}>
          <FormGrid>
            <Field label={t("channelKind", lang)}>
              <select value={kind} onChange={(e) => onKindChange(e.target.value)}>
                {kindList.map((k) => (
                  <option key={k.kind} value={k.kind}>
                    {k.displayName}
                  </option>
                ))}
              </select>
            </Field>
          </FormGrid>
          <ChannelFormBody lang={lang} form={form} setForm={setForm} kindInfo={kindByKey[kind]} merchants={merchantList} configuredKeys={[]} isEdit={false} />
          <div className="form-actions">
            <Button variant="primary" type="submit">
              {t("create", lang)}
            </Button>
          </div>
          <ErrorBanner message={err} />
        </form>
      </Card>
      <br />
      <ErrorBanner message={channels.error} />
      <TableWrap>
        {channels.loading ? (
          <TableSkeleton cols={8} />
        ) : !channels.data?.items?.length ? (
          <EmptyState label={t("noData", lang)} />
        ) : (
          <table>
            <thead>
              <tr>
                <th>{t("name", lang)}</th>
                <th>{t("channelKind", lang)}</th>
                <th>{t("supportedMethods", lang)}</th>
                <th>{t("mode", lang)}</th>
                <th>{t("health", lang)}</th>
                <th>{t("weight", lang)}</th>
                <th>{t("status", lang)}</th>
                <th>{t("routingRules", lang)}</th>
                <th>{t("actions", lang)}</th>
              </tr>
            </thead>
            <tbody>
              {channels.data.items.map((c) => {
                const refs = refCount(c.id);
                return (
                  <tr key={c.id}>
                    <td className="mono">{c.name}</td>
                    <td>{kindByKey[c.kind]?.displayName ?? c.kind}</td>
                    <td>{c.supportedMethods.map(methodLabel).join(", ")}</td>
                    <td>{c.sandboxMode ? <Pill tone="warn">sandbox</Pill> : <Pill tone="ok">live</Pill>}</td>
                    <td>
                      <Pill tone={c.breakerState === "open" ? "err" : c.breakerState === "half_open" ? "warn" : "ok"}>{c.breakerState || "closed"}</Pill>
                    </td>
                    <td>{c.weight}</td>
                    <td>{c.enabled ? <Pill tone="ok">{t("enabled", lang)}</Pill> : <Pill tone="muted">{t("disabled", lang)}</Pill>}</td>
                    <td>{refs}</td>
                    <td className="row-actions">
                      <Button size="sm" onClick={() => setEditing(c)}>
                        {t("edit", lang)}
                      </Button>
                      <Button size="sm" onClick={() => toggleEnabled(c)}>
                        {c.enabled ? t("disableAction", lang) : t("enableAction", lang)}
                      </Button>
                      <Button size="sm" variant="danger" disabled={refs > 0} title={refs > 0 ? t("usedByRulesHint", lang) : ""} onClick={() => remove(c)}>
                        {t("delete", lang)}
                      </Button>
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        )}
      </TableWrap>
      {editing && (
        <EditChannelModal
          lang={lang}
          channel={editing}
          kindInfo={kindByKey[editing.kind]}
          merchants={merchantList}
          onClose={() => setEditing(null)}
          onSaved={() => {
            setEditing(null);
            channels.refresh();
          }}
        />
      )}
    </div>
  );
}

function EditChannelModal({
  lang,
  channel,
  kindInfo,
  merchants,
  onClose,
  onSaved,
}: {
  lang: Lang;
  channel: Channel;
  kindInfo: ChannelKindInfo | undefined;
  merchants: Merchant[];
  onClose: () => void;
  onSaved: () => void;
}) {
  const [form, setForm] = useState<FormState>(formFromChannel(channel));
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  const webhookUrl = `${window.location.origin}/webhooks/${channel.id}`;
  const [copied, setCopied] = useState(false);

  const save = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setErr("");
    try {
      await api.put(`/v1/channels/${channel.id}`, buildUpdatePayload(form));
      onSaved();
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <Modal title={`${t("edit", lang)} — ${channel.name}`} onClose={onClose}>
      <form onSubmit={save}>
        <p className="muted" style={{ fontSize: 11.5 }}>
          {t("channelKind", lang)}: {kindInfo?.displayName ?? channel.kind}
        </p>
        <Field label={t("webhookUrl", lang)}>
          <div className="flex gap-2">
            <input value={webhookUrl} readOnly className="mono" />
            <Button
              type="button"
              size="sm"
              onClick={() => {
                navigator.clipboard.writeText(webhookUrl);
                setCopied(true);
                setTimeout(() => setCopied(false), 1500);
              }}
            >
              {copied ? t("copied", lang) : t("copy", lang)}
            </Button>
          </div>
        </Field>
        <ChannelFormBody
          lang={lang}
          form={form}
          setForm={setForm}
          kindInfo={kindInfo}
          merchants={merchants}
          configuredKeys={channel.configuredCredentialKeys ?? []}
          isEdit
        />
        {channel.credentialsUpdatedAt && (
          <p className="muted" style={{ fontSize: 11 }}>
            {t("credentialsUpdatedAt", lang)}: {channel.credentialsUpdatedAt}
          </p>
        )}
        <div className="form-actions">
          <Button variant="primary" type="submit" disabled={busy}>
            {t("save", lang)}
          </Button>
          <Button type="button" onClick={onClose}>
            {t("cancel", lang)}
          </Button>
        </div>
        <ErrorBanner message={err} />
      </form>
    </Modal>
  );
}
