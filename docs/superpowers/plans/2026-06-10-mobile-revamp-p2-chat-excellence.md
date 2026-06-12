# Mobile Revamp P2 — Agent-Chat Excellence — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Elevate the agent chat to Claude/ChatGPT/Cursor level — live activity narration (no raw trace), smooth word-by-word streaming, a cosmic loading feel, and an inline chart artifact — by enhancing `ChatSurface`'s presentation layer only.

**Architecture:** `ChatSurface` stays the orchestrator (threads, polling, `applyRunEvent`); rendering moves into focused presentational components. Reuses existing poll-event data (`progressSteps`, streamed `delta` text, sections) + the chart store + the `Board` engine. No backend/DTO/event/API changes.

**Tech Stack:** Next 16, React 19, TypeScript, `motion`, `react-markdown`, Zustand, Node v26. Tests: `node --test` for pure logic; Playwright for UI (live needs a `2415ed3`+ backend exposing `/events`).

**Spec:** `docs/superpowers/specs/2026-06-10-mobile-revamp-p2-chat-excellence-design.md`

---

## Conventions for every task
- Work in worktree `/Users/tudo/repo/psn/tuvi-ai/.claude/worktrees/mobile-revamp-p1`; run `node`/`npm` from `web/`.
- **LOCAL ONLY — no Docker rebuild.** Dev server: launch config `web-worktree` (port 3940). Backend reachability is not guaranteed; rely on gates + unit tests; Playwright live only if `/events` is reachable.
- **Commits:** Conventional Commits, **NO** `Co-Authored-By`/AI attribution. After each commit run `git status --porcelain` and confirm empty.
- Gates each task: `npx tsc --noEmit`, `npm run lint` (NO `react-hooks/set-state-in-effect`), `npm test`, `npm run build` — all clean.
- **i18n:** new user-visible strings go in `web/src/i18n/vi.ts` via `t()`; the coverage test allowlists `ChatSurface.tsx` but NOT the new component files, so their text must be catalogued.

## Current integration points (verified)
- `ChatSurface.tsx`: `AgentWorkspace` (~1185) renders `agent-reading-shell` = `AgentThreadTabs` + `AgentProgress` (~1283, gated on `activeThread.progressOpen`) + `agent-article` mapping `AgentMarkdown` per section (~1292, last section gets `running`). `AgentMarkdown` (~1350) → `MarkdownView` (~1372) → `ReactMarkdown` (~1385). `AgentProgress` (~1503) renders `progressSteps` + memory, collapsible.
- `AnalysisSection = { title; markdown; role?; messageId?; status? }`. `AgentThread` has `sections`, `progressSteps: string[]`, `status`, `target`, `focusCell`, `entityAddr`.
- `Board` props: `{ board, focusedRoleId, dimmed, hoveredBranchId?, viewMonth, onCellHover, onCellClick, onStarClick }`.
- Store: `useChartStore()` → `board`, `birthInput`, `setFocusedRoleId`, `setDimmed`. `next/navigation` `useRouter` for opening `/la-so`.

## File structure (P2)
```
web/src/components/chat/
  useSmoothStream.ts        # CREATE: advanceReveal() + useSmoothStream() hook
  useSmoothStream.test.ts   # CREATE: node --test for advanceReveal
  SmoothStreamText.tsx      # CREATE: progressive reveal wrapper around MarkdownView
  activity.ts               # CREATE: currentActivity() + done-summary helpers
  activity.test.ts          # CREATE: node --test for currentActivity
  StatusLine.tsx            # CREATE: live activity line / done summary / error
  ActivityLog.tsx           # CREATE: collapsible full step list
  ChartArtifactCard.tsx     # CREATE: read-only mini board + open
  ChatSurface.tsx           # MODIFY: wire components into AgentWorkspace/AgentMarkdown
  (AgentMarkdown/MarkdownView stay in ChatSurface; MarkdownView gets exported for reuse)
web/src/app/globals.css     # MODIFY: append P2 styles (status line, activity log, artifact, skeleton, cursor)
web/src/i18n/vi.ts          # MODIFY: add chat.* keys
```

---

## Task 1: Smooth-reveal core + hook

**Files:** Create `web/src/components/chat/useSmoothStream.ts`, `web/src/components/chat/useSmoothStream.test.ts`

- [ ] **Step 1: Write the failing test**

`web/src/components/chat/useSmoothStream.test.ts`:
```ts
import assert from "node:assert/strict";
import test from "node:test";

import { advanceReveal } from "./useSmoothStream.ts";

test("advances by whole words from the current cursor", () => {
  const full = "Năm nay sự nghiệp khởi sắc";
  // from 0, add 2 words -> end index after "Năm nay"
  const next = advanceReveal(full, 0, 2);
  assert.equal(full.slice(0, next), "Năm nay");
});

test("never exceeds full length", () => {
  const full = "Mệnh Vô Chính Diệu";
  assert.equal(advanceReveal(full, 0, 999), full.length);
});

test("returns cursor unchanged when wordsToAdd is 0", () => {
  const full = "Tử Vi";
  assert.equal(advanceReveal(full, 2, 0), 2);
});

test("reveals the trailing partial word boundary, not mid-word", () => {
  const full = "Thiên Cơ hội Thái Dương";
  const next = advanceReveal(full, 0, 1);
  assert.equal(full.slice(0, next), "Thiên");
});

test("from a mid-string cursor, advances to the next word boundaries", () => {
  const full = "a bb ccc dddd";
  const afterTwo = advanceReveal(full, 0, 2); // "a bb"
  const afterFour = advanceReveal(full, afterTwo, 2); // "a bb ccc dddd"
  assert.equal(full.slice(0, afterFour), "a bb ccc dddd");
});
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd web && node --test src/components/chat/useSmoothStream.test.ts`
Expected: FAIL — module not found.

- [ ] **Step 3: Implement**

`web/src/components/chat/useSmoothStream.ts`:
```ts
"use client";

import { useEffect, useRef, useState } from "react";

// Pure reveal math: from `cursor`, advance over `wordsToAdd` whole words and
// return the new cursor (index into `full`). Reveals up to and including the
// next run of non-whitespace, stopping at word boundaries; never exceeds length.
export function advanceReveal(full: string, cursor: number, wordsToAdd: number): number {
  let i = Math.min(Math.max(cursor, 0), full.length);
  for (let w = 0; w < wordsToAdd && i < full.length; w += 1) {
    // skip leading whitespace
    while (i < full.length && /\s/.test(full[i])) i += 1;
    // consume the word
    while (i < full.length && !/\s/.test(full[i])) i += 1;
  }
  return i;
}

const WORDS_PER_TICK = 2;
const TICK_MS = 55;

function prefersReducedMotion(): boolean {
  return typeof window !== "undefined"
    && typeof window.matchMedia === "function"
    && window.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

// Reveals `full` progressively while `active`. When inactive or reduced-motion,
// returns `full` immediately. Catches up (never lags > a bounded amount) by
// jumping to full length if the source surges far ahead.
export function useSmoothStream(full: string, active: boolean): { text: string; revealing: boolean } {
  const [cursor, setCursor] = useState(full.length);
  const cursorRef = useRef(cursor);
  cursorRef.current = cursor;

  useEffect(() => {
    if (!active || prefersReducedMotion()) {
      setCursor(full.length);
      return;
    }
    // If source jumped far ahead (e.g. a poll batch), keep a bounded backlog.
    if (full.length - cursorRef.current > 800) {
      setCursor(full.length - 800);
    }
    if (cursorRef.current >= full.length) return;
    const id = window.setInterval(() => {
      const nextCursor = advanceReveal(full, cursorRef.current, WORDS_PER_TICK);
      cursorRef.current = nextCursor;
      setCursor(nextCursor);
      if (nextCursor >= full.length) window.clearInterval(id);
    }, TICK_MS);
    return () => window.clearInterval(id);
  }, [full, active]);

  const text = active && !prefersReducedMotion() ? full.slice(0, cursor) : full;
  return { text, revealing: active && cursor < full.length };
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd web && node --test src/components/chat/useSmoothStream.test.ts`
Expected: PASS (5 tests).

- [ ] **Step 5: Commit**
```bash
git add web/src/components/chat/useSmoothStream.ts web/src/components/chat/useSmoothStream.test.ts
git commit -m "feat(chat): add smooth-reveal core + useSmoothStream hook"
```

---

## Task 2: SmoothStreamText + wire into the streaming section

**Files:** Create `web/src/components/chat/SmoothStreamText.tsx`; Modify `web/src/components/chat/ChatSurface.tsx` (export `MarkdownView`; use SmoothStreamText for the running section); Modify `web/src/app/globals.css` (cursor).

- [ ] **Step 1: Export `MarkdownView` from ChatSurface**

In `ChatSurface.tsx`, change `function MarkdownView(` to `export function MarkdownView(` so the new component can reuse it. (It renders `ReactMarkdown` with `headingPrefix` + `onRefClick`.)

- [ ] **Step 2: Create `SmoothStreamText.tsx`**
```tsx
"use client";

import { useSmoothStream } from "./useSmoothStream";
import { MarkdownView } from "./ChatSurface";

// Progressive word-by-word reveal of a streaming markdown section.
// `active` = this section is currently streaming. When inactive, renders full.
export function SmoothStreamText({
  markdown,
  active,
  headingPrefix,
  onRefClick,
}: {
  markdown: string;
  active: boolean;
  headingPrefix?: string;
  onRefClick?: (roleName: string) => void;
}) {
  const { text, revealing } = useSmoothStream(markdown, active);
  return (
    <div className={`smooth-stream${revealing ? " revealing" : ""}`}>
      <MarkdownView markdown={text} headingPrefix={headingPrefix} onRefClick={onRefClick} />
    </div>
  );
}
```

- [ ] **Step 3: Use it for the running section in `AgentMarkdown`**

In `ChatSurface.tsx`'s `AgentMarkdown` (~1350), where it currently renders `<MarkdownView markdown={section.markdown} … />`: when `running` is true for this (last, assistant) section, render `<SmoothStreamText markdown={section.markdown} active={running} headingPrefix={…} onRefClick={onRefClick} />` instead; otherwise keep `<MarkdownView …>` as-is. Import `SmoothStreamText`. (Read the current `AgentMarkdown` body to preserve its `headingPrefix`/section-title logic exactly; only swap the body renderer for the running case.)

- [ ] **Step 4: Add the cosmic cursor CSS** — append to `globals.css`:
```css
.smooth-stream.revealing > *:last-child::after {
  content: "▍";
  color: var(--accent);
  margin-left: 1px;
  animation: smooth-cursor 1s steps(2) infinite;
}
@keyframes smooth-cursor { 50% { opacity: 0; } }
@media (prefers-reduced-motion: reduce) { .smooth-stream.revealing > *:last-child::after { display: none; } }
```

- [ ] **Step 5: Verify**

Run: `cd web && npx tsc --noEmit && npm run lint && npm run build`
Expected: clean. (No import cycle error: `SmoothStreamText` imports `MarkdownView` from `ChatSurface`, and `ChatSurface` imports `SmoothStreamText` — Next/TS handle this module cycle since usage is at render time, but if tsc/build flags a cycle, move `MarkdownView` into its own file `web/src/components/chat/MarkdownView.tsx` and import it from both. Prefer extracting `MarkdownView` to its own file if any cycle warning appears.)

- [ ] **Step 6: Commit**
```bash
git add web/src/components/chat/SmoothStreamText.tsx web/src/components/chat/ChatSurface.tsx web/src/app/globals.css
git commit -m "feat(chat): smooth word-by-word reveal for streaming answers"
```

---

## Task 3: Activity helpers + StatusLine + ActivityLog

**Files:** Create `web/src/components/chat/activity.ts`, `activity.test.ts`, `StatusLine.tsx`, `ActivityLog.tsx`; Modify `web/src/i18n/vi.ts`, `web/src/app/globals.css`.

- [ ] **Step 1: Write the failing test for the activity helper**

`web/src/components/chat/activity.test.ts`:
```ts
import assert from "node:assert/strict";
import test from "node:test";

import { currentActivity } from "./activity.ts";

test("returns the last step while running", () => {
  assert.equal(currentActivity(["Đang tổng hợp", "Đang đối chiếu cách cục"]), "Đang đối chiếu cách cục");
});

test("returns empty string when no steps", () => {
  assert.equal(currentActivity([]), "");
});
```

- [ ] **Step 2: Run → fail**

Run: `cd web && node --test src/components/chat/activity.test.ts` → FAIL (module not found).

- [ ] **Step 3: Implement `activity.ts`**
```ts
// Derives the single "current activity" phrase from the accumulated step log.
export function currentActivity(steps: string[]): string {
  return steps.length > 0 ? steps[steps.length - 1] : "";
}
```

- [ ] **Step 4: Run → pass**

Run: `cd web && node --test src/components/chat/activity.test.ts` → PASS (2 tests).

- [ ] **Step 5: Add i18n keys** to `web/src/i18n/vi.ts` under a new `chat` group:
```ts
  chat: {
    preparing: "Thầy Tử Vi đang chuẩn bị…",
    thinking: "Thầy Tử Vi đang luận…",
    activityToggle: "Tiến trình · {count} bước",
    activityDone: "Đã hoàn tất · {count} bước",
    activityError: "Phiên luận giải gặp lỗi",
    artifactTitle: "Lá số của bạn",
    artifactOpen: "Mở lá số",
  },
```

- [ ] **Step 6: Implement `StatusLine.tsx`**
```tsx
"use client";

import { t } from "@/i18n/t";

export function StatusLine({
  status,
  activity,
  stepCount,
  errorText,
  logOpen,
  onToggleLog,
}: {
  status: "running" | "done" | "error" | "saved" | "interrupted";
  activity: string;
  stepCount: number;
  errorText?: string;
  logOpen: boolean;
  onToggleLog: () => void;
}) {
  if (status === "error") {
    return <div className="status-line status-error">⚠ {errorText || t("chat.activityError")}</div>;
  }
  const running = status === "running" || status === "interrupted";
  return (
    <div className={`status-line${running ? " running" : ""}`}>
      {running
        ? <span className="status-current"><span className="orbit" aria-hidden="true" /> {activity || t("chat.thinking")}</span>
        : <span className="status-done">{t("chat.activityDone", { count: stepCount })}</span>}
      {stepCount > 0 && (
        <button type="button" className="status-toggle" onClick={onToggleLog} aria-expanded={logOpen}>
          {logOpen ? "⌃" : "⌄"} {t("chat.activityToggle", { count: stepCount })}
        </button>
      )}
    </div>
  );
}
```

- [ ] **Step 7: Implement `ActivityLog.tsx`**
```tsx
"use client";

export function ActivityLog({ steps, open }: { steps: string[]; open: boolean }) {
  if (!open || steps.length === 0) return null;
  return (
    <ul className="activity-log">
      {steps.map((step, i) => {
        const last = i === steps.length - 1;
        return (
          <li key={i} className={`activity-step${last ? " current" : " done"}`}>
            <span className="activity-dot" aria-hidden="true" />
            <span>{step}</span>
          </li>
        );
      })}
    </ul>
  );
}
```

- [ ] **Step 8: Add CSS** — append to `globals.css`:
```css
.status-line { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; font-size: 13px; color: var(--text-muted); padding: 6px 0; }
.status-line .status-current { display: inline-flex; align-items: center; gap: 7px; color: var(--accent-2); }
.status-line .status-done { color: var(--text-faint); }
.status-line.status-error { color: var(--bad); }
.status-toggle { background: none; border: none; color: var(--text-faint); font-size: 12px; cursor: pointer; padding: 2px 4px; }
.orbit { width: 13px; height: 13px; border-radius: 50%; border: 1.5px solid rgba(216,181,102,.35); border-top-color: var(--accent); animation: orbit-spin .9s linear infinite; }
@keyframes orbit-spin { to { transform: rotate(360deg); } }
.activity-log { list-style: none; margin: 4px 0 8px; padding: 8px 10px; border-left: 2px solid var(--hairline); display: flex; flex-direction: column; gap: 6px; }
.activity-step { display: flex; align-items: flex-start; gap: 8px; font-size: 12.5px; color: var(--text-faint); }
.activity-step.current { color: var(--text-muted); }
.activity-dot { width: 10px; height: 10px; border-radius: 50%; margin-top: 3px; flex-shrink: 0; background: rgba(103,210,143,.3); }
.activity-step.current .activity-dot { background: none; border: 1.5px solid var(--accent); border-top-color: transparent; animation: orbit-spin .9s linear infinite; }
@media (prefers-reduced-motion: reduce) { .orbit, .activity-step.current .activity-dot { animation: none; } }
```

- [ ] **Step 9: Verify + commit**

Run: `cd web && node --test src/components/chat/activity.test.ts && npx tsc --noEmit && npm run lint && npm run build`
```bash
git add web/src/components/chat/activity.ts web/src/components/chat/activity.test.ts web/src/components/chat/StatusLine.tsx web/src/components/chat/ActivityLog.tsx web/src/i18n/vi.ts web/src/app/globals.css
git commit -m "feat(chat): add StatusLine + ActivityLog activity narration"
```

---

## Task 4: Wire StatusLine/ActivityLog into AgentWorkspace (replace AgentProgress)

**Files:** Modify `web/src/components/chat/ChatSurface.tsx`.

- [ ] **Step 1: Replace the `AgentProgress` usage**

In `AgentWorkspace` (~1283), replace the `<AgentProgress … />` block with:
```tsx
<StatusLine
  status={activeThread.status}
  activity={currentActivity(activeThread.progressSteps)}
  stepCount={activeThread.progressSteps.length}
  errorText={activeThread.progressSteps[activeThread.progressSteps.length - 1]}
  logOpen={activeThread.progressOpen}
  onToggleLog={() => onToggleProgress(activeThread.id)}
/>
<ActivityLog steps={activeThread.progressSteps} open={activeThread.progressOpen} />
```
Import `StatusLine`, `ActivityLog`, and `currentActivity` from their new files. Keep `onToggleProgress` wiring (it already flips `progressOpen`). Remove the old `AgentProgress` component definition (~1503) and its now-unused props if nothing else references it (grep first: `grep -n AgentProgress src/components/chat/ChatSurface.tsx`).

- [ ] **Step 2: Default the log collapsed while running**

Ensure new running threads start with `progressOpen: false` (StatusLine shows the current step; the log is opt-in). Check `createThread`/`startDurableAnalysis` set `progressOpen: false` (they already do per current code); leave `progressOpen` true only for interrupted/reconnect states.

- [ ] **Step 3: Verify**

Run: `cd web && npx tsc --noEmit && npm run lint && npm run build` → clean. `grep -n "AgentProgress" src/components/chat/ChatSurface.tsx` → no dangling references.

- [ ] **Step 4: Commit**
```bash
git add web/src/components/chat/ChatSurface.tsx
git commit -m "feat(chat): replace progress panel with StatusLine + ActivityLog"
```

---

## Task 5: ChartArtifactCard + cosmic loading skeleton

**Files:** Create `web/src/components/chat/ChartArtifactCard.tsx`; Modify `web/src/components/chat/ChatSurface.tsx`, `web/src/app/globals.css`.

- [ ] **Step 1: Create `ChartArtifactCard.tsx`**
```tsx
"use client";

import { Board } from "@/components/chart/Board";
import { t } from "@/i18n/t";
import type { BoardDTO } from "@/lib/types";

const NO_OP = () => {};

// Read-only, inert mini board that anchors a reading. Tap → open full Lá số.
export function ChartArtifactCard({
  board,
  subtitle,
  onOpen,
}: {
  board: BoardDTO;
  subtitle: string;
  onOpen: () => void;
}) {
  return (
    <button type="button" className="artifact-card" onClick={onOpen} aria-label={t("chat.artifactOpen")}>
      <span className="artifact-head">📜 {t("chat.artifactTitle")} <span className="artifact-expand" aria-hidden="true">⤢</span></span>
      <span className="artifact-board" aria-hidden="true">
        <Board
          board={board}
          focusedRoleId={null}
          dimmed={false}
          hoveredBranchId={null}
          viewMonth={0}
          onCellHover={NO_OP}
          onCellClick={NO_OP}
          onStarClick={NO_OP}
        />
      </span>
      {subtitle && <span className="artifact-sub">{subtitle}</span>}
    </button>
  );
}
```

- [ ] **Step 2: Render it at the top of a chart/palace reading + add the loading skeleton**

In `ChatSurface.tsx`'s `AgentWorkspace`, inside `agent-reading-shell`, BEFORE the `agent-article`: when `board` exists and `activeThread.target === "chart" || activeThread.target === "palace"`, render:
```tsx
<ChartArtifactCard
  board={board}
  subtitle={activeThread.subtitle}
  onOpen={() => router.push("/la-so")}
/>
```
Source `board` from `useChartStore()` and `router` from `useRouter()` (already imported for the `?entity=` bridge; if not, add `import { useRouter } from "next/navigation"` and `const router = useRouter()` in the component that renders this — pass `board`/`onOpen` down to `AgentWorkspace` as props rather than calling hooks inside it if `AgentWorkspace` is a child component). Read the current structure: if `AgentWorkspace` is a separate function component, thread `board` and an `onOpenChart` callback through its props (mirror how other data reaches it).

Loading skeleton: when `activeThread.status === "running"` and the active assistant section has empty markdown (no text yet), render a cosmic skeleton ABOVE/inside the article:
```tsx
<div className="agent-skeleton" aria-hidden="true">
  <span className="skeleton skel-line" /><span className="skeleton skel-line short" /><span className="skeleton skel-line" />
</div>
```
(Show it only until the first delta text arrives.)

- [ ] **Step 3: Add CSS** — append to `globals.css`:
```css
.artifact-card { display: flex; flex-direction: column; gap: 7px; align-items: stretch; width: 100%; max-width: 320px; margin: 4px 0 12px; padding: 10px; background: var(--surface); border: 1px solid var(--hairline-strong); border-radius: var(--radius-md); cursor: pointer; text-align: left; }
.artifact-head { display: flex; justify-content: space-between; align-items: center; font-size: 13px; color: var(--accent); }
.artifact-board { display: block; width: 120px; height: 120px; margin: 0 auto; overflow: hidden; pointer-events: none; }
.artifact-board > * { transform: scale(0.16); transform-origin: top left; width: 700px; height: 700px; }
.artifact-sub { font-size: 11.5px; color: var(--text-faint); text-align: center; }
.agent-skeleton { display: flex; flex-direction: column; gap: 8px; padding: 8px 0; }
.skel-line { height: 12px; border-radius: 6px; } .skel-line.short { width: 60%; }
```
(The `transform: scale(0.16)` on a 700px board → ~112px; adjust the scale/box so the mini board fits the 120px frame — verify visually and tweak the scale factor to match the board's real rendered size.)

- [ ] **Step 4: Verify**

Run: `cd web && npx tsc --noEmit && npm run lint && npm run build` → clean.

- [ ] **Step 5: Commit**
```bash
git add web/src/components/chat/ChartArtifactCard.tsx web/src/components/chat/ChatSurface.tsx web/src/app/globals.css
git commit -m "feat(chat): inline chart artifact card + cosmic loading skeleton"
```

---

## Task 6: Markdown/typography polish + final verification

**Files:** Modify `web/src/app/globals.css` (agent-article typography); verify-only otherwise.

- [ ] **Step 1: Polish the agent-article typography**

Append to `globals.css` (consume tokens; adopt Minimal spacing — adjust selectors to match the real `.agent-article` markup you see in ChatSurface):
```css
.agent-article { line-height: 1.7; font-size: 15px; color: var(--text); }
.agent-article h2 { font-family: var(--font-cormorant, serif); font-size: 1.45rem; color: var(--accent); margin: 1.4em 0 0.5em; }
.agent-article h3 { font-size: 1.05rem; color: var(--text); margin: 1.1em 0 0.4em; }
.agent-article p { margin: 0 0 0.85em; }
.agent-article ul, .agent-article ol { margin: 0 0 0.85em; padding-left: 1.3em; }
.agent-article li { margin: 0.2em 0; }
.agent-article table { width: 100%; border-collapse: collapse; margin: 0.8em 0; font-size: 13.5px; }
.agent-article th, .agent-article td { border: 1px solid var(--hairline); padding: 6px 9px; text-align: left; }
.agent-article a, .agent-article .palace-ref { color: var(--accent-2); cursor: pointer; }
```

- [ ] **Step 2: Confirm palace ref-click still works**

`grep -n "onRefClick\|palace-ref" src/components/chat/ChatSurface.tsx` — confirm the markdown renderer still wires palace references to `onRefClick` (which sets `setFocusedRoleId`/`setDimmed`). No code change unless broken.

- [ ] **Step 3: Full gate run**

Run: `cd web && node --test 'src/**/*.test.ts' && npx tsc --noEmit && npm run lint && npm run build`
Expected: all tests pass (incl. i18n coverage), tsc/lint/build clean.

- [ ] **Step 4: Live Playwright check (if backend reachable on `/events`)**

Start `web-worktree` (port 3940). On `/luan-giai`, trigger a reading and verify: StatusLine shows a running phrase + spinner; "Tiến trình · N bước" expands the ActivityLog; text reveals smoothly (not in poll-sized jumps); artifact card renders at the top of a chart reading and ⤢ opens `/la-so`; on done, StatusLine collapses to "Đã hoàn tất · N bước"; toggle OS reduced-motion → text appears instantly. **If `/events` is unreachable (backend predates `2415ed3`), record the live gap and rely on the unit tests + gates** (same constraint as P1's T19).

- [ ] **Step 5: Commit**
```bash
git add web/src/app/globals.css
git commit -m "feat(chat): polish agent-article typography"
```

---

## Self-Review

**1. Spec coverage**

| Spec section | Task(s) |
|---|---|
| §2 narration (live status + collapsible log) | 3, 4 |
| §2 chart artifact | 5 |
| §2 smooth streaming | 1, 2 |
| §2 cosmic loading | 3 (spinner), 5 (skeleton) |
| §4.1 StatusLine / §4.2 ActivityLog | 3, 4 |
| §4.3 SmoothStreamText + useSmoothStream | 1, 2 |
| §4.4 ChartArtifactCard | 5 |
| §4.5 AgentMessage + markdown polish | 2 (reveal), 6 (typography/refs) |
| §6 error handling (status error, flush) | 3 (StatusLine error), 2 (reveal inactive on done/error) |
| §7 testing | 1, 3 (unit), 6 (gates + live) |
| §8 acceptance criteria | 6 |

All spec sections mapped. (Note: §4.5 `AgentMessage` is realized by composing the artifact + StatusLine/ActivityLog + SmoothStreamText inside the existing `AgentMarkdown`/`AgentWorkspace` rather than a separate wrapper file — an intentional simplification to avoid restructuring the working render tree; flagged here so it isn't read as a gap.)

**2. Placeholder scan:** Complete code for all new files + tests; CSS provided; integration steps reference exact current anchors (`AgentMarkdown` ~1350, `AgentProgress` ~1283/1503) with instructions to read-and-preserve surrounding logic. The artifact scale factor (0.16) is flagged for visual tweak — not a placeholder but a calibrate-on-verify value.

**3. Type/name consistency:** `advanceReveal`/`useSmoothStream` (Task 1) used in Task 2; `currentActivity` (Task 3) used in Task 4; `StatusLine`/`ActivityLog` props match between definition (Task 3) and usage (Task 4); `ChartArtifactCard` props (`board`, `subtitle`, `onOpen`) match definition (Task 5) and usage; `MarkdownView` exported in Task 2 and consumed by `SmoothStreamText`; catalog keys (`chat.*`) defined in Task 3 used in Tasks 3/5.

**Known risk to watch (from spec §9):** the `MarkdownView` import cycle (SmoothStreamText ↔ ChatSurface) — Task 2 Step 5 instructs extracting `MarkdownView` to its own file if tsc/build flags a cycle.
