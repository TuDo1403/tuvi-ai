# Mobile Revamp — P2: Agent-Chat Excellence

**Date:** 2026-06-10
**Status:** Approved design, ready for implementation planning
**Depends on:** P1 (chat-first shell) — branch `feat/mobile-revamp-p1`. Builds directly on `web/src/components/chat/ChatSurface.tsx` (now GET-polling).

---

## 1. Summary

Elevate the relocated agent chat to a Claude/ChatGPT/Cursor-level experience by enhancing its **presentation layer only** — no backend changes, no new event types. Reuse the data already flowing from `getAnalysisRunEvents` polling (state / tool_call / tool_result / memory_update / validation / section / delta / done / error → `progressSteps`, streamed text, sections) and the chart store.

Covers revamp targets **#4** (SOTA chat), **#6** (descriptive tool-call narration with no raw trace), **#7** (best streaming / text-gen / loading).

## 2. Locked decisions (from brainstorming)

| Aspect | Choice |
|---|---|
| **Activity narration** | **Live status line + collapsible activity log.** One animated "now doing" line (cosmic orbit spinner); the full step list tucks behind "Tiến trình · N bước"; collapses to "Đã hoàn tất · N bước" on done. |
| **Chart in chat** | **Inline mini-board artifact card** — a read-only scaled board thumbnail + label, shown once at the top of a chart/palace reading; tap ⤢ opens the full Lá số. Reuses the board engine. |
| **Streaming reveal** | **Smooth word-by-word** — buffered reveal decoupled from the 2.5s poll cadence, cosmic cursor; instant flush on done/error; respects `prefers-reduced-motion`. |
| **Loading feel** | **Cosmic** — orbit spinner on the status line + starfield-shimmer skeleton before first text. |
| **Approach** | In-place presentation enhancement of `ChatSurface`; extract rendering into focused components (also reduces ChatSurface's size). |

## 3. Scope & non-goals

**In scope:** the five presentation components below + message/markdown polish + reduced-motion support, all wired to existing thread/event/progress state.

**Non-goals (deferred):**
- No backend / DTO / event-type / API changes. No new tools.
- No credits / onboarding / payments (P3); no Capacitor (P4).
- No re-implementation of the board (the artifact reuses the existing `Board`).
- No change to the poll transport or durable-run logic from P1's T19.
- The chat surface's existing Vietnamese strings stay (the P1 i18n coverage guard already allowlists `ChatSurface.tsx`); **new** P2 strings go through the `vi` catalog.

## 4. Architecture

ChatSurface remains the orchestrator (owns threads, polling, event handling). Rendering moves into focused components under `web/src/components/chat/`:

```
chat/
  ChatSurface.tsx        # MODIFY: orchestrator; render via the components below
  StatusLine.tsx         # CREATE: live current-activity line + spinner / done summary
  ActivityLog.tsx        # CREATE: collapsible full step list ("Tiến trình · N")
  SmoothStreamText.tsx   # CREATE: word-by-word reveal of streamed markdown
  useSmoothStream.ts     # CREATE: reveal-cadence hook (pure-ish; testable core)
  useSmoothStream.test.ts# CREATE: node --test for the reveal math
  ChartArtifactCard.tsx  # CREATE: read-only mini-board thumbnail + expand
  AgentMessage.tsx       # CREATE: one assistant turn (artifact? + status + body)
  (AgentMarkdown stays in ChatSurface or moves here — refined)
```

### 4.1 StatusLine
- Props: `{ status: AgentThreadStatus; currentActivity: string; stepCount: number; onToggleLog: () => void; logOpen: boolean }`.
- `currentActivity` = the most recent running `progressStep` (the human phrase from `progress.ts`). While `status==="running"`: render the orbit spinner + `currentActivity`. On `done`: collapse to `t("chat.activityDone", { count: stepCount })` ("Đã hoàn tất · {count} bước"). On `error`: error styling + the error message.
- Includes the "⌄ Tiến trình · {count}" toggle that opens `ActivityLog`.

### 4.2 ActivityLog
- The collapsible full step list (reuses `thread.progressSteps`). Default collapsed while streaming (StatusLine shows the current step); user-expandable. Render steps as a lightweight stepper (done dots) — B's detail inside A's collapsible. This replaces the current always-listed `AgentProgress` panel.

### 4.3 SmoothStreamText + useSmoothStream
- The thread's assistant section accumulates full text as today (the existing `delta` buffer keeps appending to the section markdown). `SmoothStreamText` wraps the section body and reveals it progressively.
- `useSmoothStream(fullText, { active }) → revealedText`: keeps a revealed-length cursor; on each animation frame, advances the cursor toward `fullText.length` at a target rate (≈ a word every ~40–70ms, with catch-up if far behind so it never lags the source unboundedly); reveals on **word boundaries**. When `active` is false (done/error) or `prefers-reduced-motion`, returns `fullText` immediately.
- The revealed substring is rendered through the existing `normalizeStreamedMarkdown` + `react-markdown` path (handles partial blocks); a cosmic cursor (▍) shows at the reveal head while active.
- **Testable core:** export a pure `advanceReveal(fullText, cursor, wordsToAdd) → newCursor` (word-boundary math) covered by `node --test`. The rAF wiring is the thin effect around it.

### 4.4 ChartArtifactCard
- Props: `{ board: BoardDTO; label: string; subtitle: string; onOpen: () => void }`.
- Renders a small, **read-only** scaled `Board` (pass no-op interaction handlers; wrap in a fixed-size, `pointer-events: none` scaled container; `aria-hidden` on the mini board). Header shows "📜 {label}" + an expand affordance; subtitle e.g. "Mệnh Vô Chính Diệu · Giáp Thân".
- `onOpen` navigates to `/la-so` (the full board). Shown once, at the top of the first assistant turn of a `chart` or `palace` target reading (derive from `thread.target`); not on follow-up turns.

### 4.5 AgentMessage + markdown polish
- `AgentMessage` composes one assistant turn: optional `ChartArtifactCard` (first turn only) → `StatusLine`/`ActivityLog` (while running) → `SmoothStreamText` body.
- Markdown polish: adopt Minimal's spacing scale/typography tokens; clickable palace references in the text route to the board via the store (`setFocusedRoleId`/`setDimmed`) — the existing `onRefClick` already does this; ensure refined rendering of headings/lists/tables.

## 5. Data flow

1. Poll events → `applyRunEvent` (unchanged) → `progressSteps` accumulate (human phrases) + `delta` text appends to the active assistant section. **No event-handling changes** beyond surfacing.
2. `StatusLine` derives current activity from the last running step; `ActivityLog` lists all steps.
3. `SmoothStreamText` reveals the section's accumulated text progressively.
4. `ChartArtifactCard` reads `board` from `useChartStore()`.
5. No new network calls, DTOs, or store fields (a thread may gain a derived `currentActivity` selector, computed from existing `progressSteps`).

## 6. Error handling

- `error` events: `StatusLine` shows an error state with the message; `SmoothStreamText` flushes immediately (no buffered text left hidden). Existing recoverable-chart-error recovery (re-lap prompt) is preserved.
- Reduced-motion: smooth reveal and spinners degrade to static/instant.
- Empty/partial: if a run has no steps yet, `StatusLine` shows the cosmic skeleton ("Thầy Tử Vi đang chuẩn bị…").

## 7. Testing

- **`node --test`:** `useSmoothStream` reveal math (`advanceReveal`: word-boundary advance, catch-up, completion); any `currentActivity`/summary derivation helper. i18n coverage test stays green (new strings catalogued).
- **Static:** `tsc --noEmit`, `npm run lint`, `npm run build` clean.
- **Playwright (live, once backend is on `2415ed3` with `/events`):** start a reading → StatusLine shows a running phrase + spinner; ActivityLog expands to the step list; text reveals smoothly (not in 2.5s jumps); artifact card renders at the top and ⤢ opens the board; on done, StatusLine collapses to the summary; reduced-motion shows instant text. (If the backend can't be rebuilt, verify component behavior with a mocked event sequence + the unit tests, and note the live gap — same constraint as P1's T19.)

## 8. Acceptance criteria

1. While a run streams, a single live status line shows the current human activity phrase + cosmic spinner; the full step list is available behind a collapsible and the panel collapses to "Đã hoàn tất · N bước" on completion. No raw tool names/args/JSON or model reasoning are ever shown.
2. Streamed answer text reveals smoothly word-by-word (not in poll-sized jumps), with a cursor; flushes instantly on done/error; instant under `prefers-reduced-motion`.
3. A read-only mini-board artifact card appears once at the top of a chart/palace reading and opens the full Lá số on tap; it reuses the board engine (no re-implementation).
4. Loading/thinking uses the cosmic treatment (orbit spinner + starfield skeleton).
5. Markdown is polished (spacing/typography); palace references remain clickable → board.
6. No backend/DTO/event/API changes; the poll transport and durable-run behavior from P1 are unchanged.
7. Gates green (tsc/lint/`node --test`/build) and i18n coverage passes; new strings are catalogued.

## 9. Risks & notes

- **Smooth reveal vs markdown:** revealing a partial markdown prefix can momentarily split syntax; mitigate by revealing on word boundaries and relying on `normalizeStreamedMarkdown`. Keep the reveal rate high enough to never lag the source by more than ~1–2s.
- **Artifact board reuse:** the `Board` component expects interaction props; pass inert handlers and isolate it (`pointer-events:none`, scaled wrapper) so the mini board can't steal focus or fire navigation.
- **Live verification** depends on a `2415ed3`+ backend exposing `/events`; if unavailable, rely on unit tests + a mocked event sequence and record the gap (same as P1 T19).
- ChatSurface is already large; extracting these components should *reduce* its size — keep the orchestrator lean and the new components presentational.
