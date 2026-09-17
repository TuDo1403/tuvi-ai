# Classic Theme System Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make the approved Classic appearance mode visible in the local Tu Vi web app.

**Architecture:** Add a persisted `appearanceMode` alongside the existing `viewMode`, expose it through the rail, and scope all Classic visual changes under `.app.theme-classic`. Reuse current board, drawer, graph, analysis, and timeline components so behavior stays unchanged.

**Tech Stack:** Next.js 16, React 19, Zustand persist store, CSS in `web/src/app/globals.css`.

---

### Task 1: Persist Appearance Mode

**Files:**
- Modify: `web/src/store/chart.ts`

- [ ] **Step 1: Add appearance mode state and action**

Update `web/src/store/chart.ts` so it defines:

```ts
type AppearanceMode = "modern" | "classic";
```

Add to `ChartState`:

```ts
appearanceMode: AppearanceMode;
setAppearanceMode: (mode: AppearanceMode) => void;
```

Add defaults/actions in the store:

```ts
appearanceMode: "modern",
setAppearanceMode: (mode) => set({ appearanceMode: mode }),
```

Persist it:

```ts
appearanceMode: state.appearanceMode,
```

- [ ] **Step 2: Run typecheck for store changes**

Run:

```bash
cd web && npx tsc --noEmit
```

Expected: no TypeScript errors from `appearanceMode`.

### Task 2: Wire Theme Control

**Files:**
- Modify: `web/src/components/Observatory.tsx`
- Modify: `web/src/components/Rail.tsx`

- [ ] **Step 1: Read and apply appearance mode in `Observatory`**

Destructure `appearanceMode` and `setAppearanceMode` from `useChartStore()`.

Change the app wrapper to:

```tsx
<div className={`app theme-${appearanceMode}`}>
```

Pass the mode into `Rail`:

```tsx
appearanceMode={appearanceMode}
onAppearanceModeChange={setAppearanceMode}
```

- [ ] **Step 2: Add rail props and segmented control**

In `Rail.tsx`, extend props:

```ts
appearanceMode: "modern" | "classic";
onAppearanceModeChange: (mode: "modern" | "classic") => void;
```

Render a new segmented control before the chart/view toggle:

```tsx
<div className="appearance-tabs" aria-label="Appearance mode">
  <button
    type="button"
    className={appearanceMode === "modern" ? "on" : ""}
    onClick={() => onAppearanceModeChange("modern")}
  >
    Modern
  </button>
  <button
    type="button"
    className={appearanceMode === "classic" ? "on" : ""}
    onClick={() => onAppearanceModeChange("classic")}
  >
    Classic
  </button>
</div>
```

- [ ] **Step 3: Run typecheck**

Run:

```bash
cd web && npx tsc --noEmit
```

Expected: no prop or store type errors.

### Task 3: Add Classic CSS Theme

**Files:**
- Modify: `web/src/app/globals.css`

- [ ] **Step 1: Add base appearance tabs CSS**

Add `.appearance-tabs` styles next to `.viewtabs`. Modern/default uses the current brass/amethyst vocabulary.

- [ ] **Step 2: Add scoped `.theme-classic` overrides**

Append a Classic theme section before the responsive media queries. It must restyle:

```css
.theme-classic
.theme-classic .sky
.theme-classic .starfield
.theme-classic .grain
.theme-classic .rail
.theme-classic .stage
.theme-classic .aside
.theme-classic .scrubber
.theme-classic .board
.theme-classic .cell
.theme-classic .core
.theme-classic .star
.theme-classic .flow-layer
.theme-classic .markers .mk
.theme-classic .drawer-tabs
.theme-classic .agent-window
.theme-classic .agent-workspace-side
.theme-classic .agent-article
.theme-classic .agent-ask
.theme-classic .form
.theme-classic .toast
```

Use warm paper backgrounds, black rules, low radius, compact typography, red/green/orange semantic star treatment, and flat selected states.

- [ ] **Step 3: Preserve slider behavior**

Only style existing scrubber selectors:

```css
.theme-classic .track
.theme-classic .rail-line
.theme-classic .tick
.theme-classic .head-now
.theme-classic .months .m
```

Do not change `Scrubber.tsx` behavior or layout logic.

- [ ] **Step 4: Run lint/build**

Run:

```bash
cd web && npm run lint
cd web && npx tsc --noEmit
cd web && npm run build
```

Expected: all pass.

### Task 4: Browser Verification

**Files:**
- No planned source changes.

- [ ] **Step 1: Start or reuse local dev server**

Run:

```bash
cd web && npm run dev
```

Expected: app available on `http://localhost:3939`.

- [ ] **Step 2: Verify Modern and Classic**

In browser:

1. Load `http://localhost:3939`.
2. Confirm app content is not blank and has no framework overlay.
3. Click `Classic`.
4. Confirm the rail, board, scrubber, drawer, and app background visibly switch to paper/classic styling.
5. Reload and confirm Classic remains selected.
6. Click `Modern` and confirm the dark observatory theme returns.

- [ ] **Step 3: Verify interactions**

In browser Classic mode:

1. Drag or click the year slider and confirm year changes.
2. Click `Bản mệnh` and confirm reset.
3. Click a month button and confirm monthly selection changes.
4. Click a palace and confirm the drawer focuses it.
5. Click a star and confirm star detail appears.
6. Switch `Địa Bàn` / `Tinh Đồ` and confirm it remains independent from Classic/Modern.

- [ ] **Step 4: Verify mobile**

Use a mobile viewport around `390x844`. Confirm board, rail, scrubber slider, and drawer do not overlap or clip primary content.
