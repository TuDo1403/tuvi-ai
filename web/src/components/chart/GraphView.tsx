"use client";

import { useGraph } from "@/lib/hooks";
import type { GraphNodeDTO } from "@/lib/types";
import { transformClass } from "@/lib/elements";
import { RING } from "./AspectOverlay";

interface GraphViewProps {
  chartId: string | null;
  year: number;
  month: number;
  onNodeClick?: (roleId: number | undefined) => void;
}

export function GraphView({ chartId, year, month, onNodeClick }: GraphViewProps) {
  const { data, isLoading } = useGraph(chartId, year, month > 0 ? month : undefined);

  if (isLoading) {
    return (
      <svg viewBox="0 0 760 760" className="graph on" style={{ opacity: 1, pointerEvents: "auto" }}>
        <text fill="#9aa0b5" x="380" y="380" textAnchor="middle" fontSize="14">
          Đang tải Tinh Đồ…
        </text>
      </svg>
    );
  }

  if (!data?.graph) {
    // Fallback: render a simple constellation with palace nodes from RING
    return <FallbackGraph onNodeClick={onNodeClick} />;
  }

  const { nodes, edges } = data.graph;
  const cx = 380, cy = 380, R0 = 290;

  const palaceNodes = nodes.filter((n) => n.kind === "palace" && n.branch);
  const patternNodes = nodes.filter((n) => n.kind === "pattern");
  const placementNodes = nodes.filter((n) => n.kind === "placement" && n.branch);
  const supportNodes = nodes.filter((n) => ["cycle", "marker", "transform"].includes(n.kind));
  const pos: Record<string, [number, number]> = { chart: [cx, cy] };

  const branchAnchor: Record<string, [number, number]> = {};
  RING.forEach((branch) => {
    const a = branchAngle(branch);
    branchAnchor[branch] = [cx + R0 * Math.cos(a), cy + R0 * Math.sin(a)];
  });
  palaceNodes.forEach((node) => {
    const p = branchAnchor[node.branch ?? ""];
    if (p) pos[node.id] = p;
  });
  positionPlacementNodes(placementNodes, pos, cx, cy, R0 - 66);
  positionRing(supportNodes, pos, cx, cy, 176, -Math.PI / 2);
  const patternPanel = positionPatternNodes(patternNodes, pos, cx, cy);
  const nodeById = new Map(nodes.map((node) => [node.id, node]));

  const visibleEdges = edges.filter((edge) => pos[edge.from] && pos[edge.to]);

  return (
    <svg
      viewBox="0 0 760 760"
      className="graph on"
      style={{ opacity: 1, pointerEvents: "auto" }}
    >
      {patternNodes.length > 0 && (
        <g className="gpattern-panel">
          <rect
            x={patternPanel.x}
            y={patternPanel.y}
            width={patternPanel.width}
            height={patternPanel.height}
            rx="24"
          />
          <text x={patternPanel.x + 20} y={patternPanel.y + 25}>
            Pattern DAG · {patternNodes.length} cách cục
          </text>
        </g>
      )}
      {/* edges */}
      <g>
        {visibleEdges.map((e, i) => {
          const from = pos[e.from];
          const to = pos[e.to];
          const [x1, y1] = edgeEndpoint(from, to, nodeById.get(e.from));
          const [x2, y2] = edgeEndpoint(to, from, nodeById.get(e.to));
          return (
            <line
              key={i}
              className={`gedge ${edgeClass(e.kind)}`}
              x1={x1} y1={y1}
              x2={x2} y2={y2}
            />
          );
        })}
      </g>
      <g>
        {placementNodes.map((n) => {
          const p = pos[n.id];
          if (!p) return null;
          const [x, y] = p;
          return <circle key={n.id} className="gdot placement" cx={x} cy={y} r="2.6" />;
        })}
      </g>
      {supportNodes.map((n) => {
        const p = pos[n.id];
        if (!p) return null;
        const [x, y] = p;
        return (
          <g key={n.id} className={supportNodeClass(n)}>
            <circle cx={x} cy={y} r="16" />
            <text x={x} y={y + 3}>{supportLabel(n)}</text>
          </g>
        );
      })}
      {patternNodes.map((n) => {
        const p = pos[n.id];
        if (!p) return null;
        const [x, y] = p;
        return (
          <g key={n.id} className="gnode pattern">
            <rect x={x - 41} y={y - 15} width="82" height="30" rx="13" />
            <text x={x} y={y - 2}>{compactLabel(n.pattern ?? n.label, 13)}</text>
            <text className="gb" x={x} y={y + 10}>{compactLabel(n.pattern_relation ?? "lập cách", 12)}</text>
          </g>
        );
      })}
      {/* palace nodes */}
      {palaceNodes.map((n) => {
        const p = pos[n.id];
        if (!p) return null;
        const [x, y] = p;
        return (
          <g
            key={n.id}
            className="gnode"
            onClick={() => onNodeClick?.(n.role_id)}
            style={{ cursor: "pointer" }}
          >
            <circle cx={x} cy={y} r="36" />
            <text x={x} y={y - 2}>{n.role ?? n.label}</text>
            <text className="gb" x={x} y={y + 13}>{n.branch}</text>
          </g>
        );
      })}
      <g className="glegend">
        <text x="24" y="34">Pattern DAG · {patternNodes.length} cách cục · {placementNodes.length} placements</text>
        <text x="24" y="52">Tím: lập cách · vàng: tam hợp · đỏ: xung chiếu · xanh: kích hoạt hạn</text>
      </g>
    </svg>
  );
}

function branchAngle(branch: string): number {
  const i = Math.max(0, RING.indexOf(branch));
  return -Math.PI / 2 + (i / 12) * 2 * Math.PI;
}

function positionPlacementNodes(nodes: GraphNodeDTO[], pos: Record<string, [number, number]>, cx: number, cy: number, radius: number) {
  const byBranch = new Map<string, GraphNodeDTO[]>();
  for (const node of nodes) {
    const branch = node.branch;
    if (!branch) continue;
    const group = byBranch.get(branch) ?? [];
    group.push(node);
    byBranch.set(branch, group);
  }
  for (const [branch, group] of byBranch) {
    const a = branchAngle(branch);
    const tx = -Math.sin(a);
    const ty = Math.cos(a);
    const max = Math.min(group.length, 18);
    for (let i = 0; i < group.length; i++) {
      const node = group[i];
      const lane = i % max;
      const ring = Math.floor(i / max);
      const offset = (lane - (max - 1) / 2) * 6;
      const r = radius - ring * 13;
      pos[node.id] = [cx + r * Math.cos(a) + tx * offset, cy + r * Math.sin(a) + ty * offset];
    }
  }
}

function positionRing(nodes: GraphNodeDTO[], pos: Record<string, [number, number]>, cx: number, cy: number, radius: number, start: number) {
  if (nodes.length === 0) return;
  nodes.forEach((node, i) => {
    const a = start + (i / nodes.length) * 2 * Math.PI;
    pos[node.id] = [cx + radius * Math.cos(a), cy + radius * Math.sin(a)];
  });
}

function positionPatternNodes(nodes: GraphNodeDTO[], pos: Record<string, [number, number]>, cx: number, cy: number) {
  if (nodes.length === 0) {
    return { x: cx - 1, y: cy - 1, width: 2, height: 2 };
  }
  const cols = Math.min(6, Math.max(1, Math.ceil(Math.sqrt(nodes.length * 1.15))));
  const rows = Math.ceil(nodes.length / cols);
  const cellW = 92;
  const cellH = 35;
  const startX = cx - ((cols - 1) * cellW) / 2;
  const startY = cy - ((rows - 1) * cellH) / 2 + 4;
  nodes.forEach((node, i) => {
    const row = Math.floor(i / cols);
    const col = i % cols;
    pos[node.id] = [startX + col * cellW, startY + row * cellH];
  });
  return {
    x: startX - 56,
    y: startY - 44,
    width: (cols - 1) * cellW + 112,
    height: (rows - 1) * cellH + 86,
  };
}

function edgeEndpoint(from: [number, number], to: [number, number], node: GraphNodeDTO | undefined): [number, number] {
  const dx = to[0] - from[0];
  const dy = to[1] - from[1];
  const len = Math.max(Math.hypot(dx, dy), 1);
  const ux = dx / len;
  const uy = dy / len;
  const offset = nodeBoundaryOffset(node, ux, uy);
  return [from[0] + ux * offset, from[1] + uy * offset];
}

function nodeBoundaryOffset(node: GraphNodeDTO | undefined, ux: number, uy: number): number {
  if (!node) return 0;
  if (node.kind === "palace") return 38;
  if (["cycle", "marker", "transform"].includes(node.kind)) return 18;
  if (node.kind === "placement") return 4;
  if (node.kind === "pattern") {
    const halfW = 41;
    const halfH = 15;
    const xHit = Math.abs(ux) > 0.001 ? halfW / Math.abs(ux) : Infinity;
    const yHit = Math.abs(uy) > 0.001 ? halfH / Math.abs(uy) : Infinity;
    return Math.min(xHit, yHit) + 2;
  }
  return 0;
}

function edgeClass(kind: string): string {
  if (kind === "triad") return "trine";
  if (kind === "opposes") return "opp";
  if (kind === "forms_pattern" || kind === "supports_pattern") return "pattern";
  if (kind === "activated_by_cycle") return "cycle";
  if (kind === "affected_by_marker") return "marker";
  if (kind === "transforms") return "transform";
  return "muted";
}

function supportLabel(node: GraphNodeDTO): string {
  if (node.kind === "cycle") return node.prefix || "H";
  if (node.kind === "marker") return node.prefix ? `${node.prefix}K` : "K";
  if (node.kind === "transform") return node.transform?.replace("Hóa ", "") ?? "Hóa";
  return node.label;
}

function supportNodeClass(node: GraphNodeDTO): string {
  const hoaClass = node.kind === "transform" ? transformClass(node.transform ?? "") : undefined;
  return `gnode small ${node.kind}${hoaClass ? ` hoa-${hoaClass}` : ""}`;
}

function compactLabel(label: string, max: number): string {
  if (label.length <= max) return label;
  return `${label.slice(0, max - 1)}…`;
}

// Minimal fallback graph when API is offline
function FallbackGraph({ onNodeClick }: { onNodeClick?: (id: number | undefined) => void }) {
  const cx = 380, cy = 380, R0 = 290;
  const ROLES = ["Mệnh","Phụ Mẫu","Phúc Đức","Điền Trạch","Quan Lộc","Nô Bộc","Thiên Di","Tật Ách","Tài Bạch","Tử Tức","Phu Thê","Huynh Đệ"];

  return (
    <svg
      viewBox="0 0 760 760"
      className="graph on"
      style={{ opacity: 1, pointerEvents: "auto" }}
    >
      <g>
        {RING.map((_, i) => {
          const j = (i + 6) % 12;
          const a1 = -Math.PI / 2 + (i / 12) * 2 * Math.PI;
          const a2 = -Math.PI / 2 + (j / 12) * 2 * Math.PI;
          return (
            <line
              key={`opp-${i}`}
              className="gedge opp"
              x1={cx + R0 * Math.cos(a1)} y1={cy + R0 * Math.sin(a1)}
              x2={cx + R0 * Math.cos(a2)} y2={cy + R0 * Math.sin(a2)}
            />
          );
        })}
        {RING.map((_, i) => {
          const j = (i + 4) % 12;
          const a1 = -Math.PI / 2 + (i / 12) * 2 * Math.PI;
          const a2 = -Math.PI / 2 + (j / 12) * 2 * Math.PI;
          return (
            <line
              key={`tri-${i}`}
              className="gedge trine"
              x1={cx + R0 * Math.cos(a1)} y1={cy + R0 * Math.sin(a1)}
              x2={cx + R0 * Math.cos(a2)} y2={cy + R0 * Math.sin(a2)}
            />
          );
        })}
      </g>
      {RING.map((br, i) => {
        const a = -Math.PI / 2 + (i / 12) * 2 * Math.PI;
        const x = cx + R0 * Math.cos(a);
        const y = cy + R0 * Math.sin(a);
        return (
          <g
            key={br}
            className="gnode"
            onClick={() => onNodeClick?.(i)}
            style={{ cursor: "pointer" }}
          >
            <circle cx={x} cy={y} r="36" />
            <text x={x} y={y - 2}>{ROLES[i]}</text>
            <text className="gb" x={x} y={y + 13}>{br}</text>
          </g>
        );
      })}
    </svg>
  );
}
