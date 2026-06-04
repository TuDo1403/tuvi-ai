"use client";

import type { CellDTO } from "@/lib/types";
import { GRID_MAP } from "./AspectOverlay";

interface MarkersProps {
  cells: CellDTO[];
}

// Tuần/Triệt edge markers span two adjacent palaces.
// We position each marker at the shared boundary between the two cells.
export function Markers({ cells }: MarkersProps) {
  const markers: { kind: string; x: number; y: number }[] = [];

  for (const cell of cells) {
    for (const mk of cell.markers) {
      const coord = GRID_MAP[cell.branch];
      if (!coord) continue;
      const [r, c] = coord;
      // Place at the center of this cell's edge; good enough for the visual label
      const x = (c + 0.5) / 4 * 100;
      const y = (r + 0.5) / 4 * 100;
      markers.push({ kind: mk.kind, x, y });
    }
  }

  return (
    <div className="markers">
      {markers.map((m, i) => (
        <div
          key={i}
          className={`mk ${m.kind === "Tuần" ? "tuan" : ""}`}
          style={{ left: `${m.x}%`, top: `${m.y}%` }}
        >
          {m.kind}
        </div>
      ))}
    </div>
  );
}
