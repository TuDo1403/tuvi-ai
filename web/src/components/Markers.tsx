"use client";

import type { CellDTO } from "@/lib/types";
import { GRID_MAP } from "./AspectOverlay";

interface MarkersProps {
  cells: CellDTO[];
}

type Side = "top" | "bottom";

// Tuần/Triệt are void-markers that each span two adjacent palaces. The engine
// emits one entry per affected cell tagged with (kind, layer_id); the two cells
// sharing a (kind, layer_id) are the two seats of one span. We pair them and put
// a single label in the board margin, just outside their shared *outer* edge, so
// it never overlaps the dense star text inside the cells. Natal markers read
// "Tuần"/"Triệt"; flowing (lưu) markers carry their "L." prefix.
export function Markers({ cells }: MarkersProps) {
  const spans = new Map<
    string,
    { kind: string; prefix: string; layerId: number; seats: { branch: string; branchId: number }[] }
  >();
  for (const cell of cells) {
    for (const mk of cell.markers) {
      const kind = mk.kind ?? "";
      if (!kind) continue;
      const layerId = mk.layer_id ?? 0;
      const key = `${kind}|${layerId}`;
      const span = spans.get(key) ?? { kind, prefix: mk.prefix ?? "", layerId, seats: [] };
      if (!span.seats.some((s) => s.branchId === cell.branch_id)) {
        span.seats.push({ branch: cell.branch, branchId: cell.branch_id });
      }
      spans.set(key, span);
    }
  }

  const rawLabels: {
    text: string;
    cls: string;
    side: Side;
    pos: number; // % along the edge (x for top/bottom, y for left/right)
    layerId: number;
    kind: string;
    edgeKey: string;
  }[] = [];
  for (const span of spans.values()) {
    const pair = markerPair(span.seats);
    if (!pair) continue; // a span needs both seats present
    const [first, second] = pair;
    const a = GRID_MAP[first.branch];
    const b = GRID_MAP[second.branch];
    if (!a || !b) continue;
    const [rA, cA] = a;
    const [rB, cB] = b;
    // All labels go in the top/bottom margins. The left/right gutters are too
    // thin (the board nearly fills the stage) so a side label would spill onto
    // the rail/aside. `pos` is the x% the label centres on.
    let side: Side, pos: number;
    if (rA === rB) {
      // horizontal neighbours share a vertical edge → centre on that divider
      pos = (Math.max(cA, cB) / 4) * 100;
      side = rA === 0 ? "top" : "bottom";
    } else {
      // vertical neighbours (left/right column) → centre on the column, in
      // whichever margin is nearer the pair.
      pos = ((cA + 0.5) / 4) * 100; // column centre x
      side = rA + rB <= 2 ? "top" : "bottom";
    }
    rawLabels.push({
      text: `${span.prefix}${span.kind}`,
      cls: `mk${span.kind === "Tuần" ? " tuan" : ""}${span.prefix ? " luu" : ""}`,
      side,
      pos,
      layerId: span.layerId,
      kind: span.kind,
      edgeKey: `${side}|${pos.toFixed(2)}`,
    });
  }

  // Spread labels that land on the same outer edge so co-located markers (e.g. a
  // lưu Tuần and lưu Triệt sharing one pair of palaces) don't stack on top of one
  // another — they fan out along the edge.
  const labels = rawLabels
    .sort(
      (p, q) =>
        p.edgeKey.localeCompare(q.edgeKey) ||
        p.layerId - q.layerId ||
        p.kind.localeCompare(q.kind),
    )
    .map((label, _, all) => {
      const siblings = all.filter((it) => it.edgeKey === label.edgeKey);
      const idx = siblings.findIndex(
        (it) => it.layerId === label.layerId && it.kind === label.kind,
      );
      const spread = (idx - (siblings.length - 1) / 2) * 18; // px along the edge
      return { ...label, spread };
    });

  return (
    <div className="markers">
      {labels.map((m, i) => (
        <div
          key={`${m.edgeKey}-${m.layerId}-${m.kind}-${i}`}
          className={m.cls}
          style={placement(m.side, m.pos, m.spread)}
        >
          {m.text}
        </div>
      ))}
    </div>
  );
}

// placement positions a label in the top or bottom margin, centred on `pos`
// (x%, kept within the board's width so it never spills onto the side panels),
// translated fully past the board edge. `spread` (px) separates co-located labels.
function placement(side: Side, pos: number, spread: number): React.CSSProperties {
  const gap = 6;
  return side === "top"
    ? { left: `${pos}%`, top: 0, transform: `translate(calc(-50% + ${spread}px), calc(-100% - ${gap}px))` }
    : { left: `${pos}%`, top: "100%", transform: `translate(calc(-50% + ${spread}px), ${gap}px)` };
}

function markerPair(
  seats: { branch: string; branchId: number }[],
): [{ branch: string; branchId: number }, { branch: string; branchId: number }] | null {
  if (seats.length < 2) return null;
  if (seats.length === 2) return [seats[0], seats[1]];

  const sorted = [...seats].sort((a, b) => a.branchId - b.branchId);
  for (let i = 0; i < sorted.length; i++) {
    const current = sorted[i];
    const next = sorted[(i + 1) % sorted.length];
    if ((current.branchId + 1) % 12 === next.branchId) {
      return [current, next];
    }
  }
  return [sorted[0], sorted[1]];
}
