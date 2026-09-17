"use client";

import { useCallback, useSyncExternalStore } from "react";

export const BREAKPOINTS = { tablet: 641, desktop: 1024 } as const;

export function isDesktopWidth(width: number): boolean {
  return width >= BREAKPOINTS.desktop;
}

// SSR-safe: the server snapshot is `false`, so the server HTML and the first
// client render agree (no hydration mismatch); the client then subscribes to
// the media query and re-renders on changes. useSyncExternalStore keeps this
// out of an effect, avoiding extra renders and set-state-in-effect.
export function useMediaQuery(query: string): boolean {
  const subscribe = useCallback(
    (onStoreChange: () => void) => {
      const mql = window.matchMedia(query);
      mql.addEventListener("change", onStoreChange);
      return () => mql.removeEventListener("change", onStoreChange);
    },
    [query],
  );
  return useSyncExternalStore(
    subscribe,
    () => window.matchMedia(query).matches,
    () => false,
  );
}

export function useIsDesktop(): boolean {
  return useMediaQuery(`(min-width: ${BREAKPOINTS.desktop}px)`);
}
