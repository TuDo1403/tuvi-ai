"use client";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { t } from "@/i18n/t";
import { NAV_ITEMS } from "./nav-items";
import { CreditBadge } from "./CreditBadge";

export function SideNav() {
  const pathname = usePathname();
  return (
    <nav className="sidenav" aria-label={t("shell.appName")}>
      <Link href="/luan-giai" className="sidenav-new">+ {t("shell.newReading")}</Link>
      <ul className="sidenav-list">
        {NAV_ITEMS.map((item) => {
          const active = pathname.startsWith(item.href);
          return (
            <li key={item.href}>
              <Link href={item.href} className={`sidenav-item${active ? " on" : ""}`} aria-current={active ? "page" : undefined}>
                <span aria-hidden="true">{item.glyph}</span> {t(item.labelKey)}
              </Link>
            </li>
          );
        })}
      </ul>
      <div className="sidenav-spacer" />
      <CreditBadge />
    </nav>
  );
}
