import { useState } from "react";
import { api, useAsync, type Merchant, type Store } from "../api/client";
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
  Menu,
  MenuItem,
  TableSkeleton,
  TableWrap,
  Toolbar,
  ToolbarSearch,
  ToolbarSpacer,
  useLatched,
  useToast,
} from "../components/ui";
import { IconMerchants, IconMore, IconPlus } from "../components/icons";
import { t, type Lang } from "../i18n";

export default function Merchants({ lang }: { lang: Lang }) {
  const merchants = useAsync((signal) => api.get<{ items?: Merchant[]; total?: number }>("/v1/merchants?pageSize=100", { signal }), []);
  const toast = useToast();

  const [query, setQuery] = useState("");
  const [creating, setCreating] = useState(false);
  const [storesFor, setStoresFor] = useState<Merchant | null>(null);
  const [deleting, setDeleting] = useState<Merchant | null>(null);
  const latchedStoresFor = useLatched(storesFor);
  const latchedDeleting = useLatched(deleting);

  const filtered = (merchants.data?.items ?? []).filter((m) => m.name.toLowerCase().includes(query.trim().toLowerCase()));

  const toggleEnabled = async (m: Merchant) => {
    try {
      await api.put(`/v1/merchants/${m.id}`, { enabled: !m.enabled });
      merchants.refresh();
    } catch (e) {
      toast.error(e instanceof Error ? e.message : String(e));
    }
  };

  const confirmDelete = async () => {
    if (!deleting) return;
    try {
      await api.del(`/v1/merchants/${deleting.id}`);
      toast.success(t("deletedSuccess", lang));
      setDeleting(null);
      merchants.refresh();
    } catch (e) {
      toast.error(e instanceof Error ? e.message : String(e));
    }
  };

  return (
    <>
      <div className="page-header">
        <h1 className="page-title">{t("merchants", lang)}</h1>
        <p className="page-description">{t("merchantsDesc", lang)}</p>
      </div>
      <Toolbar>
        <ToolbarSearch value={query} onChange={setQuery} placeholder={t("searchPlaceholder", lang)} />
        <ToolbarSpacer />
        <Button variant="primary" onClick={() => setCreating(true)}>
          <IconPlus width={14} height={14} />
          {t("create", lang)}
        </Button>
      </Toolbar>
      <ErrorBanner message={merchants.error} />
      <TableWrap>
        {merchants.loading ? (
          <TableSkeleton cols={5} />
        ) : !filtered.length ? (
          <EmptyState
            icon={<IconMerchants width={22} height={22} />}
            title={t("noMerchantsTitle", lang)}
            description={t("noMerchantsDesc", lang)}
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
                <th>{t("name", lang)}</th>
                <th>{t("defaultCountry", lang)}</th>
                <th>{t("defaultCurrency", lang)}</th>
                <th>{t("status", lang)}</th>
                <th />
              </tr>
            </thead>
            <tbody>
              {filtered.map((m) => (
                <tr key={m.id}>
                  <td className="mono">{m.name}</td>
                  <td>{m.defaultCountry}</td>
                  <td>{m.defaultCurrency}</td>
                  <td>{m.enabled ? <Badge tone="ok">{t("enabled", lang)}</Badge> : <Badge tone="muted">{t("disabled", lang)}</Badge>}</td>
                  <td>
                    <div className="row-actions">
                      <Menu
                        trigger={({ onClick }) => (
                          <Button variant="ghost" size="icon" onClick={onClick} aria-label={t("actions", lang)}>
                            <IconMore width={16} height={16} />
                          </Button>
                        )}
                      >
                        <MenuItem onClick={() => setStoresFor(m)}>{t("stores", lang)}</MenuItem>
                        <MenuItem onClick={() => toggleEnabled(m)}>{m.enabled ? t("disableAction", lang) : t("enableAction", lang)}</MenuItem>
                        <MenuItem destructive onClick={() => setDeleting(m)}>
                          {t("delete", lang)}
                        </MenuItem>
                      </Menu>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </TableWrap>

      <CreateMerchantDrawer
        lang={lang}
        open={creating}
        onClose={() => setCreating(false)}
        onCreated={() => {
          setCreating(false);
          merchants.refresh();
          toast.success(t("createdSuccess", lang));
        }}
      />

      <StoresDrawer lang={lang} open={storesFor !== null} merchant={latchedStoresFor} onClose={() => setStoresFor(null)} />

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
          {latchedDeleting?.name} — {t("confirmDeleteMerchant", lang)}
        </p>
      </Dialog>
    </>
  );
}

function CreateMerchantDrawer({ lang, open, onClose, onCreated }: { lang: Lang; open: boolean; onClose: () => void; onCreated: () => void }) {
  const [name, setName] = useState("");
  const [country, setCountry] = useState("US");
  const [currency, setCurrency] = useState("USD");
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState("");

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setErr("");
    try {
      await api.post<Merchant>("/v1/merchants", { name, defaultCountry: country, defaultCurrency: currency });
      setName("");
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
      subtitle={t("merchants", lang)}
      footer={<DrawerFormFooter formId="create-merchant-form" busy={busy} onCancel={onClose} submitLabel={t("create", lang)} cancelLabel={t("cancel", lang)} />}
    >
      <form id="create-merchant-form" onSubmit={submit}>
        <FormGrid>
          <Field label={t("name", lang)}>
            <input value={name} onChange={(e) => setName(e.target.value)} required autoFocus />
          </Field>
          <Field label={t("defaultCountry", lang)}>
            <input value={country} onChange={(e) => setCountry(e.target.value.toUpperCase())} maxLength={2} required />
          </Field>
          <Field label={t("defaultCurrency", lang)}>
            <input value={currency} onChange={(e) => setCurrency(e.target.value.toUpperCase())} maxLength={3} required />
          </Field>
        </FormGrid>
        <ErrorBanner message={err} />
      </form>
    </Drawer>
  );
}

function StoresDrawer({ lang, open, merchant, onClose }: { lang: Lang; open: boolean; merchant: Merchant | null; onClose: () => void }) {
  const stores = useAsync(
    (signal) => api.get<{ items?: Store[] }>(`/v1/stores?merchantId=${merchant!.id}`, { signal }),
    [merchant?.id],
    { skip: !merchant },
  );
  const [name, setName] = useState("");
  const [country, setCountry] = useState("");
  const [err, setErr] = useState("");

  const create = async (e: React.FormEvent) => {
    e.preventDefault();
    setErr("");
    try {
      await api.post<Store>("/v1/stores", { merchantId: merchant!.id, name, country });
      setName("");
      setCountry("");
      stores.refresh();
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e));
    }
  };

  if (!merchant) return <Drawer open={open} onClose={onClose} title={t("stores", lang)}>{null}</Drawer>;

  return (
    <Drawer open={open} onClose={onClose} title={t("stores", lang)} subtitle={merchant.name}>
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
        <ErrorBanner message={err} />
      </form>
      <br />
      {!stores.data?.items?.length ? (
        <EmptyState title={t("noStoresTitle", lang)} />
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
    </Drawer>
  );
}
