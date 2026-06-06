"use client";

import type { CellDTO } from "@/lib/types";
import { GRID_MAP } from "./AspectOverlay";

interface MarkersProps {
  cells: CellDTO[];
}

type Edge = "top" | "bottom" | "left" | "right";

// Tuần/Triệt are void-markers that each span two adjacent palaces. The engine
// emits one entry per affected cell tagged with (kind, layer_id); the two cells
// sharing a (kind, layer_id) are the two seats of one span. We pair them and put
// a single label in the middle 2x2 section, clear of palace text. Natal markers
// read "Tuần"/"Triệt"; flowing (lưu) markers carry their "L." prefix and use a
// separate inner lane so they do not sit on top of natal markers.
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
      const prefix = mk.prefix ?? "";
      const key = `${prefix}|${kind}|${layerId}`;
      const span = spans.get(key) ?? { kind, prefix, layerId, seats: [] };
      if (!span.seats.some((s) => s.branchId === cell.branch_id)) {
        span.seats.push({ branch: cell.branch, branchId: cell.branch_id });
      }
      spans.set(key, span);
    }
  }

  const rawLabels: {
    text: string;
    cls: string;
    edge: Edge;
    x: number;
    y: number;
    layerId: number;
    kind: string;
    isFlow: boolean;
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
    let edge: Edge, x: number, y: number;
    if (rA === rB) {
      // Horizontal neighbours share a vertical divider. Anchor the label on the
      // actual shared edge, centered within that row's palace band.
      x = (Math.max(cA, cB) / 4) * 100;
      y = ((rA + 0.5) / 4) * 100;
      edge = rA === 0 ? "top" : "bottom";
    } else {
      // Vertical neighbours share a horizontal divider. Anchor the label on the
      // actual shared edge, centered within that side column's palace band.
      y = (Math.max(rA, rB) / 4) * 100;
      x = ((cA + 0.5) / 4) * 100;
      edge = cA === 0 ? "left" : "right";
    }
    rawLabels.push({
      text: `${span.prefix}${span.kind}`,
      cls: `mk${span.kind === "Tuần" ? " tuan" : ""}${span.prefix ? " luu" : ""}`,
      edge,
      x,
      y,
      layerId: span.layerId,
      kind: span.kind,
      isFlow: Boolean(span.prefix),
      edgeKey: `${edge}|${x.toFixed(2)}|${y.toFixed(2)}`,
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
      const spread = (idx - (siblings.length - 1) / 2) * 28; // px along the shared edge
      return { ...label, spread };
    });

  return (
    <div className="markers">
      {labels.map((m, i) => (
        <div
          key={`${m.edgeKey}-${m.layerId}-${m.kind}-${i}`}
          className={m.cls}
          style={placement(m.edge, m.x, m.y, m.spread)}
        >
          {m.text}
        </div>
      ))}
    </div>
  );
}

// placement keeps the label directly on the shared palace edge. `spread` only
// moves co-located labels along that same edge, preserving the anchor structure.
function placement(edge: Edge, x: number, y: number, spread: number): React.CSSProperties {
  const transform = edge === "top" || edge === "bottom"
    ? `translate(-50%, calc(-50% + ${spread}px))`
    : `translate(calc(-50% + ${spread}px), -50%)`;
  return { left: `${x}%`, top: `${y}%`, transform };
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
