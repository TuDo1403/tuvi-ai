"use client";
import { t } from "@/i18n/t";

// P1 placeholder: shows the single free reading. P3 wires this to the ledger.
export function CreditBadge({ count = 1 }: { count?: number }) {
  return <span className="credit-badge">⭐ {t("account.credits", { count })}</span>;
}
