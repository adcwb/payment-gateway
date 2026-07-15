import { useState } from "react";
import { api, useAsync, type AdminKey, type AdminKeyCreated, type AdminUser } from "../api/client";
import { Button, Card, EmptyState, ErrorBanner, Field, FormGrid, Modal, TableSkeleton, TableWrap, Topbar } from "../components/ui";
import { t, type Lang } from "../i18n";

export default function Users({ lang }: { lang: Lang }) {
  const users = useAsync((signal) => api.get<{ items?: AdminUser[] }>("/v1/users", { signal }), []);
  const keys = useAsync((signal) => api.get<{ items?: AdminKey[] }>("/v1/admin-keys", { signal }), []);

  const [email, setEmail] = useState("");
  const [displayName, setDisplayName] = useState("");
  const [isPlatformAdmin, setIsPlatformAdmin] = useState(false);
  const [userErr, setUserErr] = useState("");

  const [keyName, setKeyName] = useState("");
  const [keyIsAdmin, setKeyIsAdmin] = useState(true);
  const [created, setCreated] = useState<AdminKeyCreated | null>(null);
  const [keyErr, setKeyErr] = useState("");

  const createUser = async (e: React.FormEvent) => {
    e.preventDefault();
    setUserErr("");
    try {
      await api.post("/v1/users", { email, displayName, isPlatformAdmin, merchantRoles: {} });
      setEmail("");
      setDisplayName("");
      users.refresh();
    } catch (e) {
      setUserErr(e instanceof Error ? e.message : String(e));
    }
  };

  const createKey = async (e: React.FormEvent) => {
    e.preventDefault();
    setKeyErr("");
    try {
      const res = await api.post<AdminKeyCreated>("/v1/admin-keys", { name: keyName, isPlatformAdmin: keyIsAdmin });
      setCreated(res);
      setKeyName("");
      keys.refresh();
    } catch (e) {
      setKeyErr(e instanceof Error ? e.message : String(e));
    }
  };

  return (
    <div>
      <Topbar eyebrow="payment-gateway" title={t("users", lang)} />

      <Card>
        <h2 style={{ fontSize: 15 }}>{t("adminUsers", lang)}</h2>
        <form onSubmit={createUser}>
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
          <div className="form-actions">
            <Button variant="primary" type="submit">
              {t("create", lang)}
            </Button>
          </div>
          <ErrorBanner message={userErr} />
        </form>
        <br />
        <ErrorBanner message={users.error} />
        <TableWrap>
          {users.loading ? (
            <TableSkeleton cols={3} />
          ) : !users.data?.items?.length ? (
            <EmptyState label={t("noData", lang)} />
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
      </Card>

      <br />

      <Card>
        <h2 style={{ fontSize: 15 }}>{t("adminKeys", lang)}</h2>
        <form onSubmit={createKey}>
          <FormGrid>
            <Field label={t("name", lang)}>
              <input value={keyName} onChange={(e) => setKeyName(e.target.value)} required />
            </Field>
          </FormGrid>
          <br />
          <label className="checkbox">
            <input type="checkbox" checked={keyIsAdmin} onChange={(e) => setKeyIsAdmin(e.target.checked)} />
            {t("isPlatformAdmin", lang)}
          </label>
          <div className="form-actions">
            <Button variant="primary" type="submit">
              {t("create", lang)}
            </Button>
          </div>
          <ErrorBanner message={keyErr} />
        </form>
        <br />
        <ErrorBanner message={keys.error} />
        <TableWrap>
          {keys.loading ? (
            <TableSkeleton cols={3} />
          ) : !keys.data?.items?.length ? (
            <EmptyState label={t("noData", lang)} />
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
      </Card>

      {created && (
        <Modal title={t("adminKeys", lang)} onClose={() => setCreated(null)}>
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
