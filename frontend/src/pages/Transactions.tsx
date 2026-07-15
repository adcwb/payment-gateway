import { useState } from "react";
import { api, money, useAsync, type Channel, type PaymentAttempt, type PaymentIntent } from "../api/client";
import { Button, EmptyState, ErrorBanner, Modal, Pill, TableSkeleton, TableWrap, Topbar, statusTone } from "../components/ui";
import { t, type Lang } from "../i18n";

function attemptOutcomeTone(outcome: string): "ok" | "warn" | "err" | "muted" {
  if (["authorized", "captured"].includes(outcome)) return "ok";
  if (outcome === "pending") return "warn";
  if (["declined", "transport_error"].includes(outcome)) return "err";
  return "muted"; // skipped_*
}

export default function Transactions({ lang }: { lang: Lang }) {
  const txns = useAsync((signal) => api.get<{ items?: PaymentIntent[]; total?: number }>("/v1/payment-intents?pageSize=50", { signal }), []);
  const channels = useAsync((signal) => api.get<{ items?: Channel[] }>("/v1/channels", { signal }), []);
  const channelById = Object.fromEntries((channels.data?.items ?? []).map((c) => [c.id, c]));
  const channelLabel = (id: string) => (id ? (channelById[id]?.name ?? id) : "-");
  const [selected, setSelected] = useState<PaymentIntent | null>(null);

  return (
    <div>
      <Topbar eyebrow="payment-gateway" title={t("transactions", lang)} />
      <ErrorBanner message={txns.error} />
      <TableWrap>
        {txns.loading ? (
          <TableSkeleton cols={7} />
        ) : !txns.data?.items?.length ? (
          <EmptyState label={t("noData", lang)} />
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
                <th>{t("actions", lang)}</th>
              </tr>
            </thead>
            <tbody>
              {txns.data.items.map((p) => (
                <tr key={p.id}>
                  <td className="mono">{p.id}</td>
                  <td className="mono">{money(p.amount)}</td>
                  <td>{p.methodType.replace("METHOD_TYPE_", "")}</td>
                  <td>
                    <Pill tone={statusTone(p.status)}>{p.status.replace("PAYMENT_STATUS_", "")}</Pill>
                  </td>
                  <td>{p.isCrossBorder ? <Pill tone="warn">yes</Pill> : <Pill tone="muted">no</Pill>}</td>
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
      </TableWrap>
      {selected && (
        <DetailModal
          lang={lang}
          intent={selected}
          channelLabel={channelLabel}
          onClose={() => setSelected(null)}
          onChanged={() => txns.refresh()}
        />
      )}
    </div>
  );
}

function DetailModal({
  lang,
  intent,
  channelLabel,
  onClose,
  onChanged,
}: {
  lang: Lang;
  intent: PaymentIntent;
  channelLabel: (id: string) => string;
  onClose: () => void;
  onChanged: () => void;
}) {
  const [reason, setReason] = useState("requested_by_merchant");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const attempts = useAsync(
    (signal) => api.get<{ items?: PaymentAttempt[] }>(`/v1/payment-intents/${intent.id}/attempts`, { signal }),
    [intent.id],
  );

  const canRefund = intent.status === "PAYMENT_STATUS_CAPTURED" || intent.status === "PAYMENT_STATUS_PARTIALLY_REFUNDED";

  const refund = async () => {
    setBusy(true);
    setErr("");
    try {
      await api.post(`/v1/payment-intents/${intent.id}/refunds`, {
        reason,
        idempotencyKey: `console-refund-${intent.id}-${Date.now()}`,
      });
      onChanged();
      onClose();
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <Modal title={intent.id} onClose={onClose}>
      <div className="detail-grid" style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 10 }}>
        <div>
          <div className="field-label">{t("amount", lang)}</div>
          <div className="mono">{money(intent.amount)}</div>
        </div>
        <div>
          <div className="field-label">{t("status", lang)}</div>
          <Pill tone={statusTone(intent.status)}>{intent.status.replace("PAYMENT_STATUS_", "")}</Pill>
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
              {attempts.data.items.map((a) => (
                <tr key={a.id}>
                  <td>{a.seq}</td>
                  <td className="mono">{channelLabel(a.channelId)}</td>
                  <td>
                    <Pill tone={attemptOutcomeTone(a.outcome)}>{a.outcome}</Pill>
                  </td>
                  <td>{a.failureReason || "-"}</td>
                  <td>{a.latencyMs}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </>
      )}
      {canRefund && (
        <>
          <br />
          <div className="field">
            <span className="field-label">{t("refund", lang)}</span>
            <input value={reason} onChange={(e) => setReason(e.target.value)} />
          </div>
          <div className="form-actions">
            <Button variant="danger" onClick={refund} disabled={busy}>
              {t("refund", lang)}
            </Button>
          </div>
          <ErrorBanner message={err} />
        </>
      )}
    </Modal>
  );
}
