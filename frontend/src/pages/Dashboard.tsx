import { api, useAsync, type Channel, type Merchant, type PaymentIntent } from "../api/client";
import { StatCard, Topbar, ErrorBanner, EmptyState } from "../components/ui";
import { t, type Lang } from "../i18n";

interface ListReply<T> {
  items?: T[];
  total?: string | number;
}

export default function Dashboard({ lang }: { lang: Lang }) {
  const merchants = useAsync((signal) => api.get<ListReply<Merchant>>("/v1/merchants?pageSize=1", { signal }), []);
  const channels = useAsync((signal) => api.get<ListReply<Channel>>("/v1/channels", { signal }), []);
  const txns = useAsync((signal) => api.get<ListReply<PaymentIntent>>("/v1/payment-intents?pageSize=1", { signal }), []);

  const error = merchants.error || channels.error || txns.error;

  return (
    <div>
      <Topbar eyebrow="payment-gateway" title={t("dashboard", lang)} />
      <ErrorBanner message={error} />
      <div className="cards">
        <StatCard label={t("totalMerchants", lang)} value={merchants.data?.total ?? "-"} />
        <StatCard label={t("totalChannels", lang)} value={channels.data?.items?.length ?? "-"} />
        <StatCard label={t("totalTransactions", lang)} value={txns.data?.total ?? "-"} />
      </div>
      <div className="card">
        <h2>{t("welcomeTitle", lang)}</h2>
        <p className="muted">{t("welcomeBody", lang)}</p>
        {!merchants.loading && !merchants.data?.total && <EmptyState label={t("noData", lang)} />}
      </div>
    </div>
  );
}
