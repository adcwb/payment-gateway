import { useState } from "react";
import { api, useAsync, type APIKey, type APIKeyCreated, type Merchant } from "../api/client";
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
import { IconKey, IconPlus } from "../components/icons";
import { t, type Lang } from "../i18n";

export default function ApiKeys({ lang }: { lang: Lang }) {
  const merchants = useAsync((signal) => api.get<{ items?: Merchant[] }>("/v1/merchants?pageSize=100", { signal }), []);
  const [merchantId, setMerchantId] = useState("");
  const keys = useAsync(
    (signal) => api.get<{ items?: APIKey[] }>(`/v1/api-keys${merchantId ? `?merchantId=${merchantId}` : ""}`, { signal }),
    [merchantId],
  );
  const [creating, setCreating] = useState(false);
  const [created, setCreated] = useState<APIKeyCreated | null>(null);
  const [revoking, setRevoking] = useState<APIKey | null>(null);
  const latchedRevoking = useLatched(revoking);
  const toast = useToast();

  const revoke = async () => {
    if (!revoking) return;
    try {
      await api.post(`/v1/api-keys/${revoking.id}/revoke`);
      toast.success(t("savedSuccess", lang));
      setRevoking(null);
      keys.refresh();
    } catch (e) {
      toast.error(e instanceof Error ? e.message : String(e));
    }
  };

  return (
    <>
      <div className="page-header">
        <h1 className="page-title">{t("apiKeys", lang)}</h1>
        <p className="page-description">{t("apiKeysDesc", lang)}</p>
      </div>
      <Toolbar>
        <select value={merchantId} onChange={(e) => setMerchantId(e.target.value)}>
          <option value="">{t("allMerchants", lang)}</option>
          {merchants.data?.items?.map((m) => (
            <option key={m.id} value={m.id}>
              {m.name}
            </option>
          ))}
        </select>
        <ToolbarSpacer />
        <Button variant="primary" onClick={() => setCreating(true)}>
          <IconPlus width={14} height={14} />
          {t("create", lang)}
        </Button>
      </Toolbar>
      <ErrorBanner message={keys.error} />
      <TableWrap>
        {keys.loading ? (
          <TableSkeleton cols={5} />
        ) : !keys.data?.items?.length ? (
          <EmptyState
            icon={<IconKey width={22} height={22} />}
            title={t("noApiKeysTitle", lang)}
            description={t("noApiKeysDesc", lang)}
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
                <th>{t("keyPrefix", lang)}</th>
                <th>{t("status", lang)}</th>
                <th>{t("lastUsed", lang)}</th>
                <th />
              </tr>
            </thead>
            <tbody>
              {keys.data.items.map((k) => (
                <tr key={k.id}>
                  <td>{k.name}</td>
                  <td className="mono">{k.prefix}</td>
                  <td>{k.enabled ? <Badge tone="ok">{t("enabled", lang)}</Badge> : <Badge tone="muted">{t("disabled", lang)}</Badge>}</td>
                  <td>{k.lastUsedAt || "-"}</td>
                  <td className="row-actions">
                    {k.enabled && (
                      <Button size="sm" variant="destructive" onClick={() => setRevoking(k)}>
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

      <CreateApiKeyDrawer
        lang={lang}
        open={creating}
        merchants={merchants.data?.items ?? []}
        onClose={() => setCreating(false)}
        onCreated={(res) => {
          setCreating(false);
          setCreated(res);
          keys.refresh();
        }}
      />

      <Dialog
        open={revoking !== null}
        onClose={() => setRevoking(null)}
        title={t("confirmDeleteTitle", lang)}
        footer={
          <>
            <Button variant="destructive" onClick={revoke}>
              {t("revoke", lang)}
            </Button>
            <Button onClick={() => setRevoking(null)}>{t("cancel", lang)}</Button>
          </>
        }
      >
        <p className="muted">
          {latchedRevoking?.name} — {t("confirmRevoke", lang)}
        </p>
      </Dialog>

      <Dialog open={created !== null} onClose={() => setCreated(null)} title={t("apiKeys", lang)}>
        <p>{t("secretShownOnce", lang)}</p>
        <div className="mono-block">{created?.secret}</div>
        <div className="form-actions">
          <Button onClick={() => created && navigator.clipboard.writeText(created.secret)}>{t("copy", lang)}</Button>
        </div>
      </Dialog>
    </>
  );
}

function CreateApiKeyDrawer({
  lang,
  open,
  merchants,
  onClose,
  onCreated,
}: {
  lang: Lang;
  open: boolean;
  merchants: Merchant[];
  onClose: () => void;
  onCreated: (res: APIKeyCreated) => void;
}) {
  const [merchantId, setMerchantId] = useState("");
  const [name, setName] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setErr("");
    if (!merchantId) {
      setErr("Select a merchant first");
      return;
    }
    setBusy(true);
    try {
      const res = await api.post<APIKeyCreated>("/v1/api-keys", { merchantId, name });
      setName("");
      onCreated(res);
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
      subtitle={t("apiKeys", lang)}
      footer={<DrawerFormFooter formId="create-key-form" busy={busy} onCancel={onClose} submitLabel={t("create", lang)} cancelLabel={t("cancel", lang)} />}
    >
      <form id="create-key-form" onSubmit={submit}>
        <FormGrid>
          <Field label={t("merchantId", lang)}>
            <select value={merchantId} onChange={(e) => setMerchantId(e.target.value)} required>
              <option value="">—</option>
              {merchants.map((m) => (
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
        <ErrorBanner message={err} />
      </form>
    </Drawer>
  );
}
