"use client";
import { useIsDesktop, useMediaQuery, BREAKPOINTS } from "@/lib/useMediaQuery";
import { useChartStore } from "@/store/chart";
import { TabBar } from "./TabBar";
import { NavRail } from "./NavRail";
import { SideNav } from "./SideNav";
import { PageTransition } from "./PageTransition";

export function AppShell({ children }: { children: React.ReactNode }) {
  const isDesktop = useIsDesktop();
  const isTablet = useMediaQuery(`(min-width: ${BREAKPOINTS.tablet}px) and (max-width: ${BREAKPOINTS.desktop - 1}px)`);
  const appearanceMode = useChartStore((state) => state.appearanceMode);
  return (
    <div className={`app-shell theme-${appearanceMode}`}>
      {isDesktop && <SideNav />}
      {isTablet && <NavRail />}
      <main className="app-content"><PageTransition>{children}</PageTransition></main>
      {!isDesktop && !isTablet && <TabBar />}
    </div>
  );
}
