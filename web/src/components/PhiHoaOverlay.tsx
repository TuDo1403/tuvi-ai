"use client";

import type { PhiHoaDTO } from "@/lib/types";
import { transformClass, transformShortLabel } from "@/lib/elements";
import {
  BOARD_CENTER_X,
  BOARD_CENTER_Y,
  BOARD_HEIGHT,
  BOARD_VIEW_BOX,
  BOARD_WIDTH,
  CELL_HEIGHT,
  CELL_WIDTH,
  branchAnchor,
} from "./AspectOverlay";

interface PhiHoaOverlayProps {
  flights: PhiHoaDTO[];
  activeBranch: string | null;
}

type RenderedFlight = PhiHoaDTO & {
  cls: string;
  path: string;
  labelX: number;
  labelY: number;
};

const LABEL_LANES: [number, number][] = [
  [-10, -12],
  [10, -12],
  [-10, 12],
  [10, 12],
];

export function PhiHoaOverlay({ flights, activeBranch }: PhiHoaOverlayProps) {
  if (!activeBranch) return null;

  const activeFlights = flights
    .filter((flight) => flight.from_branch === activeBranch)
    .sort((a, b) => a.transform_id - b.transform_id)
    .map(renderFlight);

  if (activeFlights.length === 0) return null;

  return (
    <svg className="phi-hoa on" viewBox={BOARD_VIEW_BOX} preserveAspectRatio="none">
      <defs>
        {[
          ["loc", "var(--loc)"],
          ["quyen", "var(--quyen)"],
          ["khoa", "var(--khoa)"],
          ["ky", "var(--ky)"],
        ].map(([cls, color]) => (
          <marker
            key={cls}
            id={`phi-arrow-${cls}`}
            markerWidth="6"
            markerHeight="6"
            refX="5.2"
            refY="3"
            orient="auto"
            markerUnits="strokeWidth"
          >
            <path d="M0,0 L6,3 L0,6 Z" fill={color} />
          </marker>
        ))}
      </defs>

      {activeFlights.map((flight) => (
        <g key={`${flight.from_branch_id}-${flight.transform_id}`} className={`phi-flight hoa-${flight.cls}`}>
          <title>{`${flight.from_role} ${flight.from_stem} phi ${flight.transform} tới ${flight.to_role} (${flight.star})`}</title>
          <path
            className="phi-path"
            d={flight.path}
            markerEnd={`url(#phi-arrow-${flight.cls})`}
          />
          <text x={flight.labelX} y={flight.labelY} className="phi-label">
            {transformShortLabel(flight.transform)}
          </text>
        </g>
      ))}
    </svg>
  );
}

function renderFlight(flight: PhiHoaDTO): RenderedFlight {
  const cls = transformClass(flight.transform) ?? "loc";

  if (flight.from_branch_id === flight.to_branch_id) {
    const [sx, sy] = branchAnchor(flight.from_branch);
    const radius = 3.2 + flight.transform_id * 0.75;
    const [ux, uy] = inwardUnit(sx, sy);
    const px = -uy;
    const py = ux;
    const innerX = sx + ux * (radius + 4);
    const innerY = sy + uy * (radius + 4);
    const c1x = clamp(innerX + px * radius, CELL_WIDTH, BOARD_WIDTH - CELL_WIDTH);
    const c1y = clamp(innerY + py * radius, CELL_HEIGHT, BOARD_HEIGHT - CELL_HEIGHT);
    const c2x = clamp(innerX - px * radius, CELL_WIDTH, BOARD_WIDTH - CELL_WIDTH);
    const c2y = clamp(innerY - py * radius, CELL_HEIGHT, BOARD_HEIGHT - CELL_HEIGHT);
    const [labelX, labelY] = labelPosition(innerX, innerY, flight.transform_id);
    return {
      ...flight,
      cls,
      path: `M ${sx} ${sy} C ${c1x} ${c1y} ${c2x} ${c2y} ${sx} ${sy}`,
      labelX,
      labelY,
    };
  }

  const [sx, sy] = branchAnchor(flight.from_branch);
  const [tx, ty] = branchAnchor(flight.to_branch);
  const dx = tx - sx;
  const dy = ty - sy;
  const len = Math.max(Math.hypot(dx, dy), 1);
  const bend = 8 + flight.transform_id * 3.2;
  const nx = -dy / len;
  const ny = dx / len;
  const mx = (sx + tx) / 2;
  const my = (sy + ty) / 2;
  const [cx, cy] = centerwardControlPoint(mx, my, nx, ny, bend);

  const baseLabelX = sx * 0.25 + cx * 0.5 + tx * 0.25;
  const baseLabelY = sy * 0.25 + cy * 0.5 + ty * 0.25;
  const [labelX, labelY] = labelPosition(baseLabelX, baseLabelY, flight.transform_id);

  return {
    ...flight,
    cls,
    path: `M ${sx} ${sy} Q ${cx} ${cy} ${tx} ${ty}`,
    labelX,
    labelY,
  };
}

function clamp(value: number, min: number, max: number): number {
  return Math.min(max, Math.max(min, value));
}

function labelPosition(baseX: number, baseY: number, transformId: number): [number, number] {
  const [dx, dy] = LABEL_LANES[((transformId % LABEL_LANES.length) + LABEL_LANES.length) % LABEL_LANES.length];
  return [
    clamp(baseX + dx, CELL_WIDTH + 6, BOARD_WIDTH - CELL_WIDTH - 6),
    clamp(baseY + dy, CELL_HEIGHT + 7, BOARD_HEIGHT - CELL_HEIGHT - 7),
  ];
}

function centerwardControlPoint(mx: number, my: number, nx: number, ny: number, bend: number): [number, number] {
  const ax = mx + nx * bend;
  const ay = my + ny * bend;
  const bx = mx - nx * bend;
  const by = my - ny * bend;
  const aDist = Math.hypot(ax - BOARD_CENTER_X, ay - BOARD_CENTER_Y);
  const bDist = Math.hypot(bx - BOARD_CENTER_X, by - BOARD_CENTER_Y);
  const x = aDist <= bDist ? ax : bx;
  const y = aDist <= bDist ? ay : by;
  return [
    clamp(x, CELL_WIDTH, BOARD_WIDTH - CELL_WIDTH),
    clamp(y, CELL_HEIGHT, BOARD_HEIGHT - CELL_HEIGHT),
  ];
}

function inwardUnit(x: number, y: number): [number, number] {
  const dx = BOARD_CENTER_X - x;
  const dy = BOARD_CENTER_Y - y;
  const len = Math.max(Math.hypot(dx, dy), 1);
  return [dx / len, dy / len];
}
