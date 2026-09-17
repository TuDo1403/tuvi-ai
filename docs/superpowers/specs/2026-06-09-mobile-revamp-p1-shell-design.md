# Mobile Revamp — P1: Chat-First Shell + Vietnamese + Perf Baseline

**Date:** 2026-06-09
**Status:** Approved design, ready for implementation planning
**Scope of this doc:** Sub-project **P1** of the four-part UI revamp. Also records the cross-cutting decisions locked during brainstorming, since P2–P4 depend on them and have no spec yet.

---

## 1. Summary

Reshape the existing desktop-first "observatory" (a Next.js 16 / React 19 / Tailwind v4 app) into **one responsive, chat-first application shell** with native-quality chrome, a typed Vietnamese message catalog, a design-token refactor of the CSS monolith, and a measurable performance baseline — **reusing the existing chart engine unchanged**.

P1 builds the container that P2 (agent-chat excellence), P3 (onboarding + credits), and P4 (Capacitor native wrap) will fill. P1 ships no monetization and no backend changes.

---

## 2. Locked decisions (whole revamp)

These were decided with the visual companion during brainstorming and govern all four sub-projects:

| Decision | Choice | Rationale |
|---|---|---|
| **Platform** | Native-feel PWA now → **Capacitor wrap** later (P4) | Real App Store / Play Store apps with native in-app purchase, while reusing the entire web codebase. |
| **Information architecture** | **Chat-first**: conversation is the hero; the chart is an expandable artifact and a tab/pane | Credits are spent on *readings*, so the conversation is where value is created. |
| **Credit model** (P3) | 1 credit = **1 reading + its follow-up thread**; **1 free reading** on signup; deposit via **both** VN e-wallets (web) + native IAP | Per-reading pricing that doesn't punish chat follow-ups; free reading converts; both rails maximize reach. |
| **Design language** | **Evolved Cosmic** (keep void + brass + amethyst + starfield identity) with Minimal's spacing/density discipline | A distinctive Tử Vi identity beats a generic AI-chat look; borrow restraint for premium feel. |
| **i18n** | **Typed Vietnamese message catalog** (no library) | Single-locale now, auditable coverage, no dependency weight; migratable to a library later. |
| **Desktop** | **Mobile-first responsive + rich desktop multi-pane** | One codebase; phones get native chrome, wide screens get a power layout. |
| **Palace/star detail** | A **layer over the board** on every breakpoint: bottom sheet (mobile), **slide-over panel** (desktop) | One mental model across breakpoints; board stays the spatial anchor. |

### Decomposition / build order

1. **P1 — Mobile shell + Vietnamese + perf baseline** *(this doc, build first)*
2. **P2 — Agent-chat excellence** (streaming, tool-call narration, loading/thinking states, chart-as-artifact)
3. **P3 — Onboarding + credits + payments** (welcome → birth capture → free reading → account; credit ledger + gating; VN e-wallet deposit)
4. **P4 — Capacitor native wrap** (iOS/Android builds, native IAP, push, biometrics)

Cross-cutting targets folded into P1: **#2 native UI/UX** (feel), **#3 speed/memory** (baseline), **#5 full Vietnamese mapping** (catalog).

---

## 3. P1 scope & non-goals

**In scope**

- One responsive shell with four tabs/panes: **Luận giải** (chat, hero), **Lá số** (chart board), **Lịch sử** (history), **Tài khoản** (account).
- Decompose `Observatory` + `FocusDrawer` into: an **AppShell**, a **chart pane** (existing engine, reused), a **chat surface** (relocated agent workspace, behavior unchanged in P1), and an **EntityInspector** layer.
- Typed Vietnamese message catalog + coverage guard.
- Design-token extraction from `globals.css`; modularization; dark/light under `modern`, plus existing `classic`.
- Native-feel: bottom tabs, transitions, safe-area insets, BottomSheet/SlideOver, skeletons, PWA manifest.
- Performance baseline with budgets and Web-Vitals gates.

**Non-goals (deferred)**

- Streaming/tool-narration/loading polish and chart-as-artifact rendering → **P2** (the chat surface is relocated as-is in P1).
- Onboarding, credit ledger, gating, payments → **P3** (the **Tài khoản** tab is a placeholder shell in P1).
- Capacitor project, native IAP, push, biometrics, full offline service worker → **P4**.
- Any backend / DTO / MCP / prompt changes — **none in P1**.
- No replacement of the 4×4 board layout, palace ordering, or chart computation.

---

## 4. Architecture

### 4.1 Responsive shell

One shell, three adaptations (single source of truth for nav; layout switches by breakpoint):

- **Phone (≤ 640px):** full-screen active tab + **bottom tab bar** (4 tabs), `safe-area-inset-bottom` padding. Chat is the home; the chart is reached via the Lá số tab and surfaces inline as an artifact (P2).
- **Tablet (641–1024px):** slim **icon rail** (left) + the active tab as content (same route model as desktop); the EntityInspector uses the **bottom-sheet** host (the slide-over host activates at the desktop breakpoint — see § 4.4).
- **Desktop (≥ 1024px):** **multi-pane** — left sidebar nav (with credit indicator + "Luận giải mới"), center chat, right persistent board. Selecting a palace/star opens the EntityInspector as a **slide-over layer** over the board pane.

### 4.2 Routing

- Next App Router **route group** `app/(shell)/` with one persistent `layout.tsx` (the AppShell). The four tabs are **routes** (`/luan-giai`, `/la-so`, `/lich-su`, `/tai-khoan`) so they are deep-linkable and back-button friendly; the shell and chart state survive navigation.
- Root `app/layout.tsx` sets `<html lang="vi">`, fonts, Clerk + Query providers. `app/page.tsx` redirects to `/luan-giai`.
- **Chart bootstrap moves up into the shell:** a `ChartProvider`/store boot (the current `Observatory` boot/recovery/view-fetch logic) runs once at the shell level so the chart persists across tabs; panes consume from the Zustand store rather than each owning a bootstrap.

### 4.3 Component decomposition

Today's two god-components split into focused units:

| Today | Becomes (P1) |
|---|---|
| `Observatory` (boot, layout, board, overlays, scrubber, toast) | `AppShell` (nav + layout) + `ChartProvider` (boot/recovery) + **Lá số pane** hosting the reused board |
| `FocusDrawer` — inspector half | **`EntityInspector`** (presentation of selected palace/star), hosted by `BottomSheet` (mobile) / `SlideOver` (desktop) |
| `FocusDrawer` — agent workspace half | **Chat surface** ("Luận giải"), relocated with behavior unchanged in P1 |
| `Board`/`Cell`/`Star`/`Markers`/`PhiHoaOverlay`/`AspectOverlay`/`GraphView`/`Scrubber` | **moved unchanged** into the chart pane |

Proposed structure:

```
web/src/
  app/
    layout.tsx                 # root: <html lang="vi">, fonts, providers
    page.tsx                   # redirect → /luan-giai
    (shell)/
      layout.tsx               # AppShell + ChartProvider boot
      luan-giai/page.tsx       # chat surface (hero)
      la-so/page.tsx           # chart pane (reused engine)
      lich-su/page.tsx         # history (virtualized)
      tai-khoan/page.tsx       # account placeholder (→ P3)
  components/
    shell/   AppShell.tsx · TabBar.tsx · NavRail.tsx · SideNav.tsx · CreditBadge.tsx
    overlay/ BottomSheet.tsx · SlideOver.tsx · EntityInspector.tsx
    chart/   Board.tsx · Cell.tsx · Star.tsx · Markers.tsx · PhiHoaOverlay.tsx
             AspectOverlay.tsx · GraphView.tsx · Scrubber.tsx   (moved)
    chat/    ChatSurface.tsx + the relocated agent-workspace pieces
  i18n/      vi.ts · t.ts (helper + useT)
  styles/    tokens.css · themes.css · (per-surface modules)
  store/     chart.ts (extended with shell/UI state as needed)
  lib/       api.ts · hooks.ts · types.ts · elements.ts · markdown.ts (unchanged)
```

### 4.4 EntityInspector + chat bridge

- `EntityInspector` is pure presentation of the selected palace/star: major stars, Tứ Hóa, pattern summary, Phi Hóa count, with a primary CTA **"✦ Hỏi về cung này"** and secondary actions (Phi Hóa, cách cục).
- It is breakpoint-adaptive via its host (threshold at 1024px): **< 1024px → `BottomSheet`** (snap points peek→half→full, drag-to-dismiss, backdrop); **≥ 1024px → `SlideOver`** (right panel over the board, dismiss to close).
- The CTA is the **bridge**: it routes to `/luan-giai` and seeds the composer/thread with the selected entity as context. In P1 it starts a reading exactly as `FocusDrawer.startAnalysis(...)` does today (no credit gating yet); P3 attaches the credit spend here.

---

## 5. Vietnamese i18n — typed catalog

- `web/src/i18n/vi.ts`: one nested, typed object of **UI-chrome** strings grouped by surface (`shell`, `chat`, `inspector`, `chart`, `history`, `account`, `errors`, `toasts`). `web/src/i18n/t.ts`: a typed `t("shell.tabs.chat", {name})` helper (keys typed via template-literal paths) + a `useT()` hook. Interpolation is simple `{placeholder}` replacement plus a small count helper for units (e.g., `lượt`). No ICU, no dependency.
- **Domain terms are not duplicated.** Cung / sao / cách cục names arrive Vietnamese from the backend and render as-is. Only client-only labels (tab names, element names, and the hardcoded strings currently inline in `Observatory`/`FocusDrawer` such as toasts and status text) get catalog keys.
- **Coverage guard:** an ESLint rule forbidding raw string literals in JSX (scoped to `components/` and `app/`, with an allowlist for non-text like class names) plus a unit test that fails on un-catalogued user-visible text. This makes "fully Vietnamese-mapped" provable, satisfying target #5.

---

## 6. Design-token system (Evolved Cosmic)

- Extract palette, typography, spacing, radii, and shadows from the 3,850-line `globals.css` into Tailwind v4 `@theme` tokens + CSS custom properties (building on existing `--void`, `--brass`, `--amethyst`, element and Tứ-Hóa vars).
- **Three token layers:** primitives (raw values) → semantic (`--surface`, `--text`, `--accent`, `--line`, element colors, Tứ-Hóa colors) → component. Components consume semantic tokens only.
- **Modularize:** split the monolith into `styles/tokens.css`, `styles/themes.css` (`modern` + `classic`, with dark/light under `modern`), and per-surface styles, reducing unused CSS shipped and regression risk. The `classic` paper theme is preserved as the design doc `2026-06-06-classic-theme-system-design.md` specified.
- Adopt Minimal's discipline: a consistent spacing scale, ≥ 44px touch targets, restrained motion.

---

## 7. Native-feel mechanics

- **Bottom tab bar** (mobile) with active states and `env(safe-area-inset-bottom)` padding; **safe-area insets** applied app-wide (pays off under Capacitor in P4).
- **Transitions** via `motion` (already a dependency): tab/route slide-fade, sheet/panel spring; all gated on `prefers-reduced-motion`.
- **`BottomSheet`** (snap points, drag-to-dismiss, backdrop) and **`SlideOver`** primitives; momentum scroll with `overscroll-behavior` to avoid rubber-band jank.
- **Skeleton loaders** for board, chat, and history.
- **PWA**: `manifest.webmanifest`, maskable icons, splash, `theme-color`, installability. Full offline service worker deferred to P4.

---

## 8. Performance baseline (target #3)

- **Code-splitting:** route-level (automatic per App Router); `dynamic()` lazy-load for heavy panes (`GraphView`, board overlays) and the chart pane when off-screen.
- **Virtualization:** Lịch sử list and chat history.
- **Re-render control:** memoize `Cell`/`Star`; replace broad store reads with scoped Zustand selectors; move transient UI state out of the global store. Tames the current `Observatory`'s many-effect re-render pattern.
- **Assets:** `next/font` subsetting + preload for Be Vietnam Pro and Cormorant; ship `classic` CSS only when used.
- **Cleanup:** preserve the existing disciplined `EventSource`/timer/delta-buffer teardown from `FocusDrawer`; ensure listeners are released across route changes.
- **Budgets & gates (acceptance):** initial route JS ≤ ~180 KB gzipped (tracked in CI); Lighthouse mobile Performance ≥ 90; Web Vitals targets LCP ≤ 2.5s, INP ≤ 200ms, CLS ≤ 0.1 on a mid-tier mobile profile.

---

## 9. Data flow & state

- Keep **Zustand** (chart/UI store) + **TanStack Query** (server cache). The shell owns chart bootstrap once; panes read from the store. Tabs are routes under the persistent shell layout.
- **No backend changes:** the `app/api/backend/[...path]/route.ts` proxy and all existing endpoints (`/v1/charts`, view, graph, palace, analysis runs, conversations, SSE stream) are untouched.
- The relocated chat surface continues to use `createAnalysisRun` / `openAnalysisRunStream` and the durable-conversation APIs exactly as today; only its host/layout changes in P1.

---

## 10. Error handling

- Preserve the existing offline/sample-chart fallback and chart-recovery flows (currently robust in `Observatory`); move them into `ChartProvider`.
- All error, toast, and empty-state text routes through the i18n catalog.
- Sheets/panels render explicit loading (skeleton), empty, and error states; an unknown persisted appearance mode still defaults to `modern` (per the classic-theme spec).

---

## 11. Testing & verification

- **Static:** `npm run lint`, `npx tsc --noEmit`, `npm run build` all clean.
- **Playwright (on `localhost:3939`):** tab navigation + deep-linking + back-button; responsive behavior at phone/tablet/desktop breakpoints; EntityInspector open/dismiss as BottomSheet (mobile) and SlideOver (desktop); board reuse intact (palace focus, star select, overlays, scrubber, graph view); offline → sample fallback and recovery.
- **i18n:** coverage test + ESLint rule pass; spot-check no raw Vietnamese/English literals in JSX.
- **Performance:** Lighthouse + Web-Vitals gates from §8; bundle-size check in CI.

---

## 12. Acceptance criteria

1. The app presents one responsive chat-first shell; the four tabs work as routes on phone (bottom tabs), tablet (rail), and desktop (multi-pane) without losing chart state across navigation.
2. Selecting a palace/star opens the EntityInspector as a bottom sheet (mobile) / slide-over (desktop); its CTA starts a reading in "Luận giải" with that entity as context.
3. The chart engine (board, overlays, graph, scrubber) behaves exactly as before, now hosted in the Lá số pane.
4. All user-visible UI-chrome text comes from the Vietnamese catalog; the coverage guard passes.
5. `globals.css` is refactored into the token/theme/module structure; `modern` (with dark/light) and `classic` render correctly; appearance persists across reload.
6. Native-feel mechanics present: bottom tabs, transitions (reduced-motion aware), safe-area insets, BottomSheet/SlideOver, skeletons, installable PWA.
7. Performance budgets and Web-Vitals gates in §8 are met.
8. No backend, DTO, MCP, or prompt changes; offline fallback and chart recovery still work.

---

## 13. Risks & notes for later phases

- **Observatory decomposition** is the riskiest mechanical step — boot/recovery/view-fetch and the mobile-board-fit logic must move into `ChartProvider` without regressing the existing effect ordering. Plan to port behavior first, refactor second, verifying with Playwright at each step.
- The relocated chat surface is intentionally **not** polished in P1; resist scope-creep into P2 (streaming/tool-narration) while moving it.
- The **Tài khoản** placeholder must leave clean seams for P3 (credit badge, gating hook at the EntityInspector CTA and chat composer).
- Safe-area insets and PWA manifest are built in P1 specifically so P4's Capacitor wrap is low-friction.
