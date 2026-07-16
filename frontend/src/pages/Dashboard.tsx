import { api, money, useAsync, type Channel, type Merchant, type PaymentIntent } from "../api/client";
import { Badge, statusTone, StatCard, StatGrid, EmptyState, ErrorBanner, TableSkeleton, TableWrap } from "../components/ui";
import { IconInbox } from "../components/icons";
import { t, type Lang } from "../i18n";

interface ListReply<T> {
  items?: T[];
  total?: string | number;
}

export default function Dashboard({ lang }: { lang: Lang }) {
  const merchants = useAsync((signal) => api.get<ListReply<Merchant>>("/v1/merchants?pageSize=1", { signal }), []);
  const channels = useAsync((signal) => api.get<ListReply<Channel>>("/v1/channels", { signal }), []);
  const txnCount = useAsync((signal) => api.get<ListReply<PaymentIntent>>("/v1/payment-intents?pageSize=1", { signal }), []);
  const recent = useAsync((signal) => api.get<ListReply<PaymentIntent>>("/v1/payment-intents?pageSize=6", { signal }), []);

  const error = merchants.error || channels.error || txnCount.error;
  const liveChannels = (channels.data?.items ?? []).filter((c) => c.enabled && !c.sandboxMode).length;

  return (
    <>
      <div className="page-header">
        <h1 className="page-title">{t("dashboard", lang)}</h1>
        <p className="page-description">{t("dashboardDesc", lang)}</p>
      </div>
      <ErrorBanner message={error} />
      <StatGrid>
        <StatCard label={t("totalMerchants", lang)} value={merchants.data?.total ?? "–"} />
        <StatCard label={t("totalChannels", lang)} value={channels.data?.items?.length ?? "–"} />
        <StatCard label={t("channels", lang)} value={`${liveChannels} / ${channels.data?.items?.length ?? 0}`} />
        <StatCard label={t("totalTransactions", lang)} value={txnCount.data?.total ?? "–"} />
      </StatGrid>

      <h2 style={{ fontSize: 14.5, fontWeight: 650, margin: "0 0 12px" }}>{t("recentTransactions", lang)}</h2>
      <TableWrap>
        {recent.loading ? (
          <TableSkeleton cols={4} />
        ) : !recent.data?.items?.length ? (
          <EmptyState icon={<IconInbox width={22} height={22} />} title={t("noTransactionsTitle", lang)} description={t("noTransactionsDesc", lang)} />
        ) : (
          <table>
            <thead>
              <tr>
                <th>ID</th>
                <th>{t("amount", lang)}</th>
                <th>{t("methodType", lang)}</th>
                <th>{t("status", lang)}</th>
              </tr>
            </thead>
            <tbody>
              {recent.data.items.map((p) => (
                <tr key={p.id}>
                  <td className="mono">{p.id}</td>
                  <td className="mono">{money(p.amount)}</td>
                  <td>{p.methodType.replace("METHOD_TYPE_", "")}</td>
                  <td>
                    <Badge tone={statusTone(p.status)}>{p.status.replace("PAYMENT_STATUS_", "")}</Badge>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </TableWrap>
    </>
  );
}
