import { t } from "@/i18n/t";
import { CreditBadge } from "@/components/shell/CreditBadge";

// P1 placeholder. P3 fills: profile, credit ledger, deposit (VN e-wallets).
export default function TaiKhoanPage() {
  return (
    <section className="pane pane-account account-pane">
      <h1>{t("account.title")}</h1>
      <CreditBadge />
      <p className="account-note">{t("account.comingSoon")}</p>
    </section>
  );
}
