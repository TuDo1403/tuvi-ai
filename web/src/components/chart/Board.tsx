"use client";

import type { BoardDTO, CellDTO, StarDTO } from "@/lib/types";
import { Cell } from "./Cell";
import { GRID_MAP, RING, branchAt } from "./AspectOverlay";
import { t } from "@/i18n/t";

interface BoardProps {
  board: BoardDTO;
  focusedRoleId: number | null;
  // When false, no palace is emphasised — all cells render lit (the default).
  // When true, the focused palace's tam-phương-tứ-chính is lit and the rest dim.
  dimmed: boolean;
  // hoveredBranchId not used for dim/lit (Observatory handles hover → aspect overlay);
  // kept in props for future animation hooks.
  hoveredBranchId?: number | null;
  viewMonth: number;
  onCellHover: (branchId: number | null) => void;
  onCellClick: (roleId: number) => void;
  onStarClick: (star: StarDTO, cell: CellDTO) => void;
}

// Build a 4×4 slot map: "row-col" → CellDTO | "core"
function buildSlotMap(cells: CellDTO[]): Map<string, CellDTO | "core"> {
  const map = new Map<string, CellDTO | "core">();
  // Center 2×2
  map.set("1-1", "core");
  map.set("1-2", "core");
  map.set("2-1", "core");
  map.set("2-2", "core");
  for (const cell of cells) {
    const coord = GRID_MAP[cell.branch];
    if (coord) map.set(`${coord[0]}-${coord[1]}`, cell);
  }
  return map;
}

// Compute which cells are "lit" (related to the focused palace)
// and which are "dim" (not related).
function computeFocusState(
  cells: CellDTO[],
  focusedRoleId: number | null,
): { lit: Set<number>; dim: Set<number> } {
  if (focusedRoleId === null)
    return { lit: new Set(), dim: new Set() };

  const focused = cells.find((c) => c.role_id === focusedRoleId);
  if (!focused) return { lit: new Set(), dim: new Set() };

  const idx = RING.indexOf(focused.branch);
  const related = new Set([
    focused.branch_id,
    cells.find((c) => c.branch === branchAt(idx + 4))?.branch_id,
    cells.find((c) => c.branch === branchAt(idx + 8))?.branch_id,
    cells.find((c) => c.branch === branchAt(idx + 6))?.branch_id,
  ].filter((id): id is number => id !== undefined));

  const lit = new Set(related);
  const dim = new Set(
    cells.filter((c) => !related.has(c.branch_id)).map((c) => c.branch_id),
  );
  return { lit, dim };
}

export function Board({
  board,
  focusedRoleId,
  dimmed,
  viewMonth,
  onCellHover,
  onCellClick,
  onStarClick,
}: BoardProps) {
  const { cells, center } = board;
  const slotMap = buildSlotMap(cells);
  // Only compute dim/lit when a palace is actively focused; otherwise every
  // cell stays lit (clicking outside the board clears `dimmed`).
  const { lit, dim } = dimmed
    ? computeFocusState(cells, focusedRoleId)
    : { lit: new Set<number>(), dim: new Set<number>() };

  // Mệnh palace is the one at role_id 0
  const menhBranchId = cells.find((c) => c.role_id === 0)?.branch_id ?? -1;
  const monthlyPalaceBranchId = cells.find((c) => (
    c.cycles.some((cycle) => cycle.kind === "monthly")
  ))?.branch_id ?? null;

  // Render all 16 grid positions explicitly so CSS grid auto-placement
  // never mis-orders items. Each element gets explicit grid-column/grid-row.
  const items: React.ReactNode[] = [];

  // The core div spans columns 2–3, rows 2–3 (1-indexed CSS: 2/4 and 2/4)
  const menhBranch = cells.find((c) => c.role_id === 0)?.branch ?? "—";
  items.push(
    <div
      key="core"
      className="core"
      style={{ gridColumn: "2 / 4", gridRow: "2 / 4" }}
    >
      <svg className="armilla" viewBox="0 0 200 200" fill="none" aria-hidden="true">
        <ellipse cx="100" cy="100" rx="92" ry="36" stroke="#d8b566" strokeWidth=".7" />
        <ellipse cx="100" cy="100" rx="36" ry="92" stroke="#8b5cf6" strokeWidth=".7" />
        <circle cx="100" cy="100" r="70" stroke="#d8b566" strokeWidth=".5" opacity=".5" />
      </svg>
      <div className="title">{t("chart.boardTitle")}</div>
      <div className="yr">{center.year_stem}{center.year_branch}</div>
      <div className="yrcc">{center.year_stem} {center.year_branch}</div>
      <div className="cuc">
        {center.bureau} · Mệnh {menhBranch} · {center.polarity} {center.gender}
      </div>
      <div className="han">
        Sinh {center.lunar_day}/{center.lunar_month}
        {center.leap_month ? " (nhuận)" : ""} · Giờ {center.hour_branch}
      </div>
    </div>,
  );

  for (let r = 0; r < 4; r++) {
    for (let c = 0; c < 4; c++) {
      // Skip the center 2×2 — occupied by the core div
      if ((r === 1 || r === 2) && (c === 1 || c === 2)) continue;

      const key = `${r}-${c}`;
      const slot = slotMap.get(key);
      if (!slot || slot === "core") continue;

      const cell = slot as CellDTO;
      items.push(
        <Cell
          key={cell.branch}
          cell={cell}
          isMenhPalace={cell.branch_id === menhBranchId}
          isLit={lit.has(cell.branch_id)}
          isDim={dim.has(cell.branch_id)}
          viewMonth={viewMonth}
          monthlyPalaceBranchId={monthlyPalaceBranchId}
          onHover={onCellHover}
          onClick={onCellClick}
          onStarClick={onStarClick}
        />,
      );
    }
  }

  return <>{items}</>;
}
