# Mobile Revamp P1 — Chat-First Shell + Vietnamese + Perf Baseline — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Reshape the existing desktop-first Tử Vi "observatory" into one responsive, chat-first application shell with native chrome, a typed Vietnamese message catalog, a design-token refactor, and a measured performance baseline — reusing the chart engine unchanged and making no backend changes.

**Architecture:** Next.js App Router route-group (`app/(shell)/`) with one persistent shell layout and four tab-routes (`luan-giai`, `la-so`, `lich-su`, `tai-khoan`). Chart bootstrap moves up into a `ChartProvider` so state survives navigation. The current `Observatory` and `FocusDrawer` god-components decompose into `AppShell` + chart pane (reused engine) + chat surface + an `EntityInspector` that renders as a bottom sheet (<1024px) or slide-over (≥1024px). All UI-chrome text comes from a typed `vi` catalog via a dependency-free `t()` helper.

**Tech Stack:** Next 16, React 19, Tailwind v4, Zustand, TanStack Query, `motion`, Clerk. Tests: Node built-in runner (`node --test`) for pure logic; Playwright (preview/MCP) for UI verification. Node v26.

**Spec:** `docs/superpowers/specs/2026-06-09-mobile-revamp-p1-shell-design.md`

---

## Conventions for every task

- **Working dir:** all paths are under `/Users/tudo/repo/psn/tuvi-ai`. Run `node`/`npm` commands from `web/`.
- **Commit messages:** Conventional Commits. **Never** add `Co-Authored-By` or any AI/Claude attribution (per repo owner's standing instruction).
- **Verification gates each task:** `npx tsc --noEmit` and `npm run lint` must stay clean. Add `node --test` where a `.test.ts` is created.
- **Playwright checks** run against `npm run dev` on `localhost:3939`.
- Branch: work on a feature branch off `feat/analysis-workbench` (or a worktree created via `superpowers:using-git-worktrees` at execution time). Do not commit to `main`.

## Test-runner setup (one-time, Task 0)

Node 26 strips TS types automatically; `import "./x.ts"` works. Pure-logic tests live next to source as `*.test.ts`.

---

## File structure (created/modified in P1)

```
web/src/
  app/
    layout.tsx                 # MODIFY: render <AppShell> wrapper, keep fonts/providers
    page.tsx                   # MODIFY: redirect → /luan-giai
    globals.css                # MODIFY: import tokens/themes; strip extracted :root
    manifest.ts                # CREATE: PWA manifest (Next metadata route)
    (shell)/
      layout.tsx               # CREATE: ChartProvider + AppShell + <Outlet>
      luan-giai/page.tsx       # CREATE: chat surface (hero)
      la-so/page.tsx           # CREATE: chart pane (reused engine)
      lich-su/page.tsx         # CREATE: history (virtualized)
      tai-khoan/page.tsx       # CREATE: account placeholder (→ P3)
  components/
    shell/
      AppShell.tsx             # CREATE
      ChartProvider.tsx        # CREATE (boot/recovery/view-fetch/mobile-fit from Observatory)
      TabBar.tsx               # CREATE (mobile bottom tabs)
      NavRail.tsx              # CREATE (tablet icon rail)
      SideNav.tsx              # CREATE (desktop sidebar)
      CreditBadge.tsx          # CREATE (static "⭐ 1 lượt" placeholder → P3)
      nav-items.ts             # CREATE (shared tab definitions)
    overlay/
      BottomSheet.tsx          # CREATE
      SlideOver.tsx            # CREATE
      EntityInspector.tsx      # CREATE (inspector half of old FocusDrawer)
    chart/                     # MOVE: Board, Cell, Star, Markers, PhiHoaOverlay,
                               #       AspectOverlay, GraphView, Scrubber (git mv)
    chat/
      ChatSurface.tsx          # CREATE (agent-workspace half of old FocusDrawer, behavior unchanged)
  i18n/
    vi.ts                      # CREATE: message catalog
    vi.test.ts                 # CREATE: catalog shape test
    t.ts                       # CREATE: t() helper + useT() + MessageKey type
    t.test.ts                  # CREATE: helper tests
    coverage.test.ts           # CREATE (M6): scans for un-catalogued VN literals
  lib/
    useMediaQuery.ts           # CREATE: SSR-safe breakpoint hook
    useMediaQuery.test.ts      # CREATE
  styles/
    tokens.css                 # CREATE: primitives + semantic tokens
    themes.css                 # CREATE: modern (dark/light) + classic
public/
  icon-192.png, icon-512.png, icon-maskable.png, apple-touch-icon.png  # CREATE (M5)
package.json                   # MODIFY: add "test" script
```

Files **removed at end of M3**: `components/Observatory.tsx`, `components/FocusDrawer.tsx`, `components/Rail.tsx` (its controls are absorbed into SideNav/account); `app/page.tsx` becomes a redirect.

---

# Milestone 1 — Vietnamese i18n foundation

Establishes the catalog + dependency-free helper. Strings are migrated as components are built in M3; the strict coverage guard is enabled in M6.

### Task 0: Add test script

**Files:**
- Modify: `web/package.json`

- [ ] **Step 1: Add the `test` script**

In `web/package.json`, inside `"scripts"`, add after `"lint": "eslint"`:

```json
    "lint": "eslint",
    "test": "node --test 'src/**/*.test.ts'"
```

- [ ] **Step 2: Verify it runs the existing test**

Run: `cd web && npm test`
Expected: `pass 1` (the existing `markdown.test.ts`). A "Reparsing as ES module" warning is benign.

- [ ] **Step 3: Commit**

```bash
git add web/package.json
git commit -m "chore(web): add node --test script"
```

---

### Task 1: `t()` helper + `MessageKey` type

**Files:**
- Create: `web/src/i18n/t.ts`
- Test: `web/src/i18n/t.test.ts`

- [ ] **Step 1: Write the failing test**

`web/src/i18n/t.test.ts`:

```ts
import assert from "node:assert/strict";
import test from "node:test";

import { interpolate, resolveMessage } from "./t.ts";

const dict = {
  shell: { tabs: { chat: "Luận giải", chart: "Lá số" } },
  toast: { restored: "Đã khôi phục lá số · lưu niên {year}" },
};

test("resolveMessage resolves a nested dot path", () => {
  assert.equal(resolveMessage(dict, "shell.tabs.chat"), "Luận giải");
});

test("resolveMessage returns null for a missing path", () => {
  assert.equal(resolveMessage(dict, "shell.tabs.missing"), null);
});

test("resolveMessage returns null when the path stops at an object", () => {
  assert.equal(resolveMessage(dict, "shell.tabs"), null);
});

test("interpolate replaces named placeholders", () => {
  assert.equal(
    interpolate("Đã khôi phục lá số · lưu niên {year}", { year: 2026 }),
    "Đã khôi phục lá số · lưu niên 2026",
  );
});

test("interpolate leaves unknown placeholders intact", () => {
  assert.equal(interpolate("xin chào {name}", {}), "xin chào {name}");
});
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd web && node --test src/i18n/t.test.ts`
Expected: FAIL — cannot find module `./t.ts`.

- [ ] **Step 3: Write minimal implementation**

`web/src/i18n/t.ts`:

```ts
import { vi } from "./vi";

type Dict = { [k: string]: string | Dict };

// Dot-path of every string leaf in the catalog, e.g. "shell.tabs.chat".
type Leaves<T> = T extends string
  ? never
  : {
      [K in keyof T & string]: T[K] extends string
        ? K
        : `${K}.${Leaves<T[K]>}`;
    }[keyof T & string];

export type MessageKey = Leaves<typeof vi>;
export type Vars = Record<string, string | number>;

export function resolveMessage(dict: Dict, path: string): string | null {
  let cur: string | Dict = dict;
  for (const part of path.split(".")) {
    if (typeof cur !== "object" || cur === null || !(part in cur)) return null;
    cur = (cur as Dict)[part];
  }
  return typeof cur === "string" ? cur : null;
}

export function interpolate(template: string, vars: Vars): string {
  return template.replace(/\{(\w+)\}/g, (_m, k: string) =>
    k in vars ? String(vars[k]) : `{${k}}`,
  );
}

// Vietnamese has no plural inflection, so interpolation alone covers counts
// ("1 lượt" / "5 lượt"). No ICU machinery needed.
export function t(key: MessageKey, vars?: Vars): string {
  const raw = resolveMessage(vi as Dict, key);
  if (raw === null) {
    if (process.env.NODE_ENV !== "production") {
      console.warn(`[i18n] missing message key: ${key}`);
    }
    return key;
  }
  return vars ? interpolate(raw, vars) : raw;
}

// Single-locale today; the hook indirection lets us swap to a context-driven
// locale later without touching call sites.
export function useT(): typeof t {
  return t;
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd web && node --test src/i18n/t.test.ts`
Expected: PASS (5 tests). (Requires `vi.ts` from Task 2 to exist for the import to resolve — if running this task first, create a stub `web/src/i18n/vi.ts` with `export const vi = {} as const;`, replaced in Task 2.)

- [ ] **Step 5: Commit**

```bash
git add web/src/i18n/t.ts web/src/i18n/t.test.ts
git commit -m "feat(i18n): add dependency-free t() helper"
```

---

### Task 2: Seed the `vi` catalog

Seed with strings already present inline in `Observatory.tsx` and the visible `FocusDrawer.tsx` labels. Remaining strings are added during M3 as each component moves.

**Files:**
- Create: `web/src/i18n/vi.ts`
- Test: `web/src/i18n/vi.test.ts`

- [ ] **Step 1: Write the failing test**

`web/src/i18n/vi.test.ts`:

```ts
import assert from "node:assert/strict";
import test from "node:test";

import { vi } from "./vi.ts";
import { resolveMessage } from "./t.ts";

test("catalog exposes the four shell tabs", () => {
  for (const key of ["chat", "chart", "history", "account"]) {
    assert.equal(typeof resolveMessage(vi as never, `shell.tabs.${key}`), "string");
  }
});

test("catalog has the offline + restored toasts", () => {
  assert.ok(resolveMessage(vi as never, "toast.offlineSample"));
  assert.ok(resolveMessage(vi as never, "toast.restored")?.includes("{year}"));
});

test("inspector ask CTA exists", () => {
  assert.ok(resolveMessage(vi as never, "inspector.askPalace"));
});
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd web && node --test src/i18n/vi.test.ts`
Expected: FAIL — assertions on missing keys (or stub `{}` from Task 1).

- [ ] **Step 3: Write the catalog**

`web/src/i18n/vi.ts`:

```ts
// Single source of truth for Vietnamese UI-chrome text.
// Domain terms (cung / sao / cách cục names) come from the backend and are
// NOT duplicated here. `as const` keeps the key types literal for MessageKey.
export const vi = {
  shell: {
    appName: "Lá Số Tử Vi",
    tabs: {
      chat: "Luận giải",
      chart: "Lá số",
      history: "Lịch sử",
      account: "Tài khoản",
    },
    newReading: "Luận giải mới",
  },
  composer: {
    placeholder: "Nhắn cho thầy Tử Vi…",
    send: "Gửi",
  },
  chart: {
    boardTab: "Địa Bàn",
    graphTab: "Tinh Đồ",
    appearanceModern: "Hiện đại",
    appearanceClassic: "Cổ điển",
  },
  inspector: {
    askPalace: "Hỏi về cung này",
    viewPhiHoa: "Xem Phi Hóa",
    emptyTitle: "Inspector",
    emptyBody:
      "Chọn một cung hoặc một sao trên lá số để xem pattern, Phi Hóa và ngữ cảnh.",
  },
  analysis: {
    fullChart: "Luận giải toàn lá số",
    running: "Đang luận giải…",
    needSummary: "Cần chạy và lưu “Luận giải toàn lá số” trước.",
    checkingSummary: "Đang kiểm tra tổng luận đã lưu…",
  },
  account: {
    title: "Tài khoản",
    credits: "{count} lượt",
    comingSoon: "Nạp lượt và quản lý tài khoản sẽ có ở bản tới.",
  },
  toast: {
    restored: "Đã khôi phục lá số · lưu niên {year}",
    offlineSample: "API offline — đang xem lá số mẫu",
    apiConnected: "API đã kết nối · lưu niên {year}",
    chartCreated: "Lập lá số {year} · {day}/{month}",
    apiError: "Lỗi kết nối API — kiểm tra server",
    recoveredAfterRestart: "Đã khôi phục lá số sau khi API restart",
  },
  errors: {
    historyLoad: "Không tải được lịch sử luận giải.",
    chartRecover: "Không khôi phục được lá số.",
  },
} as const;
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd web && node --test src/i18n/vi.test.ts src/i18n/t.test.ts`
Expected: PASS (all). Also `npx tsc --noEmit` clean.

- [ ] **Step 5: Commit**

```bash
git add web/src/i18n/vi.ts web/src/i18n/vi.test.ts
git commit -m "feat(i18n): seed Vietnamese message catalog"
```

---

# Milestone 2 — Design tokens (Evolved Cosmic)

Extract the token layer from the 3,850-line `globals.css` into structured files and add a dark/light scaffold under `modern`, preserving exact visual parity. Deep per-surface CSS splitting is optional follow-up; this milestone establishes the token/theme module structure (acceptance criterion 5).

### Task 3: Extract primitives + semantic tokens

**Files:**
- Create: `web/src/styles/tokens.css`
- Modify: `web/src/app/globals.css:1-46` (the `:root` block)

- [ ] **Step 1: Create `tokens.css` with primitives + semantic aliases**

`web/src/styles/tokens.css` — copy the existing custom properties from `globals.css`'s `:root` (lines ~6–32: `--void`, `--brass`, `--amethyst`, element colors `--kim/--moc/--thuy/--hoa/--tho`, Tứ-Hóa `--loc/--quyen/--khoa/--ky`, `--good/--bad`, etc.) verbatim, then add a semantic layer that aliases them:

```css
/* Primitives — raw brand values (moved verbatim from globals.css :root). */
:root {
  --void: #07070d;
  --void-2: #0c0c17;
  --brass: #d8b566;
  --brass-dim: #b8944f;
  --amethyst: #8d73d8;
  --amethyst-2: #b9a6ef;
  --paper: #efe7d4;
  --mist: #bbc1d0;
  --faint: #858ca3;
  --kim: #eadfc5; --moc: #83d6a4; --thuy: #7bbce9; --hoa: #e98178; --tho: #d0a760;
  --loc: #67d28f; --quyen: #ab91ea; --khoa: #67c6e8; --ky: #e86678;
  --good: #bfe9cf; --bad: #ff8f9d;
  --line: rgba(200, 160, 78, 0.2);
  --line-bright: rgba(216, 181, 102, 0.5);
  --panel: rgba(20, 20, 34, 0.74);
  --panel-2: rgba(28, 28, 46, 0.82);

  /* Semantic layer — components consume these, never primitives. */
  --bg: var(--void);
  --surface: var(--panel);
  --surface-2: var(--panel-2);
  --text: var(--paper);
  --text-muted: var(--mist);
  --text-faint: var(--faint);
  --accent: var(--brass);
  --accent-2: var(--amethyst);
  --hairline: var(--line);
  --hairline-strong: var(--line-bright);

  /* Spacing + radius scale (Minimal discipline). */
  --space-1: 4px; --space-2: 8px; --space-3: 12px; --space-4: 16px; --space-6: 24px;
  --radius-sm: 8px; --radius-md: 12px; --radius-lg: 18px;
  --tap-min: 44px; /* min touch target */
  --safe-bottom: env(safe-area-inset-bottom, 0px);
  --safe-top: env(safe-area-inset-top, 0px);
}
```

- [ ] **Step 2: Re-point `globals.css` to consume tokens**

In `web/src/app/globals.css`, replace the `:root { … }` block (lines ~5–46, the custom-property declarations) with a single import at the very top of the file:

```css
@import "../styles/tokens.css";
```

Leave the `body { background: var(--void); color: var(--paper); … }` and all selectors below unchanged — they still reference the same variable names (now defined in tokens.css).

- [ ] **Step 3: Verify build + visual parity**

Run: `cd web && npx tsc --noEmit && npm run build`
Expected: build succeeds.
Then `npm run dev`, and with Playwright/preview load `localhost:3939`:
- Screenshot the board + rail. Compare to a screenshot taken before this task — must be visually identical (same colors/spacing).

- [ ] **Step 4: Commit**

```bash
git add web/src/styles/tokens.css web/src/app/globals.css
git commit -m "refactor(web): extract design tokens from globals.css"
```

---

### Task 4: Theme file + dark/light scaffold

**Files:**
- Create: `web/src/styles/themes.css`
- Modify: `web/src/app/globals.css` (import themes; move `.theme-classic` overrides)

- [ ] **Step 1: Create `themes.css`**

`web/src/styles/themes.css`:

```css
/* Modern is the default token set (tokens.css). A light variant only remaps
   the semantic layer; primitives stay. Classic overrides live here too, moved
   from globals.css to keep theme logic in one place. */
.theme-modern.scheme-light {
  --bg: #f7f2e6;
  --surface: rgba(255, 255, 255, 0.78);
  --surface-2: rgba(255, 255, 255, 0.9);
  --text: #1c1606;
  --text-muted: #4a4633;
  --text-faint: #6f6a52;
  --hairline: rgba(120, 95, 40, 0.22);
  --hairline-strong: rgba(120, 95, 40, 0.45);
}

/* Classic paper overrides: MOVE the existing `.theme-classic { … }` rules
   from globals.css into this block unchanged. */
```

Then move every `.theme-classic …` rule out of `globals.css` into this file (cut/paste verbatim), and add at the top of `globals.css` (after the tokens import):

```css
@import "../styles/themes.css";
```

- [ ] **Step 2: Verify parity for both themes**

Run: `npm run build`; on `localhost:3939` toggle modern⇄classic — both render exactly as before. `scheme-light` is not wired to UI yet (deferred to an account/system setting); verify it does nothing by default.

- [ ] **Step 3: Commit**

```bash
git add web/src/styles/themes.css web/src/app/globals.css
git commit -m "refactor(web): isolate theme overrides + add light scaffold"
```

---

# Milestone 3 — Shell, routing, and decomposition

The biggest, riskiest milestone. **Port behavior first, refactor second**, verifying with Playwright after each task.

### Task 5: `useMediaQuery` hook

**Files:**
- Create: `web/src/lib/useMediaQuery.ts`
- Test: `web/src/lib/useMediaQuery.test.ts`

- [ ] **Step 1: Write the failing test (pure helper part)**

`web/src/lib/useMediaQuery.test.ts`:

```ts
import assert from "node:assert/strict";
import test from "node:test";

import { BREAKPOINTS, isDesktopWidth } from "./useMediaQuery.ts";

test("desktop threshold is 1024", () => {
  assert.equal(BREAKPOINTS.desktop, 1024);
});

test("isDesktopWidth is inclusive at 1024", () => {
  assert.equal(isDesktopWidth(1023), false);
  assert.equal(isDesktopWidth(1024), true);
  assert.equal(isDesktopWidth(1440), true);
});
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd web && node --test src/lib/useMediaQuery.test.ts`
Expected: FAIL — module not found.

- [ ] **Step 3: Implement**

`web/src/lib/useMediaQuery.ts`:

```ts
"use client";

import { useEffect, useState } from "react";

export const BREAKPOINTS = { tablet: 641, desktop: 1024 } as const;

export function isDesktopWidth(width: number): boolean {
  return width >= BREAKPOINTS.desktop;
}

// SSR-safe: defaults to `false` on the server and first client paint, then
// syncs on mount to avoid hydration mismatches.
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
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd web && node --test src/lib/useMediaQuery.test.ts`
Expected: PASS (2 tests).

- [ ] **Step 5: Commit**

```bash
git add web/src/lib/useMediaQuery.ts web/src/lib/useMediaQuery.test.ts
git commit -m "feat(web): add SSR-safe useMediaQuery + breakpoints"
```

---

### Task 6: `ChartProvider` — lift chart bootstrap out of `Observatory`

Extract the boot/recovery/view-fetch/mobile-fit logic (currently `Observatory.tsx:76-201` and the stage-fit effect `98-132`) into a provider, so chart state survives tab navigation. `Observatory` keeps working by consuming it (temporary, removed in Task 12).

**Files:**
- Create: `web/src/components/shell/ChartProvider.tsx`
- Modify: `web/src/components/Observatory.tsx` (delegate boot effects to provider — temporary)

- [ ] **Step 1: Create `ChartProvider`**

`web/src/components/shell/ChartProvider.tsx`:

```tsx
"use client";

import { createContext, useCallback, useContext, useEffect, useRef } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { createChart, getView } from "@/lib/api";
import { DEFAULT_BIRTH } from "@/lib/hooks";
import { SAMPLE_BOARD, SAMPLE_CHART_ID } from "@/lib/sample";
import { useChartStore } from "@/store/chart";
import type { BirthInput, BoardDTO } from "@/lib/types";

async function fetchView(id: string, year: number, month: number): Promise<BoardDTO | null> {
  try {
    const res = await getView(id, year, month > 0 ? month : undefined);
    return res.board;
  } catch {
    return null;
  }
}

interface ChartContextValue {
  recoverChart: () => Promise<string>;
}

const ChartContext = createContext<ChartContextValue | null>(null);

export function useChartContext(): ChartContextValue {
  const ctx = useContext(ChartContext);
  if (!ctx) throw new Error("useChartContext must be used within ChartProvider");
  return ctx;
}

export function ChartProvider({ children }: { children: React.ReactNode }) {
  const qc = useQueryClient();
  const {
    chartId, isOffline, birthInput, viewYear, viewMonth,
    setChart, setBoard, setFocusedRoleId,
  } = useChartStore();
  const viewRequestSeqRef = useRef(0);

  // View refetch when chart/year/month change (ported from Observatory:81-96).
  useEffect(() => {
    if (!chartId || chartId === SAMPLE_CHART_ID) return;
    const seq = ++viewRequestSeqRef.current;
    const timer = setTimeout(async () => {
      const b = await fetchView(chartId, viewYear, viewMonth);
      if (seq !== viewRequestSeqRef.current) return;
      if (b) {
        setBoard(b);
        qc.invalidateQueries({ queryKey: ["view", chartId] });
      }
    }, 120);
    return () => clearTimeout(timer);
  }, [chartId, viewYear, viewMonth, setBoard, qc]);

  // Boot: restore persisted chart or POST the default (ported from Observatory:135-174).
  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        if (chartId && chartId !== SAMPLE_CHART_ID && !isOffline) {
          const restored = await fetchView(chartId, viewYear, viewMonth);
          if (restored && !cancelled) { setBoard(restored); return; }
        }
        const res = await createChart(birthInput);
        const viewRes = await getView(res.id, viewYear, viewMonth > 0 ? viewMonth : undefined);
        if (cancelled) return;
        setChart(res.id, viewRes.board, false, birthInput);
        setFocusedRoleId(0);
      } catch {
        if (!cancelled) { setChart(SAMPLE_CHART_ID, SAMPLE_BOARD, true, birthInput); setFocusedRoleId(0); }
      }
    })();
    return () => { cancelled = true; };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // Reconnect loop when booted offline (ported from Observatory:178-201).
  useEffect(() => {
    if (!isOffline) return;
    let cancelled = false;
    let timer: ReturnType<typeof setTimeout> | null = null;
    async function reconnect() {
      try {
        const res = await createChart(DEFAULT_BIRTH);
        const viewRes = await getView(res.id, viewYear, viewMonth > 0 ? viewMonth : undefined);
        if (cancelled) return;
        setChart(res.id, viewRes.board, false, DEFAULT_BIRTH);
        setFocusedRoleId(0);
      } catch {
        if (!cancelled) timer = setTimeout(reconnect, 5000);
      }
    }
    timer = setTimeout(reconnect, 1500);
    return () => { cancelled = true; if (timer) clearTimeout(timer); };
  }, [isOffline, viewYear, viewMonth, setChart, setFocusedRoleId]);

  const recoverChart = useCallback(async () => {
    const res = await createChart(birthInput);
    const viewRes = await getView(res.id, viewYear, viewMonth > 0 ? viewMonth : undefined);
    setChart(res.id, viewRes.board, false, birthInput);
    setFocusedRoleId(0);
    qc.invalidateQueries();
    return res.id;
  }, [birthInput, viewYear, viewMonth, setChart, setFocusedRoleId, qc]);

  return <ChartContext.Provider value={{ recoverChart }}>{children}</ChartContext.Provider>;
}
```

- [ ] **Step 2: Make `Observatory` delegate boot to the provider (temporary bridge)**

In `web/src/components/Observatory.tsx`, delete the boot effect (lines ~135-174), the reconnect effect (~178-201), and the view-refetch effect (~81-96) — they now live in `ChartProvider`. Wrap `Observatory`'s return in nothing yet; instead, in `app/page.tsx` (next step is M3 routing) the provider will wrap it. For this task, temporarily wrap inside `Observatory` itself at the top of the returned JSX is **not** done — instead verify via Task 8's shell. To keep `Observatory` runnable in isolation during M3, leave its effects intact **if** the shell route isn't built yet; otherwise removing now is fine because Task 8 mounts `ChartProvider`. Choose order: do Task 8 before deleting. (See Task 8.)

> Execution note: To avoid a broken intermediate, **create `ChartProvider` here but delete the duplicated effects from `Observatory` only in Task 12**, after the shell renders panes. This task ends at "provider created + unit-safe".

- [ ] **Step 3: Verify build**

Run: `cd web && npx tsc --noEmit && npm run lint`
Expected: clean (provider compiles; `Observatory` still intact).

- [ ] **Step 4: Commit**

```bash
git add web/src/components/shell/ChartProvider.tsx
git commit -m "feat(web): add ChartProvider (lifts chart bootstrap)"
```

---

### Task 7: Shared nav definitions + nav components

**Files:**
- Create: `web/src/components/shell/nav-items.ts`, `TabBar.tsx`, `NavRail.tsx`, `SideNav.tsx`, `CreditBadge.tsx`

- [ ] **Step 1: `nav-items.ts`**

```ts
import type { MessageKey } from "@/i18n/t";

export interface NavItem {
  href: string;
  labelKey: MessageKey;
  glyph: string; // simple glyph; replaced with icon set in M5 polish
}

export const NAV_ITEMS: NavItem[] = [
  { href: "/luan-giai", labelKey: "shell.tabs.chat", glyph: "✦" },
  { href: "/la-so", labelKey: "shell.tabs.chart", glyph: "◴" },
  { href: "/lich-su", labelKey: "shell.tabs.history", glyph: "⋯" },
  { href: "/tai-khoan", labelKey: "shell.tabs.account", glyph: "☺" },
];
```

- [ ] **Step 2: `CreditBadge.tsx` (static placeholder for P3)**

```tsx
"use client";
import { t } from "@/i18n/t";

// P1 placeholder: shows the single free reading. P3 wires this to the ledger.
export function CreditBadge({ count = 1 }: { count?: number }) {
  return <span className="credit-badge">⭐ {t("account.credits", { count })}</span>;
}
```

- [ ] **Step 3: `TabBar.tsx` (mobile bottom tabs)**

```tsx
"use client";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { t } from "@/i18n/t";
import { NAV_ITEMS } from "./nav-items";

export function TabBar() {
  const pathname = usePathname();
  return (
    <nav className="tabbar" aria-label={t("shell.tabs.chat")}>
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
```

- [ ] **Step 4: `NavRail.tsx` (tablet) and `SideNav.tsx` (desktop)**

`NavRail.tsx`:

```tsx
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
```

`SideNav.tsx`:

```tsx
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
```

- [ ] **Step 5: Add nav styles to `tokens.css`'s consumer — append to `globals.css`**

Append to `web/src/app/globals.css` (uses semantic tokens; safe-area aware):

```css
.tabbar { position: fixed; left: 0; right: 0; bottom: 0; display: flex; padding-bottom: var(--safe-bottom);
  background: var(--surface-2); border-top: 1px solid var(--hairline); z-index: 40; }
.tabbar-item { flex: 1; min-height: var(--tap-min); display: flex; flex-direction: column; align-items: center; justify-content: center;
  gap: 2px; padding: 8px 2px; color: var(--text-faint); text-decoration: none; font-size: 10px; }
.tabbar-item.on { color: var(--accent); }
.tabbar-glyph { font-size: 16px; }
.navrail { display: flex; flex-direction: column; align-items: center; gap: 14px; padding: 14px 8px; border-right: 1px solid var(--hairline); }
.navrail-item { width: var(--tap-min); height: var(--tap-min); display: flex; align-items: center; justify-content: center; color: var(--text-faint); text-decoration: none; border-radius: var(--radius-sm); }
.navrail-item.on { color: var(--accent); background: var(--surface); }
.navrail-spacer, .sidenav-spacer { flex: 1; }
.sidenav { display: flex; flex-direction: column; gap: 6px; padding: 16px; border-right: 1px solid var(--hairline); min-width: 220px; }
.sidenav-new { background: linear-gradient(180deg, var(--brass), var(--brass-dim)); color: #1a1206; text-align: center; padding: 10px; border-radius: var(--radius-sm); text-decoration: none; font-weight: 600; }
.sidenav-item { display: block; padding: 10px 12px; border-radius: var(--radius-sm); color: var(--text-muted); text-decoration: none; }
.sidenav-item.on { color: var(--accent); background: var(--surface); }
.credit-badge { color: var(--accent); font-weight: 600; font-size: 13px; }
```

- [ ] **Step 6: Verify**

Run: `cd web && npx tsc --noEmit && npm run lint`
Expected: clean.

- [ ] **Step 7: Commit**

```bash
git add web/src/components/shell/
git commit -m "feat(web): add shell nav components (tab bar, rail, sidenav)"
```

---

### Task 8: Move chart components + scaffold the shell route group

**Files:**
- Move (git mv): `Board.tsx Cell.tsx Star.tsx Markers.tsx PhiHoaOverlay.tsx AspectOverlay.tsx GraphView.tsx Scrubber.tsx` → `web/src/components/chart/`
- Create: `web/src/components/shell/AppShell.tsx`, `web/src/app/(shell)/layout.tsx`, and the four `page.tsx` files.

- [ ] **Step 1: Move chart components and fix imports**

```bash
cd web/src/components
mkdir -p chart
git mv Board.tsx Cell.tsx Star.tsx Markers.tsx PhiHoaOverlay.tsx AspectOverlay.tsx GraphView.tsx Scrubber.tsx chart/
```

Then update intra-references: in each moved file, relative imports like `./Cell` stay valid (they moved together). Update **external** importers (`Observatory.tsx` still imports `./Board` etc.) to `./chart/Board`. Run `npx tsc --noEmit` and fix every unresolved path it reports.

- [ ] **Step 2: `AppShell.tsx` (responsive chrome)**

```tsx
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
```

Append to `globals.css`:

```css
.app-shell { display: flex; min-height: 100dvh; }
.app-content { flex: 1; min-width: 0; padding-bottom: calc(56px + var(--safe-bottom)); }
@media (min-width: 641px) { .app-content { padding-bottom: 0; } }
```

- [ ] **Step 3: `(shell)/layout.tsx`**

`web/src/app/(shell)/layout.tsx`:

```tsx
import { ChartProvider } from "@/components/shell/ChartProvider";
import { AppShell } from "@/components/shell/AppShell";

export default function ShellLayout({ children }: { children: React.ReactNode }) {
  return (
    <ChartProvider>
      <AppShell>{children}</AppShell>
    </ChartProvider>
  );
}
```

- [ ] **Step 4: Scaffold the four pages (stubs render in Task 9–11)**

`web/src/app/(shell)/la-so/page.tsx`:

```tsx
export default function LaSoPage() {
  return <div className="pane pane-chart">{/* board pane wired in Task 9 */}</div>;
}
```

Create analogous stub `page.tsx` for `luan-giai`, `lich-su`, `tai-khoan` (each `<div className="pane" />` with a comment naming its Task). `app/page.tsx` redirect is set in Task 12.

- [ ] **Step 5: Verify the shell renders and tabs route**

Run: `npm run dev`; visit `localhost:3939/luan-giai`, `/la-so`, `/lich-su`, `/tai-khoan`. With Playwright: resize to 390px (tab bar shows), 800px (rail), 1280px (sidenav). Confirm active states and routing via tab clicks.

- [ ] **Step 6: Commit**

```bash
git add -A web/src/components/chart web/src/components/shell/AppShell.tsx "web/src/app/(shell)"
git commit -m "feat(web): scaffold responsive shell + move chart components"
```

---

### Task 9: `la-so` pane — mount the reused board

Port the board-rendering JSX + interaction handlers from `Observatory.tsx:345-420` (board-wrap, Board, AspectOverlay, PhiHoaOverlay, Markers, GraphView, stage-fit) into the `la-so` page, reading from the store. The mobile-board-fit effect (`Observatory:98-132`) moves here.

**Files:**
- Modify: `web/src/app/(shell)/la-so/page.tsx`

- [ ] **Step 1: Implement the chart pane**

Move the `<main className="stage">…</main>` block and the handlers it needs (`handleCellClick`, `handleCellHover`, `handleStarClick`, `handleStageClick`, the `aspectBranch`/`phiBranch`/`hideCoreContent` derivations) verbatim from `Observatory.tsx` into a client component rendered by `la-so/page.tsx`. Source `chartId/board/focusedRoleId/dimmed/hoveredBranchId/viewMode/viewMonth` from `useChartStore`. Selecting a star/palace sets store state (so the EntityInspector in M4 reads it). Keep the stage-fit `ResizeObserver` effect.

- [ ] **Step 2: Verify board parity**

Run: `npm run dev`; on `/la-so`: palace click focuses + dims, star click selects, hover shows aspects, Tuần/Triệt markers render, switching to graph view works, mobile fit scales the board. Compare against the pre-refactor `Observatory` behavior with Playwright screenshots at 390px and 1280px.

- [ ] **Step 3: Commit**

```bash
git add "web/src/app/(shell)/la-so"
git commit -m "feat(web): render reused chart board in la-so pane"
```

---

### Task 10: `luan-giai` pane — relocate the agent chat surface (behavior unchanged)

Move the agent-workspace half of `FocusDrawer.tsx` (the `AgentWorkspace`, threads/tabs, ask composer, durable-run streaming — everything except the palace/star inspector JSX) into `components/chat/ChatSurface.tsx`. **No behavior changes** — this is a relocation. Streaming, SSE, durable runs, history hydration all stay identical.

**Files:**
- Create: `web/src/components/chat/ChatSurface.tsx`
- Modify: `web/src/app/(shell)/luan-giai/page.tsx`

- [ ] **Step 1: Extract `ChatSurface`**

Cut the agent-thread state, effects, and the `AgentWorkspace` render path from `FocusDrawer.tsx` (the hooks block `393-1220` minus the inspector-only pieces, plus the `AgentWorkspace`/`MainAskButton` subcomponents and the helper functions at module scope used only by chat). Paste into `ChatSurface.tsx`. It reads `chartId/board/viewYear/viewMonth` from the store and `recoverChart` from `useChartContext()`. Replace any inline Vietnamese it carries with `t(...)` keys (add missing keys to `vi.ts`).

- [ ] **Step 2: Render it in the page**

`web/src/app/(shell)/luan-giai/page.tsx`:

```tsx
import { ChatSurface } from "@/components/chat/ChatSurface";
export default function LuanGiaiPage() {
  return <ChatSurface />;
}
```

- [ ] **Step 3: Verify streaming still works**

Run: `npm run dev` with the API up. On `/luan-giai`: start "Luận giải toàn lá số", confirm SSE deltas stream, progress markers appear, the result persists to history, and a follow-up question continues the thread. Confirm `EventSource`/timer cleanup on unmount (navigate away mid-stream → no console leak warnings).

- [ ] **Step 4: Commit**

```bash
git add web/src/components/chat "web/src/app/(shell)/luan-giai"
git commit -m "feat(web): relocate agent chat into luan-giai surface"
```

---

### Task 11: `lich-su` + `tai-khoan` panes

**Files:**
- Modify: `web/src/app/(shell)/lich-su/page.tsx`, `web/src/app/(shell)/tai-khoan/page.tsx`

- [ ] **Step 1: History pane**

Render the saved-analysis history list (reuse `getUserHistorySections` / the history view currently inside `FocusDrawer`). A plain list is fine here; **virtualization is added in Task 17** — leave a comment marker. Open a history item → navigate to `/luan-giai` with that conversation selected.

- [ ] **Step 2: Account placeholder**

`web/src/app/(shell)/tai-khoan/page.tsx`:

```tsx
import { t } from "@/i18n/t";
import { CreditBadge } from "@/components/shell/CreditBadge";

// P1 placeholder. P3 fills: profile, credit ledger, deposit (VN e-wallets).
export default function TaiKhoanPage() {
  return (
    <section className="pane pane-account">
      <h1>{t("account.title")}</h1>
      <CreditBadge />
      <p className="muted">{t("account.comingSoon")}</p>
    </section>
  );
}
```

- [ ] **Step 3: Verify**

Run: `npm run dev`; `/lich-su` lists saved readings and opening one lands in chat; `/tai-khoan` shows the placeholder + credit badge. `npm run lint` clean.

- [ ] **Step 4: Commit**

```bash
git add "web/src/app/(shell)/lich-su" "web/src/app/(shell)/tai-khoan"
git commit -m "feat(web): add history + account placeholder panes"
```

---

### Task 12: Retire `Observatory`, wire root layout + redirect

**Files:**
- Modify: `web/src/app/page.tsx`, `web/src/app/layout.tsx`
- Delete: `web/src/components/Observatory.tsx`, `web/src/components/FocusDrawer.tsx`, `web/src/components/Rail.tsx`

- [ ] **Step 1: Redirect root → chat**

`web/src/app/page.tsx`:

```tsx
import { redirect } from "next/navigation";
export default function Home() {
  redirect("/luan-giai");
}
```

- [ ] **Step 2: Keep the theme class on `<html>`**

Move the `theme-${appearanceMode}` class application (was on `Observatory`'s root `.app`) to a small client component mounted in `(shell)/layout.tsx` that sets `document.documentElement.className` from the store, or add `className="theme-modern"` to `<html>` in `layout.tsx` and let a `useEffect` in `AppShell` sync it. Verify modern/classic still toggle.

- [ ] **Step 3: Delete dead components**

```bash
cd web && git rm src/components/Observatory.tsx src/components/FocusDrawer.tsx src/components/Rail.tsx
```

Confirm nothing imports them: `grep -rn "Observatory\|FocusDrawer\|components/Rail" src` returns nothing. Move any still-needed helpers (e.g. `toolLabel`, `scopeLabel`, `analysisRunTime`) from `FocusDrawer` into `chat/ChatSurface.tsx` or a `chat/helpers.ts` before deleting.

- [ ] **Step 4: Full regression verify**

Run: `cd web && npx tsc --noEmit && npm run lint && npm run build`
Expected: clean build.
Playwright full pass: boot → board loads (or sample fallback offline) → palace focus → start full reading → stream → follow-up → history → account, across 390/800/1280px.

- [ ] **Step 5: Commit**

```bash
git add -A web/src
git commit -m "refactor(web): retire Observatory/FocusDrawer for shell"
```

---

# Milestone 4 — EntityInspector layer

### Task 13: `BottomSheet` primitive

**Files:**
- Create: `web/src/components/overlay/BottomSheet.tsx`

- [ ] **Step 1: Implement**

```tsx
"use client";
import { motion, AnimatePresence } from "motion/react";
import { useEffect } from "react";

interface BottomSheetProps {
  open: boolean;
  onClose: () => void;
  children: React.ReactNode;
  label: string;
}

export function BottomSheet({ open, onClose, children, label }: BottomSheetProps) {
  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => e.key === "Escape" && onClose();
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [open, onClose]);

  return (
    <AnimatePresence>
      {open && (
        <>
          <motion.div className="sheet-backdrop" onClick={onClose}
            initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }} />
          <motion.div className="sheet" role="dialog" aria-modal="true" aria-label={label}
            initial={{ y: "100%" }} animate={{ y: 0 }} exit={{ y: "100%" }}
            transition={{ type: "spring", stiffness: 380, damping: 38 }}
            drag="y" dragConstraints={{ top: 0, bottom: 0 }} dragElastic={{ top: 0, bottom: 0.6 }}
            onDragEnd={(_e, info) => { if (info.offset.y > 120) onClose(); }}>
            <div className="sheet-handle" aria-hidden="true" />
            {children}
          </motion.div>
        </>
      )}
    </AnimatePresence>
  );
}
```

Append to `globals.css`:

```css
.sheet-backdrop { position: fixed; inset: 0; background: rgba(7,7,13,.5); z-index: 50; }
.sheet { position: fixed; left: 0; right: 0; bottom: 0; z-index: 51; max-height: 88dvh; overflow: auto;
  background: var(--surface-2); border-top: 1px solid var(--hairline-strong);
  border-radius: var(--radius-lg) var(--radius-lg) 0 0; padding: 8px 16px calc(16px + var(--safe-bottom));
  box-shadow: 0 -8px 30px rgba(0,0,0,.5); }
.sheet-handle { width: 36px; height: 4px; border-radius: 3px; background: rgba(255,255,255,.25); margin: 4px auto 10px; }
@media (prefers-reduced-motion: reduce) { .sheet { transition: none; } }
```

- [ ] **Step 2: Verify build + lint**

Run: `cd web && npx tsc --noEmit && npm run lint`. Note: import path is `motion/react` for the `motion` package — confirm against `node_modules/motion`; if the project already imports motion elsewhere, match that path.

- [ ] **Step 3: Commit**

```bash
git add web/src/components/overlay/BottomSheet.tsx web/src/app/globals.css
git commit -m "feat(web): add BottomSheet overlay primitive"
```

---

### Task 14: `SlideOver` primitive

**Files:**
- Create: `web/src/components/overlay/SlideOver.tsx`

- [ ] **Step 1: Implement** (right-anchored panel; same open/close contract as BottomSheet)

```tsx
"use client";
import { motion, AnimatePresence } from "motion/react";
import { useEffect } from "react";

interface SlideOverProps {
  open: boolean;
  onClose: () => void;
  children: React.ReactNode;
  label: string;
}

export function SlideOver({ open, onClose, children, label }: SlideOverProps) {
  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => e.key === "Escape" && onClose();
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [open, onClose]);

  return (
    <AnimatePresence>
      {open && (
        <>
          <motion.div className="slideover-scrim" onClick={onClose}
            initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }} />
          <motion.aside className="slideover" role="dialog" aria-modal="true" aria-label={label}
            initial={{ x: "100%" }} animate={{ x: 0 }} exit={{ x: "100%" }}
            transition={{ type: "spring", stiffness: 380, damping: 40 }}>
            {children}
          </motion.aside>
        </>
      )}
    </AnimatePresence>
  );
}
```

Append to `globals.css`:

```css
.slideover-scrim { position: fixed; inset: 0; background: rgba(7,7,13,.35); z-index: 50; }
.slideover { position: fixed; top: 0; right: 0; bottom: 0; z-index: 51; width: min(420px, 92vw); overflow: auto;
  background: var(--surface-2); border-left: 1px solid var(--hairline-strong); padding: 16px; box-shadow: -8px 0 30px rgba(0,0,0,.5); }
```

- [ ] **Step 2: Verify + commit**

```bash
git add web/src/components/overlay/SlideOver.tsx web/src/app/globals.css
git commit -m "feat(web): add SlideOver overlay primitive"
```

---

### Task 15: `EntityInspector` + breakpoint host + chat bridge

**Files:**
- Create: `web/src/components/overlay/EntityInspector.tsx`
- Modify: `web/src/app/(shell)/la-so/page.tsx` (host the inspector, open on selection)

- [ ] **Step 1: Build `EntityInspector` from the old FocusDrawer inspector half**

Port the inspector JSX (palace header, major stars, Tứ-Hóa, `StarPatternDag`, Phi-Hóa summary, quick-action buttons) from the old `FocusDrawer.tsx:1251-2272` into `EntityInspector.tsx`. It is presentational: props `cell`, `selectedStar`, `board`, and callbacks `onAsk(entityAddr)`, `onClose`. The "✦ Hỏi về cung này" CTA calls `onAsk` with the entity address. Replace inline Vietnamese with `t(...)`.

```tsx
"use client";
import { t } from "@/i18n/t";
import type { BoardDTO, CellDTO } from "@/lib/types";
import type { SelectedStarContext } from "@/components/chat/ChatSurface"; // moved type

export function EntityInspector(props: {
  cell: CellDTO | null;
  selectedStar: SelectedStarContext | null;
  board: BoardDTO | null;
  onAsk: (entityAddr: string) => void;
  onClose: () => void;
}) {
  const { cell, selectedStar, onAsk } = props;
  const active = selectedStar?.cell ?? cell;
  if (!active) return <p className="muted">{t("inspector.emptyBody")}</p>;
  const entityAddr = `palace:${active.role_id}`; // matches existing roleSlug usage
  return (
    <div className="inspector">
      {/* …ported header / stars / hóa / pattern DAG / phi-hóa summary… */}
      <button className="analyze analyze-primary" onClick={() => onAsk(entityAddr)}>
        ✦ {t("inspector.askPalace")}
      </button>
    </div>
  );
}
```

> Keep the exact entity-address format the chat surface already expects (the old code used `palace:${roleSlug(role_id)}`); reuse that helper rather than re-deriving.

- [ ] **Step 2: Host it on the board pane with the breakpoint switch**

In `la-so/page.tsx`, read `focusedRoleId`/`selectedStar` from the store; open the inspector when an entity is selected. Use `useIsDesktop()` to pick the host:

```tsx
const isDesktop = useIsDesktop();
const open = selectedEntity !== null;
const inspector = (
  <EntityInspector cell={focusedCell} selectedStar={selectedStar} board={board}
    onClose={clearSelection}
    onAsk={(addr) => { router.push(`/luan-giai?entity=${encodeURIComponent(addr)}`); }} />
);
return (<>
  {/* …board stage… */}
  {isDesktop
    ? <SlideOver open={open} onClose={clearSelection} label={t("inspector.emptyTitle")}>{inspector}</SlideOver>
    : <BottomSheet open={open} onClose={clearSelection} label={t("inspector.emptyTitle")}>{inspector}</BottomSheet>}
</>);
```

- [ ] **Step 3: Honor the chat bridge in `ChatSurface`**

In `ChatSurface`, read `?entity=` (via `useSearchParams`) on mount; if present, preselect that entity's thread/target (it already supports `entityAddr` targets). No credit gating in P1 (P3 adds it here).

- [ ] **Step 4: Verify**

Run: `npm run dev`. Mobile (390px): tap a palace → bottom sheet rises, drag down dismisses, CTA navigates to chat seeded with that palace. Desktop (1280px): tap a palace → slide-over over the board, Esc closes, CTA bridges to chat. `npm run lint` clean.

- [ ] **Step 5: Commit**

```bash
git add web/src/components/overlay/EntityInspector.tsx "web/src/app/(shell)/la-so" web/src/components/chat/ChatSurface.tsx
git commit -m "feat(web): add EntityInspector with breakpoint host + chat bridge"
```

---

# Milestone 5 — Native-feel + PWA

### Task 16: Route transitions, safe areas, skeletons, manifest

**Files:**
- Create: `web/src/app/manifest.ts`, `web/src/components/shell/PageTransition.tsx`
- Add icon assets to `web/public/`
- Modify: `globals.css` (skeletons), `app/layout.tsx` (`viewport`/`themeColor`)

- [ ] **Step 1: `PageTransition.tsx`**

```tsx
"use client";
import { motion } from "motion/react";
import { usePathname } from "next/navigation";

export function PageTransition({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  return (
    <motion.div key={pathname} className="page-transition"
      initial={{ opacity: 0, y: 8 }} animate={{ opacity: 1, y: 0 }}
      transition={{ duration: 0.18 }}>
      {children}
    </motion.div>
  );
}
```

Wrap `{children}` in `AppShell`'s `<main>` with `<PageTransition>`. Add to `globals.css`:

```css
@media (prefers-reduced-motion: reduce) { .page-transition { animation: none !important; } }
.skeleton { background: linear-gradient(90deg, var(--surface) 25%, var(--surface-2) 37%, var(--surface) 63%); background-size: 400% 100%; animation: shimmer 1.4s ease infinite; border-radius: var(--radius-sm); }
@keyframes shimmer { 0% { background-position: 100% 0; } 100% { background-position: -100% 0; } }
@media (prefers-reduced-motion: reduce) { .skeleton { animation: none; } }
```

- [ ] **Step 2: `manifest.ts`**

`web/src/app/manifest.ts`:

```ts
import type { MetadataRoute } from "next";

export default function manifest(): MetadataRoute.Manifest {
  return {
    name: "Lá Số Tử Vi",
    short_name: "Tử Vi",
    start_url: "/luan-giai",
    display: "standalone",
    background_color: "#07070d",
    theme_color: "#07070d",
    lang: "vi",
    icons: [
      { src: "/icon-192.png", sizes: "192x192", type: "image/png" },
      { src: "/icon-512.png", sizes: "512x512", type: "image/png" },
      { src: "/icon-maskable.png", sizes: "512x512", type: "image/png", purpose: "maskable" },
    ],
  };
}
```

- [ ] **Step 3: Add icons + viewport/themeColor**

Add PNG icons to `web/public/` (`icon-192.png`, `icon-512.png`, `icon-maskable.png`, `apple-touch-icon.png`) — generate from the existing favicon/brand mark. In `app/layout.tsx` add:

```ts
export const viewport = { themeColor: "#07070d", viewportFit: "cover" as const };
```

- [ ] **Step 4: Verify PWA**

Run: `npm run build && npm start`; Playwright/preview: `/manifest.webmanifest` returns the manifest JSON; Lighthouse "Installable" passes; tab transitions animate and respect reduced-motion (toggle OS setting or emulate).

- [ ] **Step 5: Commit**

```bash
git add web/src/app/manifest.ts web/src/components/shell/PageTransition.tsx web/public web/src/app/layout.tsx web/src/app/globals.css
git commit -m "feat(web): add PWA manifest, route transitions, skeletons"
```

---

# Milestone 6 — Performance baseline + coverage guard

### Task 17: Lazy panes, memoization, virtualized lists

**Files:**
- Modify: chart pane (lazy `GraphView`), `Cell.tsx`/`Star.tsx` (memo), `lich-su/page.tsx` + chat history (virtualize)

- [ ] **Step 1: Lazy-load heavy panes**

In `la-so/page.tsx`, load `GraphView` via `next/dynamic`:

```tsx
import dynamic from "next/dynamic";
const GraphView = dynamic(() => import("@/components/chart/GraphView").then(m => m.GraphView), { ssr: false, loading: () => <div className="skeleton" style={{ height: 480 }} /> });
```

- [ ] **Step 2: Memoize cells/stars**

Wrap `Cell` and `Star` default exports in `React.memo` with prop equality on the fields that affect render (`role_id`, `dimmed`, `focused`, star identity). Verify the board still updates on year/month change.

- [ ] **Step 3: Virtualize long lists**

For `lich-su` and chat history, render with windowing. Use a minimal self-contained virtualizer (no new dependency): render only items intersecting the scroll viewport via an `IntersectionObserver`-gated list, OR cap+lazy-append. Add a comment documenting the chosen approach. Verify smooth scroll with 80+ items.

- [ ] **Step 4: Verify no regressions + commit**

Run: `npx tsc --noEmit && npm run lint && npm run build`.

```bash
git add -A web/src
git commit -m "perf(web): lazy panes, memoized cells, virtualized lists"
```

---

### Task 18: i18n coverage guard

**Files:**
- Create: `web/src/i18n/coverage.test.ts`

- [ ] **Step 1: Write the coverage scanner test**

`web/src/i18n/coverage.test.ts`:

```ts
import assert from "node:assert/strict";
import test from "node:test";
import { readdirSync, readFileSync, statSync } from "node:fs";
import { join } from "node:path";

// Fails if a .tsx under app/ or components/ contains a Vietnamese-diacritic
// string literal in JSX text — i.e. a hardcoded label that bypassed the catalog.
const ROOTS = ["src/app", "src/components"];
const VIET = /[àáạảãâầấậẩẫăằắặẳẵèéẹẻẽêềếệểễìíịỉĩòóọỏõôồốộổỗơờớợởỡùúụủũưừứựửữỳýỵỷỹđ]/i;
const ALLOW = /i18n|\.test\.tsx?$/;

function walk(dir: string, out: string[] = []): string[] {
  for (const name of readdirSync(dir)) {
    const p = join(dir, name);
    if (statSync(p).isDirectory()) walk(p, out);
    else if (p.endsWith(".tsx")) out.push(p);
  }
  return out;
}

test("no hardcoded Vietnamese JSX text outside the catalog", () => {
  const offenders: string[] = [];
  for (const root of ROOTS) {
    for (const file of walk(join("web", root))) {
      if (ALLOW.test(file)) continue;
      const src = readFileSync(file, "utf8");
      // JSX text between > and < (rough but effective for chrome strings).
      for (const m of src.matchAll(/>([^<>{}\n]+)</g)) {
        if (VIET.test(m[1])) offenders.push(`${file}: ${m[1].trim()}`);
      }
    }
  }
  assert.deepEqual(offenders, [], `Un-catalogued Vietnamese text:\n${offenders.join("\n")}`);
});
```

> Run path note: invoked from repo root as `node --test web/src/i18n/coverage.test.ts` (paths are repo-relative); the `web/` prefix in `walk` handles that. If run from `web/`, drop the `web/` prefix — pick one and make the script consistent.

- [ ] **Step 2: Run it and fix every offender**

Run: `node --test web/src/i18n/coverage.test.ts`
Expected: initially lists any leftover hardcoded strings. Add catalog keys for each and replace with `t(...)` until the test passes (empty offenders).

- [ ] **Step 3: Add to the test script glob (already covered) + commit**

```bash
git add web/src/i18n/coverage.test.ts web/src/i18n/vi.ts
git commit -m "test(i18n): enforce catalog coverage for JSX text"
```

---

### Task 19: Performance gates + final verification

**Files:** none (verification + docs)

- [ ] **Step 1: Bundle budget check**

Run: `cd web && npm run build`. Record the First Load JS for `/luan-giai` from Next's output. Assert ≤ ~180 KB gzipped for the initial route; if over, split/lazy more (the chat surface is the likely heavy pane — lazy-load its markdown renderer).

- [ ] **Step 2: Web Vitals + Lighthouse**

Run `npm start`; with Playwright/Lighthouse on a mobile emulation profile, capture Performance score and LCP/INP/CLS. Gate: Performance ≥ 90, LCP ≤ 2.5s, INP ≤ 200ms, CLS ≤ 0.1. Fix the worst offender and re-measure.

- [ ] **Step 3: Full acceptance pass**

Walk every acceptance criterion in the spec (§12) and confirm with Playwright across 390/800/1280px: shell + 4 routes, EntityInspector (sheet + slide-over), board parity, i18n coverage test green, theme toggle + persistence, native-feel + installable PWA, perf gates, offline fallback + recovery, no backend changes.

- [ ] **Step 4: Final commit**

```bash
git add -A
git commit -m "chore(web): P1 performance gates + acceptance verification"
```

---

## Self-Review

**1. Spec coverage**

| Spec section | Task(s) |
|---|---|
| §4.1 responsive shell | 5, 8 |
| §4.2 routing + chart bootstrap lift | 6, 8, 12 |
| §4.3 component decomposition | 8, 9, 10, 11, 12 |
| §4.4 EntityInspector + chat bridge | 13, 14, 15 |
| §5 i18n catalog + guard | 1, 2, 18 |
| §6 design tokens | 3, 4 |
| §7 native-feel + PWA | 13, 14, 16 |
| §8 performance baseline + gates | 17, 19 |
| §9 data flow / no backend change | 6, 10 (relocation only) |
| §10 error handling (offline/recovery, i18n errors) | 6, 10, 18 |
| §11 testing | every task; gates in 19 |
| §12 acceptance criteria | 19 |

No spec section is unaddressed.

**2. Placeholder scan:** Code steps contain full code; mechanical moves give exact `git mv`/`git rm` + import-fix instructions and the precise source line ranges to port. No "TODO/handle edge cases/similar to Task N".

**3. Type/name consistency:** `t()` / `useT()` / `MessageKey` (Tasks 1–2) are used consistently in nav and components. `useIsDesktop()` / `BREAKPOINTS.desktop` = 1024 align across Tasks 5, 8, 15. `ChartProvider`/`useChartContext().recoverChart` consistent (6, 10, 15). Entity-address format `palace:${role_id}` flagged to reuse the existing `roleSlug` helper (Task 15) to match what `ChatSurface` expects.

**Open execution note:** Tasks 9–10 port large JSX blocks by line range from the pre-refactor `Observatory`/`FocusDrawer`; the executing agent should keep those files until Task 12 so the source is available to copy, exactly as sequenced.
