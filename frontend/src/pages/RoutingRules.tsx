import { useState } from "react";
import { api, useAsync, type Channel, type CrossBorderScope, type Merchant, type MethodType, type RoutingRule } from "../api/client";
import {
  Badge,
  Button,
  Dialog,
  Drawer,
  DrawerFormFooter,
  EmptyState,
  ErrorBanner,
  Field,
  FormGrid,
  TableSkeleton,
  TableWrap,
  Toolbar,
  ToolbarSpacer,
  useLatched,
  useToast,
} from "../components/ui";
import { IconChevronRight, IconPlus, IconRouting } from "../components/icons";
import { t, type Lang } from "../i18n";

const METHODS: MethodType[] = [
  "METHOD_TYPE_CARD",
  "METHOD_TYPE_APPLE_PAY",
  "METHOD_TYPE_GOOGLE_PAY",
  "METHOD_TYPE_ALIPAY",
  "METHOD_TYPE_WECHAT_PAY",
  "METHOD_TYPE_PAYPAL",
  "METHOD_TYPE_CRYPTO",
];

const SCOPES: CrossBorderScope[] = ["CROSS_BORDER_SCOPE_ANY", "CROSS_BORDER_SCOPE_DOMESTIC_ONLY", "CROSS_BORDER_SCOPE_CROSS_BORDER_ONLY"];

export default function RoutingRules({ lang }: { lang: Lang }) {
  const rules = useAsync((signal) => api.get<{ items?: RoutingRule[] }>("/v1/routing-rules", { signal }), []);
  const channels = useAsync((signal) => api.get<{ items?: Channel[] }>("/v1/channels", { signal }), []);
  const merchants = useAsync((signal) => api.get<{ items?: Merchant[] }>("/v1/merchants?pageSize=200", { signal }), []);
  const toast = useToast();

  const [creating, setCreating] = useState(false);
  const [deleting, setDeleting] = useState<RoutingRule | null>(null);
  const latchedDeleting = useLatched(deleting);

  const channelName = (id: string) => channels.data?.items?.find((c) => c.id === id)?.name ?? id;

  const confirmDelete = async () => {
    if (!deleting) return;
    try {
      await api.del(`/v1/routing-rules/${deleting.id}`);
      toast.success(t("deletedSuccess", lang));
      setDeleting(null);
      rules.refresh();
    } catch (e) {
      toast.error(e instanceof Error ? e.message : String(e));
    }
  };

  return (
    <>
      <div className="page-header">
        <h1 className="page-title">{t("routingRules", lang)}</h1>
        <p className="page-description">{t("routingRulesDesc", lang)}</p>
      </div>
      <Toolbar>
        <ToolbarSpacer />
        <Button variant="primary" onClick={() => setCreating(true)}>
          <IconPlus width={14} height={14} />
          {t("create", lang)}
        </Button>
      </Toolbar>
      <ErrorBanner message={rules.error} />
      <TableWrap>
        {rules.loading ? (
          <TableSkeleton cols={6} />
        ) : !rules.data?.items?.length ? (
          <EmptyState
            icon={<IconRouting width={22} height={22} />}
            title={t("noRulesTitle", lang)}
            description={t("noRulesDesc", lang)}
            primaryAction={
              <Button variant="primary" size="sm" onClick={() => setCreating(true)}>
                {t("create", lang)}
              </Button>
            }
          />
        ) : (
          <table>
            <thead>
              <tr>
                <th>{t("merchantId", lang)}</th>
                <th>{t("region", lang)}</th>
                <th>{t("methodType", lang)}</th>
                <th>{t("crossBorderScope", lang)}</th>
                <th>{t("channelChain", lang)}</th>
                <th>{t("priority", lang)}</th>
                <th />
              </tr>
            </thead>
            <tbody>
              {rules.data.items.map((r) => (
                <tr key={r.id}>
                  <td className="mono">{merchants.data?.items?.find((m) => m.id === r.merchantId)?.name ?? t("platformLevel", lang)}</td>
                  <td className="mono">{r.region}</td>
                  <td>{r.methodType.replace("METHOD_TYPE_", "")}</td>
                  <td>{r.crossBorderScope.replace("CROSS_BORDER_SCOPE_", "")}</td>
                  <td>
                    <span className="chain-badges">
                      {r.channelChain.map((id, i) => (
                        <span key={id} className="flex items-center gap-1">
                          {i > 0 && <IconChevronRight className="chain-arrow" width={12} height={12} />}
                          <Badge tone="muted">{channelName(id)}</Badge>
                        </span>
                      ))}
                    </span>
                  </td>
                  <td className="mono">{r.priority}</td>
                  <td className="row-actions">
                    <Button size="sm" variant="destructive" onClick={() => setDeleting(r)}>
                      {t("delete", lang)}
                    </Button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </TableWrap>

      <CreateRuleDrawer
        lang={lang}
        open={creating}
        channels={channels.data?.items ?? []}
        merchants={merchants.data?.items ?? []}
        onClose={() => setCreating(false)}
        onCreated={() => {
          setCreating(false);
          rules.refresh();
          toast.success(t("createdSuccess", lang));
        }}
      />

      <Dialog
        open={deleting !== null}
        onClose={() => setDeleting(null)}
        title={t("confirmDeleteTitle", lang)}
        footer={
          <>
            <Button variant="destructive" onClick={confirmDelete}>
              {t("delete", lang)}
            </Button>
            <Button onClick={() => setDeleting(null)}>{t("cancel", lang)}</Button>
          </>
        }
      >
        <p className="muted">
          {latchedDeleting && `${latchedDeleting.region} · ${latchedDeleting.methodType.replace("METHOD_TYPE_", "")}`}
        </p>
      </Dialog>
    </>
  );
}

function CreateRuleDrawer({
  lang,
  open,
  channels,
  merchants,
  onClose,
  onCreated,
}: {
  lang: Lang;
  open: boolean;
  channels: Channel[];
  merchants: Merchant[];
  onClose: () => void;
  onCreated: () => void;
}) {
  const [merchantId, setMerchantId] = useState("");
  const [region, setRegion] = useState("*");
  const [methodType, setMethodType] = useState<MethodType>("METHOD_TYPE_CARD");
  const [scope, setScope] = useState<CrossBorderScope>("CROSS_BORDER_SCOPE_ANY");
  const [chain, setChain] = useState<string[]>([]);
  const [priority, setPriority] = useState(0);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  const toggleChannel = (id: string) => {
    setChain((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]));
  };
  const channelName = (id: string) => channels.find((c) => c.id === id)?.name ?? id;

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setErr("");
    if (chain.length === 0) {
      setErr("Select at least one channel for the fallback chain");
      return;
    }
    setBusy(true);
    try {
      await api.post("/v1/routing-rules", {
        merchantId,
        region,
        methodType,
        crossBorderScope: scope,
        channelChain: chain,
        priority,
      });
      setChain([]);
      onCreated();
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <Drawer
      open={open}
      onClose={onClose}
      title={t("create", lang)}
      subtitle={t("routingRules", lang)}
      footer={<DrawerFormFooter formId="create-rule-form" busy={busy} onCancel={onClose} submitLabel={t("create", lang)} cancelLabel={t("cancel", lang)} />}
    >
      <form id="create-rule-form" onSubmit={submit}>
        <FormGrid>
          <Field label={t("merchantId", lang)}>
            <select value={merchantId} onChange={(e) => setMerchantId(e.target.value)}>
              <option value="">{t("platformLevel", lang)}</option>
              {merchants.map((m) => (
                <option key={m.id} value={m.id}>
                  {m.name}
                </option>
              ))}
            </select>
          </Field>
          <Field label={t("region", lang)}>
            <input value={region} onChange={(e) => setRegion(e.target.value.toUpperCase())} placeholder="US, CN, or *" />
          </Field>
          <Field label={t("methodType", lang)}>
            <select value={methodType} onChange={(e) => setMethodType(e.target.value as MethodType)}>
              {METHODS.map((m) => (
                <option key={m} value={m}>
                  {m.replace("METHOD_TYPE_", "")}
                </option>
              ))}
            </select>
          </Field>
          <Field label={t("crossBorderScope", lang)}>
            <select value={scope} onChange={(e) => setScope(e.target.value as CrossBorderScope)}>
              {SCOPES.map((s) => (
                <option key={s} value={s}>
                  {s.replace("CROSS_BORDER_SCOPE_", "")}
                </option>
              ))}
            </select>
          </Field>
          <Field label={t("priority", lang)}>
            <input type="number" value={priority} onChange={(e) => setPriority(Number(e.target.value))} />
          </Field>
        </FormGrid>
        <br />
        <div className="field-label">{t("channelChain", lang)}</div>
        <div className="flex gap-2 wrap" style={{ marginTop: 6 }}>
          {channels.map((c) => (
            <label key={c.id} className="checkbox">
              <input type="checkbox" checked={chain.includes(c.id)} onChange={() => toggleChannel(c.id)} />
              {c.name} {c.sandboxMode ? <Badge tone="warn">sandbox</Badge> : <Badge tone="ok">live</Badge>}
            </label>
          ))}
        </div>
        {chain.length > 0 && (
          <p className="muted" style={{ fontSize: 11.5 }}>
            {t("channelChain", lang)}: {chain.map(channelName).join(" → ")}
          </p>
        )}
        <ErrorBanner message={err} />
      </form>
    </Drawer>
  );
}
