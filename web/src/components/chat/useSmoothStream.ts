"use client";

import { useEffect, useRef, useState } from "react";

// Pure reveal math: from `cursor`, advance over `wordsToAdd` whole words and
// return the new cursor (index into `full`). Stops at word boundaries; never
// exceeds length.
export function advanceReveal(
  full: string,
  cursor: number,
  wordsToAdd: number,
): number {
  let i = Math.min(Math.max(cursor, 0), full.length);
  for (let w = 0; w < wordsToAdd && i < full.length; w += 1) {
    // Skip over whitespace between words.
    while (i < full.length && /\s/.test(full[i])) i += 1;
    // Advance through the word itself.
    while (i < full.length && !/\s/.test(full[i])) i += 1;
  }
  return i;
}

const WORDS_PER_TICK = 2;
const TICK_MS = 55;

function prefersReducedMotion(): boolean {
  return (
    typeof window !== "undefined" &&
    typeof window.matchMedia === "function" &&
    window.matchMedia("(prefers-reduced-motion: reduce)").matches
  );
}

// Reveals `full` progressively while `active`. When inactive or when the user
// prefers reduced motion, returns `full` immediately. Keeps a bounded backlog
// if the source surges (never more than 800 chars behind).
//
// Design notes:
// - `cursor` state is the source of truth for rendering (never read .current
//   during render to comply with react-hooks/refs).
// - `cursorRef` is the mutable scratch value for the interval callback so it
//   always sees the latest position without re-creating the interval.
// - We never call setCursor directly in the effect body; state is only updated
//   from the setInterval callback (a timer, not the effect itself).
export function useSmoothStream(
  full: string,
  active: boolean,
): { text: string; revealing: boolean } {
  // Lazy init: start fully revealed if inactive or reduced-motion so the first
  // render shows complete text without waiting for any effect.
  const [cursor, setCursor] = useState<number>(() =>
    !active || prefersReducedMotion() ? full.length : 0,
  );

  // Mutable position used inside the interval callback. Initialised to match
  // the state value above. Only read/written inside the effect and its
  // interval — never during render.
  const cursorRef = useRef(cursor);

  useEffect(() => {
    // Reduced-motion or inactive: displayed text is derived from `full`
    // directly in the return value below; no interval needed.
    if (!active || prefersReducedMotion()) return;

    // Clamp ref to avoid a backlog larger than 800 chars. We do this inside
    // the effect (not during render) so it satisfies react-hooks/refs. The
    // first interval tick will sync state to the updated ref position.
    if (full.length - cursorRef.current > 800) {
      cursorRef.current = full.length - 800;
    }

    // Nothing left to reveal.
    if (cursorRef.current >= full.length) return;

    const id = window.setInterval(() => {
      const next = advanceReveal(full, cursorRef.current, WORDS_PER_TICK);
      cursorRef.current = next;
      setCursor(next);
      if (next >= full.length) window.clearInterval(id);
    }, TICK_MS);

    return () => window.clearInterval(id);
  }, [full, active]);

  // When inactive or reduced-motion, bypass the cursor and return the full
  // string so the component never renders a partially-revealed state.
  const reduced = prefersReducedMotion();
  const text = active && !reduced ? full.slice(0, cursor) : full;
  return { text, revealing: active && !reduced && cursor < full.length };
}
