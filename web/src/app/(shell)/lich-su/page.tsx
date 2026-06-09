"use client";

import { useEffect, useReducer } from "react";
import { useRouter } from "next/navigation";
import { t } from "@/i18n/t";
import { useChartStore } from "@/store/chart";
import { getAnalysisConversations } from "@/lib/api";
import type { AnalysisConversationDTO } from "@/lib/types";

// Represents the async fetch state machine.
type State =
  | { status: "idle" }
  | { status: "loading" }
  | { status: "ok"; conversations: AnalysisConversationDTO[] }
  | { status: "error"; message: string };

type Action =
  | { type: "fetch" }
  | { type: "ok"; conversations: AnalysisConversationDTO[] }
  | { type: "err"; message: string };

function reducer(_prev: State, action: Action): State {
  switch (action.type) {
    case "fetch": return { status: "loading" };
    case "ok":    return { status: "ok", conversations: action.conversations };
    case "err":   return { status: "error", message: action.message };
  }
}

export default function LichSuPage() {
  const chartId = useChartStore((s) => s.chartId);
  const router = useRouter();

  const [state, dispatch] = useReducer(reducer, { status: "idle" });

  useEffect(() => {
    if (!chartId || chartId === "sample") return;

    // Signal loading state from inside the promise chain so no setState is
    // called synchronously in the effect body (react-hooks/set-state-in-effect).
    let cancelled = false;

    Promise.resolve()
      .then(() => {
        if (cancelled) return;
        dispatch({ type: "fetch" });
        return getAnalysisConversations(chartId, 50);
      })
      .then((res) => {
        if (cancelled || !res) return;
        // Sort by updated_at descending so newest readings appear first.
        const conversations = [...res.conversations].sort(
          (a, b) => new Date(b.updated_at).getTime() - new Date(a.updated_at).getTime(),
        );
        dispatch({ type: "ok", conversations });
      })
      .catch(() => {
        if (cancelled) return;
        dispatch({ type: "err", message: t("history.error") });
      });

    return () => {
      cancelled = true;
    };
  }, [chartId]);

  function openConversation(id: string) {
    router.push(`/luan-giai?conversation=${encodeURIComponent(id)}`);
  }

  // No chart yet, or viewing sample — show placeholder.
  if (!chartId || chartId === "sample") {
    return (
      <section className="pane pane-history history-pane">
        <h1 className="history-pane-title">{t("history.title")}</h1>
        <div className="history-empty">{t("history.noChart")}</div>
      </section>
    );
  }

  return (
    <section className="pane pane-history history-pane">
      <h1 className="history-pane-title">{t("history.title")}</h1>

      {state.status === "loading" && (
        <div className="history-empty">{t("history.loading")}</div>
      )}

      {state.status === "error" && (
        <div className="history-empty bad">{state.message}</div>
      )}

      {state.status === "ok" && state.conversations.length === 0 && (
        <div className="history-empty">{t("history.empty")}</div>
      )}

      {state.status === "ok" && state.conversations.length > 0 && (
        // List is capped at 50 items by the API call above; virtualization
        // would add complexity for negligible gain. Revisit if cap exceeds ~200.
        <ul className="history-row-list">
          {state.conversations.map((conv) => {
            const label = conv.title || conv.subtitle || conv.entity_addr || conv.target;
            const sub = conv.title ? (conv.subtitle || conv.entity_addr) : (conv.entity_addr || conv.target);
            const date = new Date(conv.updated_at).toLocaleDateString("vi-VN");
            return (
              <li key={conv.id} className="history-row" onClick={() => openConversation(conv.id)}>
                <div className="history-row-copy">
                  <span className="history-row-title">{label}</span>
                  {sub && <small className="history-row-sub">{sub}</small>}
                </div>
                <div className="history-row-meta">
                  <span className="history-row-date">{date}</span>
                  <button
                    className="history-open"
                    onClick={(e) => { e.stopPropagation(); openConversation(conv.id); }}
                    aria-label={t("history.open")}
                  >
                    {t("history.open")}
                  </button>
                </div>
              </li>
            );
          })}
        </ul>
      )}
    </section>
  );
}
