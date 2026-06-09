import type { MessageKey } from "@/i18n/t";

export interface NavItem {
  href: string;
  labelKey: MessageKey;
  glyph: string;
}

export const NAV_ITEMS: NavItem[] = [
  { href: "/luan-giai", labelKey: "shell.tabs.chat", glyph: "✦" },
  { href: "/la-so", labelKey: "shell.tabs.chart", glyph: "◴" },
  { href: "/lich-su", labelKey: "shell.tabs.history", glyph: "⋯" },
  { href: "/tai-khoan", labelKey: "shell.tabs.account", glyph: "☺" },
];
