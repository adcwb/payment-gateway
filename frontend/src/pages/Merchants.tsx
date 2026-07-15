import { useState } from "react";
import { api, useAsync, type Merchant, type Store } from "../api/client";
import { Button, Card, EmptyState, ErrorBanner, Field, FormGrid, TableSkeleton, TableWrap, Topbar } from "../components/ui";
import { t, type Lang } from "../i18n";

export default function Merchants({ lang }: { lang: Lang }) {
  const merchants = useAsync(
    (signal) => api.get<{ items?: Merchant[]; total?: number }>("/v1/merchants?pageSize=100", { signal }),
    [],
  );
  const [name, setName] = useState("");
  const [country, setCountry] = useState("US");
  const [currency, setCurrency] = useState("USD");
  const [creating, setCreating] = useState(false);
  const [createErr, setCreateErr] = useState("");
  const [selected, setSelected] = useState<Merchant | null>(null);

  const create = async (e: React.FormEvent) => {
    e.preventDefault();
    setCreating(true);
    setCreateErr("");
    try {
      await api.post<Merchant>("/v1/merchants", { name, defaultCountry: country, defaultCurrency: currency });
      setName("");
      merchants.refresh();
    } catch (e) {
      setCreateErr(e instanceof Error ? e.message : String(e));
    } finally {
      setCreating(false);
    }
  };

  const toggleEnabled = async (m: Merchant) => {
    await api.put(`/v1/merchants/${m.id}`, { enabled: !m.enabled });
    merchants.refresh();
  };

  const remove = async (m: Merchant) => {
    await api.del(`/v1/merchants/${m.id}`);
    merchants.refresh();
  };

  return (
    <div>
      <Topbar eyebrow="payment-gateway" title={t("merchants", lang)} />
      <Card>
        <h2 style={{ fontSize: 15 }}>{t("create", lang)}</h2>
        <form onSubmit={create}>
          <FormGrid>
            <Field label={t("name", lang)}>
              <input value={name} onChange={(e) => setName(e.target.value)} required />
            </Field>
            <Field label={t("defaultCountry", lang)}>
              <input value={country} onChange={(e) => setCountry(e.target.value.toUpperCase())} maxLength={2} required />
            </Field>
            <Field label={t("defaultCurrency", lang)}>
              <input value={currency} onChange={(e) => setCurrency(e.target.value.toUpperCase())} maxLength={3} required />
            </Field>
          </FormGrid>
          <div className="form-actions">
            <Button variant="primary" type="submit" disabled={creating}>
              {t("create", lang)}
            </Button>
          </div>
          <ErrorBanner message={createErr} />
        </form>
      </Card>
      <br />
      <ErrorBanner message={merchants.error} />
      <TableWrap>
        {merchants.loading ? (
          <TableSkeleton cols={5} />
        ) : !merchants.data?.items?.length ? (
          <EmptyState label={t("noData", lang)} />
        ) : (
          <table>
            <thead>
              <tr>
                <th>{t("name", lang)}</th>
                <th>{t("defaultCountry", lang)}</th>
                <th>{t("defaultCurrency", lang)}</th>
                <th>{t("status", lang)}</th>
                <th>{t("actions", lang)}</th>
              </tr>
            </thead>
            <tbody>
              {merchants.data.items.map((m) => (
                <tr key={m.id}>
                  <td className="mono">{m.name}</td>
                  <td>{m.defaultCountry}</td>
                  <td>{m.defaultCurrency}</td>
                  <td>{m.enabled ? t("enabled", lang) : t("disabled", lang)}</td>
                  <td className="row-actions">
                    <Button size="sm" onClick={() => setSelected(m)}>
                      {t("stores", lang)}
                    </Button>
                    <Button size="sm" variant={m.enabled ? "danger" : "default"} onClick={() => toggleEnabled(m)}>
                      {m.enabled ? t("disableAction", lang) : t("enableAction", lang)}
                    </Button>
                    <Button size="sm" variant="danger" onClick={() => remove(m)}>
                      {t("delete", lang)}
                    </Button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </TableWrap>
      {selected && <StoresPanel lang={lang} merchant={selected} onClose={() => setSelected(null)} />}
    </div>
  );
}

function StoresPanel({ lang, merchant, onClose }: { lang: Lang; merchant: Merchant; onClose: () => void }) {
  const stores = useAsync((signal) => api.get<{ items?: Store[] }>(`/v1/stores?merchantId=${merchant.id}`, { signal }), [merchant.id]);
  const [name, setName] = useState("");
  const [country, setCountry] = useState("");

  const create = async (e: React.FormEvent) => {
    e.preventDefault();
    await api.post<Store>("/v1/stores", { merchantId: merchant.id, name, country });
    setName("");
    stores.refresh();
  };

  return (
    <Card style={{ marginTop: 16 }}>
      <div className="flex between items-center">
        <h2 style={{ fontSize: 15 }}>
          {t("stores", lang)} — {merchant.name}
        </h2>
        <Button size="sm" onClick={onClose}>
          {t("close", lang)}
        </Button>
      </div>
      <form onSubmit={create}>
        <FormGrid>
          <Field label={t("storeName", lang)}>
            <input value={name} onChange={(e) => setName(e.target.value)} required />
          </Field>
          <Field label={t("country", lang)}>
            <input value={country} onChange={(e) => setCountry(e.target.value.toUpperCase())} maxLength={2} placeholder={merchant.defaultCountry} />
          </Field>
        </FormGrid>
        <div className="form-actions">
          <Button variant="primary" type="submit">
            {t("create", lang)}
          </Button>
        </div>
      </form>
      <br />
      {!stores.data?.items?.length ? (
        <EmptyState label={t("noData", lang)} />
      ) : (
        <table>
          <thead>
            <tr>
              <th>{t("storeName", lang)}</th>
              <th>{t("country", lang)}</th>
            </tr>
          </thead>
          <tbody>
            {stores.data.items.map((s) => (
              <tr key={s.id}>
                <td className="mono">{s.name}</td>
                <td>{s.country || merchant.defaultCountry}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </Card>
  );
}
