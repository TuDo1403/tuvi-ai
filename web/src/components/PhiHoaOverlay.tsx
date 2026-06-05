"use client";

import type { PhiHoaDTO } from "@/lib/types";
import { transformClass, transformShortLabel } from "@/lib/elements";
import { GRID_MAP } from "./AspectOverlay";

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
          ["loc", "#34d399"],
          ["quyen", "#b59cff"],
          ["khoa", "#46c2ff"],
          ["ky", "#fb6f88"],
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
            {transformShortLabel(flight.transform)}→{shortRoleLabel(flight.to_role)}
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
    const radius = 3.2 + flight.transform_id * 1.1;
    const path = `M ${sx - radius} ${sy} A ${radius} ${radius} 0 1 1 ${sx + radius} ${sy} A ${radius} ${radius} 0 1 1 ${sx - radius} ${sy}`;
    return {
      ...flight,
      cls,
      path,
      labelX: clamp(sx + radius + 1.2, 5, 95),
      labelY: clamp(sy - radius - 0.8, 5, 95),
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
  const cx = mx + nx * bend;
  const cy = my + ny * bend;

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
  const coord = GRID_MAP[branch];
  if (!coord) return [50, 50];
  const [row, col] = coord;
  return [((col + 0.5) / 4) * 100, ((row + 0.5) / 4) * 100];
}

function shortRoleLabel(role: string): string {
  const labels: Record<string, string> = {
    "Mệnh": "Mệnh",
    "Huynh Đệ": "Huynh",
    "Phu Thê": "Phu",
    "Tử Tức": "Tử",
    "Tài Bạch": "Tài",
    "Tật Ách": "Tật",
    "Thiên Di": "Di",
    "Nô Bộc": "Nô",
    "Quan Lộc": "Quan",
    "Điền Trạch": "Điền",
    "Phúc Đức": "Phúc",
    "Phụ Mẫu": "Phụ",
  };
  return labels[role] ?? role;
}
