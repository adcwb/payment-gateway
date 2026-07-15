import { useState } from "react";
import { api, useAsync, type Channel, type CrossBorderScope, type Merchant, type MethodType, type RoutingRule } from "../api/client";
import { Button, Card, EmptyState, ErrorBanner, Field, FormGrid, Pill, TableSkeleton, TableWrap, Topbar } from "../components/ui";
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

  const [merchantId, setMerchantId] = useState("");
  const [region, setRegion] = useState("*");
  const [methodType, setMethodType] = useState<MethodType>("METHOD_TYPE_CARD");
  const [scope, setScope] = useState<CrossBorderScope>("CROSS_BORDER_SCOPE_ANY");
  const [chain, setChain] = useState<string[]>([]);
  const [priority, setPriority] = useState(0);
  const [err, setErr] = useState("");

  const toggleChannel = (id: string) => {
    setChain((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]));
  };

  const create = async (e: React.FormEvent) => {
    e.preventDefault();
    setErr("");
    if (chain.length === 0) {
      setErr("Select at least one channel for the fallback chain");
      return;
    }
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
      rules.refresh();
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e));
    }
  };

  const remove = async (id: string) => {
    await api.del(`/v1/routing-rules/${id}`);
    rules.refresh();
  };

  const channelName = (id: string) => channels.data?.items?.find((c) => c.id === id)?.name ?? id;

  return (
    <div>
      <Topbar eyebrow="payment-gateway" title={t("routingRules", lang)} />
      <Card>
        <form onSubmit={create}>
          <FormGrid>
            <Field label={t("merchantId", lang)}>
              <select value={merchantId} onChange={(e) => setMerchantId(e.target.value)}>
                <option value="">{t("platformLevel", lang)}</option>
                {(merchants.data?.items ?? []).map((m) => (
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
          <div className="flex gap-2" style={{ flexWrap: "wrap", marginTop: 6 }}>
            {channels.data?.items?.map((c) => (
              <label key={c.id} className="checkbox">
                <input type="checkbox" checked={chain.includes(c.id)} onChange={() => toggleChannel(c.id)} />
                {c.name} {c.sandboxMode ? <Pill tone="warn">sandbox</Pill> : <Pill tone="ok">live</Pill>}
              </label>
            ))}
          </div>
          {chain.length > 0 && (
            <p className="muted" style={{ fontSize: 11.5 }}>
              {t("channelChain", lang)}: {chain.map(channelName).join(" → ")}
            </p>
          )}
          <div className="form-actions">
            <Button variant="primary" type="submit">
              {t("create", lang)}
            </Button>
          </div>
          <ErrorBanner message={err} />
        </form>
      </Card>
      <br />
      <ErrorBanner message={rules.error} />
      <TableWrap>
        {rules.loading ? (
          <TableSkeleton cols={6} />
        ) : !rules.data?.items?.length ? (
          <EmptyState label={t("noData", lang)} />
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
                <th>{t("actions", lang)}</th>
              </tr>
            </thead>
            <tbody>
              {rules.data.items.map((r) => (
                <tr key={r.id}>
                  <td className="mono">{merchants.data?.items?.find((m) => m.id === r.merchantId)?.name ?? t("platformLevel", lang)}</td>
                  <td className="mono">{r.region}</td>
                  <td>{r.methodType.replace("METHOD_TYPE_", "")}</td>
                  <td>{r.crossBorderScope.replace("CROSS_BORDER_SCOPE_", "")}</td>
                  <td>{r.channelChain.map(channelName).join(" → ")}</td>
                  <td>{r.priority}</td>
                  <td className="row-actions">
                    <Button size="sm" variant="danger" onClick={() => remove(r.id)}>
                      {t("delete", lang)}
                    </Button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </TableWrap>
    </div>
  );
}
