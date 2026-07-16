import { useState } from "react";
import { api, useAsync, type AdminKey, type AdminKeyCreated } from "../api/client";
import { Button, Dialog, Drawer, DrawerFormFooter, EmptyState, ErrorBanner, Field, FormGrid, TableSkeleton, TableWrap, Toolbar, ToolbarSpacer } from "../components/ui";
import { IconKey, IconPlus } from "../components/icons";
import { t, type Lang } from "../i18n";

export default function AdminApiKeys({ lang }: { lang: Lang }) {
  const keys = useAsync((signal) => api.get<{ items?: AdminKey[] }>("/v1/admin-keys", { signal }), []);
  const [creating, setCreating] = useState(false);
  const [created, setCreated] = useState<AdminKeyCreated | null>(null);

  return (
    <>
      <div className="page-header">
        <h1 className="page-title">{t("adminKeysNav", lang)}</h1>
        <p className="page-description">{t("adminKeysPageDesc", lang)}</p>
      </div>
      <Toolbar>
        <ToolbarSpacer />
        <Button variant="primary" onClick={() => setCreating(true)}>
          <IconPlus width={14} height={14} />
          {t("create", lang)}
        </Button>
      </Toolbar>
      <ErrorBanner message={keys.error} />
      <TableWrap>
        {keys.loading ? (
          <TableSkeleton cols={3} />
        ) : !keys.data?.items?.length ? (
          <EmptyState
            icon={<IconKey width={22} height={22} />}
            title={t("noAdminKeysTitle", lang)}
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
                <th>{t("isPlatformAdmin", lang)}</th>
              </tr>
            </thead>
            <tbody>
              {keys.data.items.map((k) => (
                <tr key={k.id}>
                  <td>{k.name}</td>
                  <td className="mono">{k.prefix}</td>
                  <td>{k.isPlatformAdmin ? "yes" : "no"}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </TableWrap>

      <CreateAdminKeyDrawer
        lang={lang}
        open={creating}
        onClose={() => setCreating(false)}
        onCreated={(res) => {
          setCreating(false);
          setCreated(res);
          keys.refresh();
        }}
      />

      <Dialog open={created !== null} onClose={() => setCreated(null)} title={t("adminKeysNav", lang)}>
        <p>{t("secretShownOnce", lang)}</p>
        <div className="mono-block">{created?.secret}</div>
        <div className="form-actions">
          <Button onClick={() => created && navigator.clipboard.writeText(created.secret)}>{t("copy", lang)}</Button>
        </div>
      </Dialog>
    </>
  );
}

function CreateAdminKeyDrawer({
  lang,
  open,
  onClose,
  onCreated,
}: {
  lang: Lang;
  open: boolean;
  onClose: () => void;
  onCreated: (res: AdminKeyCreated) => void;
}) {
  const [name, setName] = useState("");
  const [isPlatformAdmin, setIsPlatformAdmin] = useState(true);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setErr("");
    setBusy(true);
    try {
      const res = await api.post<AdminKeyCreated>("/v1/admin-keys", { name, isPlatformAdmin });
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
      subtitle={t("adminKeysNav", lang)}
      footer={<DrawerFormFooter formId="create-admin-key-form" busy={busy} onCancel={onClose} submitLabel={t("create", lang)} cancelLabel={t("cancel", lang)} />}
    >
      <form id="create-admin-key-form" onSubmit={submit}>
        <FormGrid>
          <Field label={t("name", lang)}>
            <input value={name} onChange={(e) => setName(e.target.value)} required />
          </Field>
        </FormGrid>
        <br />
        <label className="checkbox">
          <input type="checkbox" checked={isPlatformAdmin} onChange={(e) => setIsPlatformAdmin(e.target.checked)} />
          {t("isPlatformAdmin", lang)}
        </label>
        <ErrorBanner message={err} />
      </form>
    </Drawer>
  );
}
