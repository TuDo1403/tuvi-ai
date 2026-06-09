"use client";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { t } from "@/i18n/t";
import { NAV_ITEMS } from "./nav-items";

export function TabBar() {
  const pathname = usePathname();
  return (
    <nav className="tabbar" aria-label={t("shell.appName")}>
      {NAV_ITEMS.map((item) => {
        const active = pathname.startsWith(item.href);
        return (
          <Link key={item.href} href={item.href} className={`tabbar-item${active ? " on" : ""}`} aria-current={active ? "page" : undefined}>
            <span className="tabbar-glyph" aria-hidden="true">{item.glyph}</span>
            <span className="tabbar-label">{t(item.labelKey)}</span>
          </Link>
        );
      })}
    </nav>
  );
}
