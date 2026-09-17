# Classic Theme System Design

## Summary

Add a persisted appearance mode to the Tu Vi frontend so users can switch the app from the current dark observatory look to a classic/vintage paper-table look inspired by traditional Vietnamese Tu Vi charts.

The approved direction is `classic-theme-system-v1`: Classic affects the full app chrome, not only the board. It should restyle the rail, board area, timeline scrubber, focus drawer, analysis workspace chrome, forms, tabs, toasts, and popovers while preserving the existing chart engine, data flow, and interactions.

## Goals

- Add an app-wide `modern | classic` appearance mode.
- Keep `viewMode` independent: users can still switch between `board | graph`.
- Persist the selected appearance mode in the existing Zustand UI store.
- Preserve existing chart behavior: birth form, chart load/recovery, board clicks, star clicks, focus drawer, hover aspects, focused Phi Hoa overlay, Tuan/Triet markers, timeline scrubber, graph view, and analysis streaming.
- Preserve the current timeline scrubber structure and slider interaction in Classic. Classic should only restyle the existing slider, ticks, year head, reset action, and month controls.
- Make Classic visually read as a dense paper chart: warm paper background, black table rules, flat borders, compact typography, red/green/orange semantic star emphasis, and a center block closer to the reference image.
- Keep Modern visually unchanged except for the new appearance toggle.

## Non-Goals

- No backend or DTO changes.
- No separate printable renderer in this pass.
- No replacement of the existing 4x4 board layout or palace ordering.
- No alternate timeline layout. The Classic timeline must remain the same functional slider/scrubber users have now.
- No changes to analysis prompt behavior, cached analysis behavior, or OpenCode/MCP integration.
- No new dependency for theming.

## Architecture

### State

Extend `web/src/store/chart.ts` with:

- `type AppearanceMode = "modern" | "classic"`
- `appearanceMode: AppearanceMode`
- `setAppearanceMode(mode: AppearanceMode): void`

Persist `appearanceMode` with the existing `tuvi.chart.ui` store payload. This makes the user's preferred look survive refreshes.

### App Shell

`Observatory` should read `appearanceMode` and add a stable theme class to the top-level `.app`, for example:

- `.app.theme-modern`
- `.app.theme-classic`

The class is the main styling hook. Existing child components should not need to duplicate theme state unless they render a control that changes the mode.

### Rail Controls

`Rail` should accept:

- `appearanceMode`
- `onAppearanceModeChange`

Add a small segmented control in the rail for `Modern` and `Classic`. It should be distinct from the current `Địa Bàn` / `Tinh Đồ` view tabs because it controls appearance, not board content.

### Timeline Scrubber

The Classic timeline keeps the existing `Scrubber` component behavior and layout contract. It should still expose the same slider-style year control, tick marks, current-year head, reset action, and month buttons as the current Modern UI.

Classic styling should make those controls look like a vintage paper instrument: black rules, paper backgrounds, compact labels, and flat selected states. It should not replace the scrubber with a static vertical timeline or a simplified month list.

### Styling Model

Keep the current CSS as the default Modern theme. Add Classic overrides in `web/src/app/globals.css` scoped under `.theme-classic`.

Classic should restyle:

- App background and shell surfaces to warm paper tones.
- Rail, current slider-based scrubber, drawer, agent modal/workspace, forms, tabs, buttons, toasts, and popovers with flat paper surfaces, black rules, tighter radii, and compact text.
- Board and cells with black grid lines, square or near-square corners, muted paper cell backgrounds, and flatter focus/hover states.
- Center `.core` with a classic title, denser metadata layout, subdued watermark/seal treatment, and reduced cosmic animation feel.
- Star text colors:
  - green for beneficial/cat-style emphasis and positive transforms where currently supported by star metadata/CSS classes;
  - red for malefic/sat-style emphasis and Ky;
  - orange for flowing/time-layer material;
  - gray for muted/subordinate labels.

Modern class names and existing CSS should remain the default path to reduce regression risk.

### Responsive Behavior

Keep the existing mobile scaling logic and fixed board size assumptions. Classic should not introduce new board measurement code. On mobile, Classic can collapse the shell like the current app does, but must preserve text legibility and avoid overlap.

## Data Flow

The data flow does not change:

1. `Observatory` loads or restores the chart.
2. `Rail` changes birth input, view mode, and appearance mode.
3. `Board`, `Cell`, `Star`, overlays, `FocusDrawer`, `Scrubber`, and `GraphView` continue receiving the same props.
4. Appearance mode only changes CSS and persisted UI state.

## Error Handling

No new network or backend failure path is introduced. API offline and chart recovery behavior remains as-is. The appearance mode toggle should always be usable even when the app is showing the sample fallback chart.

If an unknown persisted appearance mode is encountered after future changes, the store should default to `modern`.

## Testing

Run the existing frontend checks:

- `npm run lint`
- `npx tsc --noEmit`
- `npm run build`

Use the in-app browser on `localhost:3939` to verify:

- Page loads without framework overlay.
- Console has no relevant app errors.
- Modern remains visually intact.
- Classic toggle updates the whole app shell.
- Appearance persists after reload.
- Board palace click still focuses and opens the drawer.
- Star click still selects a star.
- Timeline slider still changes year, the reset action still works, and month controls still select monthly view.
- Hover/focus overlays still appear in board mode.
- `Địa Bàn` / `Tinh Đồ` view mode remains independent from the appearance toggle.
- Mobile viewport renders without clipped or overlapping primary content.

## Acceptance Criteria

- Users can switch between Modern and Classic from the frontend.
- Classic changes the full app look, not just the board.
- Classic keeps the current timeline slider/scrubber behavior and only changes its visual theme.
- No backend changes are required.
- Existing chart and analysis interactions continue to work.
- The chosen mode persists across refresh.
- The implementation matches the approved `classic-theme-system-v1` direction from the visual companion.
