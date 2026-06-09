"use client";
import { useIsDesktop, useMediaQuery, BREAKPOINTS } from "@/lib/useMediaQuery";
import { TabBar } from "./TabBar";
import { NavRail } from "./NavRail";
import { SideNav } from "./SideNav";

export function AppShell({ children }: { children: React.ReactNode }) {
  const isDesktop = useIsDesktop();
  const isTablet = useMediaQuery(`(min-width: ${BREAKPOINTS.tablet}px) and (max-width: ${BREAKPOINTS.desktop - 1}px)`);
  return (
    <div className="app-shell">
      {isDesktop && <SideNav />}
      {isTablet && <NavRail />}
      <main className="app-content">{children}</main>
      {!isDesktop && !isTablet && <TabBar />}
    </div>
  );
}
