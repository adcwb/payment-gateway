import { useState } from "react";
import { api, useAsync, type APIKey, type APIKeyCreated, type Merchant } from "../api/client";
import { Button, Card, EmptyState, ErrorBanner, Field, FormGrid, Modal, TableSkeleton, TableWrap, Topbar } from "../components/ui";
import { t, type Lang } from "../i18n";

export default function ApiKeys({ lang }: { lang: Lang }) {
  const merchants = useAsync((signal) => api.get<{ items?: Merchant[] }>("/v1/merchants?pageSize=100", { signal }), []);
  const [merchantId, setMerchantId] = useState("");
  const keys = useAsync(
    (signal) => api.get<{ items?: APIKey[] }>(`/v1/api-keys${merchantId ? `?merchantId=${merchantId}` : ""}`, { signal }),
    [merchantId],
  );
  const [name, setName] = useState("");
  const [created, setCreated] = useState<APIKeyCreated | null>(null);
  const [err, setErr] = useState("");

  const create = async (e: React.FormEvent) => {
    e.preventDefault();
    setErr("");
    if (!merchantId) {
      setErr("Select a merchant first");
      return;
    }
    try {
      const res = await api.post<APIKeyCreated>("/v1/api-keys", { merchantId, name });
      setCreated(res);
      setName("");
      keys.refresh();
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e));
    }
  };

  const revoke = async (id: string) => {
    await api.post(`/v1/api-keys/${id}/revoke`);
    keys.refresh();
  };

  return (
    <div>
      <Topbar eyebrow="payment-gateway" title={t("apiKeys", lang)} />
      <Card>
        <form onSubmit={create}>
          <FormGrid>
            <Field label={t("merchantId", lang)}>
              <select value={merchantId} onChange={(e) => setMerchantId(e.target.value)} required>
                <option value="">—</option>
                {merchants.data?.items?.map((m) => (
                  <option key={m.id} value={m.id}>
                    {m.name}
                  </option>
                ))}
              </select>
            </Field>
            <Field label={t("name", lang)}>
              <input value={name} onChange={(e) => setName(e.target.value)} required />
            </Field>
          </FormGrid>
          <div className="form-actions">
            <Button variant="primary" type="submit">
              {t("create", lang)}
            </Button>
          </div>
          <ErrorBanner message={err} />
        </form>
      </Card>
      <br />
      <ErrorBanner message={keys.error} />
      <TableWrap>
        {keys.loading ? (
          <TableSkeleton cols={5} />
        ) : !keys.data?.items?.length ? (
          <EmptyState label={t("noData", lang)} />
        ) : (
          <table>
            <thead>
              <tr>
                <th>{t("name", lang)}</th>
                <th>{t("keyPrefix", lang)}</th>
                <th>{t("status", lang)}</th>
                <th>{t("lastUsed", lang)}</th>
                <th>{t("actions", lang)}</th>
              </tr>
            </thead>
            <tbody>
              {keys.data.items.map((k) => (
                <tr key={k.id}>
                  <td>{k.name}</td>
                  <td className="mono">{k.prefix}</td>
                  <td>{k.enabled ? t("enabled", lang) : t("disabled", lang)}</td>
                  <td>{k.lastUsedAt || "-"}</td>
                  <td className="row-actions">
                    {k.enabled && (
                      <Button size="sm" variant="danger" onClick={() => revoke(k.id)}>
                        {t("revoke", lang)}
                      </Button>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </TableWrap>
      {created && (
        <Modal title={t("apiKeys", lang)} onClose={() => setCreated(null)}>
          <p>{t("secretShownOnce", lang)}</p>
          <div className="mono-block">{created.secret}</div>
          <div className="form-actions">
            <Button onClick={() => navigator.clipboard.writeText(created.secret)}>{t("copy", lang)}</Button>
          </div>
        </Modal>
      )}
    </div>
  );
}
