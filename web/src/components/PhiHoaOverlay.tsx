"use client";

import type { PhiHoaDTO } from "@/lib/types";
import { transformClass, transformShortLabel } from "@/lib/elements";
import { branchAnchor } from "./AspectOverlay";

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

export function PhiHoaOverlay({ flights, activeBranch }: PhiHoaOverlayProps) {
  if (!activeBranch) return null;

  const activeFlights = flights
    .filter((flight) => flight.from_branch === activeBranch)
    .sort((a, b) => a.transform_id - b.transform_id)
    .map(renderFlight);

  if (activeFlights.length === 0) return null;

  return (
    <svg className="phi-hoa on" viewBox="0 0 100 100" preserveAspectRatio="none">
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
            markerWidth="4"
            markerHeight="4"
            refX="3.4"
            refY="2"
            orient="auto"
            markerUnits="strokeWidth"
          >
            <path d="M0,0 L4,2 L0,4 Z" fill={color} />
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
  const [sx, sy] = phiHoaAnchor(flight.from_branch);
  const [tx, ty] = phiHoaAnchor(flight.to_branch);

  if (flight.from_branch_id === flight.to_branch_id) {
    const radius = 3.2 + flight.transform_id * 0.75;
    const [ux, uy] = inwardUnit(sx, sy);
    const px = -uy;
    const py = ux;
    const innerX = sx + ux * (radius + 4);
    const innerY = sy + uy * (radius + 4);
    const c1x = clamp(innerX + px * radius, 25, 75);
    const c1y = clamp(innerY + py * radius, 25, 75);
    const c2x = clamp(innerX - px * radius, 25, 75);
    const c2y = clamp(innerY - py * radius, 25, 75);
    return {
      ...flight,
      cls,
      path: `M ${sx} ${sy} C ${c1x} ${c1y} ${c2x} ${c2y} ${sx} ${sy}`,
      labelX: clamp(innerX, 25, 75),
      labelY: clamp(innerY, 25, 75),
    };
  }

  const dx = tx - sx;
  const dy = ty - sy;
  const len = Math.max(Math.hypot(dx, dy), 1);
  const bend = 5 + flight.transform_id * 1.4;
  const nx = -dy / len;
  const ny = dx / len;
  const mx = (sx + tx) / 2;
  const my = (sy + ty) / 2;
  const [cx, cy] = centerwardControlPoint(mx, my, nx, ny, bend);

  return {
    ...flight,
    cls,
    path: `M ${sx} ${sy} Q ${cx} ${cy} ${tx} ${ty}`,
    labelX: sx * 0.25 + cx * 0.5 + tx * 0.25,
    labelY: sy * 0.25 + cy * 0.5 + ty * 0.25,
  };
}

function clamp(value: number, min: number, max: number): number {
  return Math.min(max, Math.max(min, value));
}

function phiHoaAnchor(branch: string): [number, number] {
  return branchAnchor(branch);
}

function centerwardControlPoint(mx: number, my: number, nx: number, ny: number, bend: number): [number, number] {
  const ax = mx + nx * bend;
  const ay = my + ny * bend;
  const bx = mx - nx * bend;
  const by = my - ny * bend;
  const aDist = Math.hypot(ax - 50, ay - 50);
  const bDist = Math.hypot(bx - 50, by - 50);
  const x = aDist <= bDist ? ax : bx;
  const y = aDist <= bDist ? ay : by;
  return [clamp(x, 25, 75), clamp(y, 25, 75)];
}

function inwardUnit(x: number, y: number): [number, number] {
  const dx = 50 - x;
  const dy = 50 - y;
  const len = Math.max(Math.hypot(dx, dy), 1);
  return [dx / len, dy / len];
}
