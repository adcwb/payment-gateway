import { useState } from "react";
import { api, useAsync, type AdminUser } from "../api/client";
import { Button, Drawer, DrawerFormFooter, EmptyState, ErrorBanner, Field, FormGrid, TableSkeleton, TableWrap, Toolbar, ToolbarSpacer, useToast } from "../components/ui";
import { IconPlus, IconUsers } from "../components/icons";
import { t, type Lang } from "../i18n";

export default function AdminUsers({ lang }: { lang: Lang }) {
  const users = useAsync((signal) => api.get<{ items?: AdminUser[] }>("/v1/users", { signal }), []);
  const toast = useToast();
  const [creating, setCreating] = useState(false);

  return (
    <>
      <div className="page-header">
        <h1 className="page-title">{t("adminUsersNav", lang)}</h1>
        <p className="page-description">{t("adminUsersPageDesc", lang)}</p>
      </div>
      <Toolbar>
        <ToolbarSpacer />
        <Button variant="primary" onClick={() => setCreating(true)}>
          <IconPlus width={14} height={14} />
          {t("create", lang)}
        </Button>
      </Toolbar>
      <ErrorBanner message={users.error} />
      <TableWrap>
        {users.loading ? (
          <TableSkeleton cols={3} />
        ) : !users.data?.items?.length ? (
          <EmptyState
            icon={<IconUsers width={22} height={22} />}
            title={t("noUsersTitle", lang)}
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
                <th>{t("email", lang)}</th>
                <th>{t("displayName", lang)}</th>
                <th>{t("isPlatformAdmin", lang)}</th>
              </tr>
            </thead>
            <tbody>
              {users.data.items.map((u) => (
                <tr key={u.id}>
                  <td>{u.email}</td>
                  <td>{u.displayName}</td>
                  <td>{u.isPlatformAdmin ? "yes" : "no"}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </TableWrap>

      <CreateUserDrawer
        lang={lang}
        open={creating}
        onClose={() => setCreating(false)}
        onCreated={() => {
          setCreating(false);
          users.refresh();
          toast.success(t("createdSuccess", lang));
        }}
      />
    </>
  );
}

function CreateUserDrawer({ lang, open, onClose, onCreated }: { lang: Lang; open: boolean; onClose: () => void; onCreated: () => void }) {
  const [email, setEmail] = useState("");
  const [displayName, setDisplayName] = useState("");
  const [isPlatformAdmin, setIsPlatformAdmin] = useState(false);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setErr("");
    setBusy(true);
    try {
      await api.post("/v1/users", { email, displayName, isPlatformAdmin, merchantRoles: {} });
      setEmail("");
      setDisplayName("");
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
      subtitle={t("adminUsersNav", lang)}
      footer={<DrawerFormFooter formId="create-user-form" busy={busy} onCancel={onClose} submitLabel={t("create", lang)} cancelLabel={t("cancel", lang)} />}
    >
      <form id="create-user-form" onSubmit={submit}>
        <FormGrid>
          <Field label={t("email", lang)}>
            <input type="email" value={email} onChange={(e) => setEmail(e.target.value)} required />
          </Field>
          <Field label={t("displayName", lang)}>
            <input value={displayName} onChange={(e) => setDisplayName(e.target.value)} />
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
