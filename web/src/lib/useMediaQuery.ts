"use client";

import { useEffect, useState } from "react";

export const BREAKPOINTS = { tablet: 641, desktop: 1024 } as const;

export function isDesktopWidth(width: number): boolean {
  return width >= BREAKPOINTS.desktop;
}

// SSR-safe: defaults to `false` on the server and first client paint, then
// syncs on mount to avoid hydration mismatches. The initial `false` means
// server HTML and the first client render agree, eliminating hydration
// mismatches that would arise from reading window.matchMedia at render time.
export function useMediaQuery(query: string): boolean {
  const [matches, setMatches] = useState(false);
  useEffect(() => {
    const mql = window.matchMedia(query);
    setMatches(mql.matches);
    const onChange = (e: MediaQueryListEvent) => setMatches(e.matches);
    mql.addEventListener("change", onChange);
    return () => mql.removeEventListener("change", onChange);
  }, [query]);
  return matches;
}

export function useIsDesktop(): boolean {
  return useMediaQuery(`(min-width: ${BREAKPOINTS.desktop}px)`);
}
