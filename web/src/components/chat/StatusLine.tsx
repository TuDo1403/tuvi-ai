"use client";

import { t } from "@/i18n/t";

export function StatusLine({
  status,
  activity,
  stepCount,
  errorText,
  logOpen,
  onToggleLog,
}: {
  status: "running" | "done" | "error" | "saved" | "interrupted";
  activity: string;
  stepCount: number;
  errorText?: string;
  logOpen: boolean;
  onToggleLog: () => void;
}) {
  if (status === "error") {
    return <div className="status-line status-error">⚠ {errorText || t("chat.activityError")}</div>;
  }
  const running = status === "running" || status === "interrupted";
  return (
    <div className={`status-line${running ? " running" : ""}`}>
      {running
        ? <span className="status-current"><span className="orbit" aria-hidden="true" /> {activity || t("chat.thinking")}</span>
        : <span className="status-done">{t("chat.activityDone", { count: stepCount })}</span>}
      {stepCount > 0 && (
        <button type="button" className="status-toggle" onClick={onToggleLog} aria-expanded={logOpen}>
          {logOpen ? "⌃" : "⌄"} {t("chat.activityToggle", { count: stepCount })}
        </button>
      )}
    </div>
  );
}
