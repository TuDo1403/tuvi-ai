"use client";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { t } from "@/i18n/t";
import { NAV_ITEMS } from "./nav-items";
import { CreditBadge } from "./CreditBadge";

export function NavRail() {
  const pathname = usePathname();
  return (
    <nav className="navrail" aria-label={t("shell.appName")}>
      {NAV_ITEMS.map((item) => {
        const active = pathname.startsWith(item.href);
        return (
          <Link key={item.href} href={item.href} className={`navrail-item${active ? " on" : ""}`} title={t(item.labelKey)} aria-current={active ? "page" : undefined}>
            <span aria-hidden="true">{item.glyph}</span>
          </Link>
        );
      })}
      <div className="navrail-spacer" />
      <CreditBadge />
    </nav>
  );
}
