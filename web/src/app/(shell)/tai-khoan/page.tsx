"use client";

import { useState } from "react";
import { t } from "@/i18n/t";
import { CreditBadge } from "@/components/shell/CreditBadge";
import { BirthForm } from "@/components/BirthForm";
import { useChartContext } from "@/components/shell/ChartProvider";
import type { BirthInput } from "@/lib/types";

// P1: birth-data editing wired to relapseChart.
// P3 will add: profile, credit ledger, deposit (VN e-wallets).
export default function TaiKhoanPage() {
  const { relapseChart } = useChartContext();
  const [loading, setLoading] = useState(false);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [successMsg, setSuccessMsg] = useState<string | null>(null);

  const handleSubmit = async (input: BirthInput) => {
    setLoading(true);
    setErrorMsg(null);
    setSuccessMsg(null);
    try {
      await relapseChart(input);
      setSuccessMsg(t("account.relapseSuccess"));
    } catch {
      setErrorMsg(t("account.relapseError"));
    } finally {
      setLoading(false);
    }
  };

  return (
    <section className="pane pane-account account-pane">
      <h1>{t("account.title")}</h1>
      <CreditBadge />

      <div className="account-birth-section">
        <h2>{t("account.birthSection")}</h2>
        <BirthForm onSubmit={handleSubmit} loading={loading} />
        {errorMsg && <p className="account-birth-error">{errorMsg}</p>}
        {successMsg && <p className="account-birth-success">{successMsg}</p>}
      </div>

      <p className="account-note">{t("account.comingSoon")}</p>
    </section>
  );
}
