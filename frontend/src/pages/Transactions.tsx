import { useState } from "react";
import { api, money, useAsync, type Channel, type PaymentAttempt, type PaymentIntent, type PaymentStatus } from "../api/client";
import {
  Badge,
  Button,
  Dialog,
  Drawer,
  DrawerFormFooter,
  EmptyState,
  ErrorBanner,
  Pagination,
  TableSkeleton,
  TableWrap,
  Toolbar,
  statusTone,
  useLatched,
  useToast,
} from "../components/ui";
import { IconTransactions } from "../components/icons";
import { t, type Lang } from "../i18n";

const STATUSES: PaymentStatus[] = [
  "PAYMENT_STATUS_CREATED",
  "PAYMENT_STATUS_PENDING",
  "PAYMENT_STATUS_AUTHORIZED",
  "PAYMENT_STATUS_CAPTURED",
  "PAYMENT_STATUS_SETTLED",
  "PAYMENT_STATUS_FAILED",
  "PAYMENT_STATUS_CANCELED",
  "PAYMENT_STATUS_EXPIRED",
  "PAYMENT_STATUS_REFUND_PENDING",
  "PAYMENT_STATUS_PARTIALLY_REFUNDED",
  "PAYMENT_STATUS_REFUNDED",
];

const PAGE_SIZE = 20;

function attemptOutcomeTone(outcome: string): "ok" | "warn" | "err" | "muted" {
  if (["authorized", "captured"].includes(outcome)) return "ok";
  if (outcome === "pending") return "warn";
  if (["declined", "transport_error"].includes(outcome)) return "err";
  return "muted"; // skipped_*
}

export default function Transactions({ lang }: { lang: Lang }) {
  const [page, setPage] = useState(1);
  const [status, setStatus] = useState<PaymentStatus | "">("");

  const txns = useAsync(
    (signal) =>
      api.get<{ items?: PaymentIntent[]; total?: number }>(
        `/v1/payment-intents?page=${page}&pageSize=${PAGE_SIZE}${status ? `&status=${status}` : ""}`,
        { signal },
      ),
    [page, status],
  );
  const channels = useAsync((signal) => api.get<{ items?: Channel[] }>("/v1/channels", { signal }), []);
  const channelById = Object.fromEntries((channels.data?.items ?? []).map((c) => [c.id, c]));
  const channelLabel = (id: string) => (id ? (channelById[id]?.name ?? id) : "-");
  const [selected, setSelected] = useState<PaymentIntent | null>(null);
  const latchedSelected = useLatched(selected);

  return (
    <>
      <div className="page-header">
        <h1 className="page-title">{t("transactions", lang)}</h1>
        <p className="page-description">{t("transactionsDesc", lang)}</p>
      </div>
      <Toolbar>
        <select
          value={status}
          onChange={(e) => {
            setStatus(e.target.value as PaymentStatus | "");
            setPage(1);
          }}
        >
          <option value="">{t("allStatuses", lang)}</option>
          {STATUSES.map((s) => (
            <option key={s} value={s}>
              {s.replace("PAYMENT_STATUS_", "")}
            </option>
          ))}
        </select>
      </Toolbar>
      <ErrorBanner message={txns.error} />
      <TableWrap>
        {txns.loading ? (
          <TableSkeleton cols={7} />
        ) : !txns.data?.items?.length ? (
          <EmptyState icon={<IconTransactions width={22} height={22} />} title={t("noTransactionsTitle", lang)} description={t("noTransactionsDesc", lang)} />
        ) : (
          <table>
            <thead>
              <tr>
                <th>ID</th>
                <th>{t("amount", lang)}</th>
                <th>{t("methodType", lang)}</th>
                <th>{t("status", lang)}</th>
                <th>{t("isCrossBorder", lang)}</th>
                <th>{t("channel", lang)}</th>
                <th />
              </tr>
            </thead>
            <tbody>
              {txns.data.items.map((p) => (
                <tr key={p.id}>
                  <td className="mono">{p.id}</td>
                  <td className="mono">{money(p.amount)}</td>
                  <td>{p.methodType.replace("METHOD_TYPE_", "")}</td>
                  <td>
                    <Badge tone={statusTone(p.status)}>{p.status.replace("PAYMENT_STATUS_", "")}</Badge>
                  </td>
                  <td>{p.isCrossBorder ? <Badge tone="warn">yes</Badge> : <Badge tone="muted">no</Badge>}</td>
                  <td className="mono">{channelLabel(p.channel)}</td>
                  <td className="row-actions">
                    <Button size="sm" onClick={() => setSelected(p)}>
                      {t("viewDetail", lang)}
                    </Button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
        {!txns.loading && !!txns.data?.items?.length && (
          <Pagination
            page={page}
            pageSize={PAGE_SIZE}
            total={Number(txns.data?.total ?? 0)}
            onPageChange={setPage}
            labelOf={(from, to, total) => `${from}–${to} of ${total}`}
          />
        )}
      </TableWrap>
      <DetailDrawer
        lang={lang}
        open={selected !== null}
        intent={latchedSelected}
        channelLabel={channelLabel}
        onClose={() => setSelected(null)}
        onChanged={() => txns.refresh()}
      />
    </>
  );
}

function DetailDrawer({
  lang,
  open,
  intent,
  channelLabel,
  onClose,
  onChanged,
}: {
  lang: Lang;
  open: boolean;
  intent: PaymentIntent | null;
  channelLabel: (id: string) => string;
  onClose: () => void;
  onChanged: () => void;
}) {
  const [reason, setReason] = useState("requested_by_merchant");
  const [confirmingRefund, setConfirmingRefund] = useState(false);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const toast = useToast();
  const attempts = useAsync(
    (signal) => api.get<{ items?: PaymentAttempt[] }>(`/v1/payment-intents/${intent!.id}/attempts`, { signal }),
    [intent?.id],
    { skip: !intent },
  );

  if (!intent) return <Drawer open={open} onClose={onClose} title={t("viewDetail", lang)}>{null}</Drawer>;

  const canRefund = intent.status === "PAYMENT_STATUS_CAPTURED" || intent.status === "PAYMENT_STATUS_PARTIALLY_REFUNDED";

  const refund = async () => {
    setBusy(true);
    setErr("");
    try {
      await api.post(`/v1/payment-intents/${intent.id}/refunds`, {
        reason,
        idempotencyKey: `console-refund-${intent.id}-${Date.now()}`,
      });
      toast.success(t("savedSuccess", lang));
      setConfirmingRefund(false);
      onChanged();
      onClose();
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <>
      <Drawer
        open={open}
        onClose={onClose}
        title={intent.id}
        subtitle={money(intent.amount)}
        footer={
          canRefund ? (
            <Button variant="destructive" onClick={() => setConfirmingRefund(true)}>
              {t("refund", lang)}
            </Button>
          ) : undefined
        }
      >
        <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 10 }}>
          <div>
            <div className="field-label">{t("amount", lang)}</div>
            <div className="mono">{money(intent.amount)}</div>
          </div>
          <div>
            <div className="field-label">{t("status", lang)}</div>
            <Badge tone={statusTone(intent.status)}>{intent.status.replace("PAYMENT_STATUS_", "")}</Badge>
          </div>
          <div>
            <div className="field-label">{t("channel", lang)}</div>
            <div className="mono">{channelLabel(intent.channel)}</div>
          </div>
          <div>
            <div className="field-label">{t("channelReference", lang)}</div>
            <div className="mono">{intent.channelReference || "-"}</div>
          </div>
          <div>
            <div className="field-label">{t("cardIssuingCountry", lang)}</div>
            <div>{intent.cardIssuingCountry || "-"}</div>
          </div>
          <div>
            <div className="field-label">{t("isCrossBorder", lang)}</div>
            <div>{intent.isCrossBorder ? "yes" : "no"}</div>
          </div>
          {intent.settlementAmount && (
            <div>
              <div className="field-label">{t("settlementAmount", lang)}</div>
              <div className="mono">{money(intent.settlementAmount)}</div>
            </div>
          )}
          {intent.failureReason && (
            <div>
              <div className="field-label">{t("failureReason", lang)}</div>
              <div>{intent.failureReason}</div>
            </div>
          )}
        </div>
        {!!attempts.data?.items?.length && (
          <>
            <br />
            <div className="field-label">{t("attempts", lang)}</div>
            <table>
              <thead>
                <tr>
                  <th>#</th>
                  <th>{t("channel", lang)}</th>
                  <th>{t("outcome", lang)}</th>
                  <th>{t("failureReason", lang)}</th>
                  <th>{t("latencyMs", lang)}</th>
                </tr>
              </thead>
              <tbody>
                {attempts.data!.items!.map((a) => (
                  <tr key={a.id}>
                    <td>{a.seq}</td>
                    <td className="mono">{channelLabel(a.channelId)}</td>
                    <td>
                      <Badge tone={attemptOutcomeTone(a.outcome)}>{a.outcome}</Badge>
                    </td>
                    <td>{a.failureReason || "-"}</td>
                    <td>{a.latencyMs}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </>
        )}
      </Drawer>
      <Dialog
        open={confirmingRefund}
        onClose={() => setConfirmingRefund(false)}
        title={t("refund", lang)}
        footer={<DrawerFormFooter formId="refund-form" busy={busy} onCancel={() => setConfirmingRefund(false)} submitLabel={t("refund", lang)} cancelLabel={t("cancel", lang)} />}
      >
        <p className="muted">{t("confirmRefund", lang)}</p>
        <form
          id="refund-form"
          onSubmit={(e) => {
            e.preventDefault();
            refund();
          }}
        >
          <div className="field">
            <span className="field-label">{t("refund", lang)}</span>
            <input value={reason} onChange={(e) => setReason(e.target.value)} />
          </div>
          <ErrorBanner message={err} />
        </form>
      </Dialog>
    </>
  );
}
