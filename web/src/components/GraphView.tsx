"use client";

import { useGraph } from "@/lib/hooks";
import { RING } from "./AspectOverlay";

interface GraphViewProps {
  chartId: string | null;
  onNodeClick?: (roleId: number | undefined) => void;
}

export function GraphView({ chartId, onNodeClick }: GraphViewProps) {
  const { data, isLoading } = useGraph(chartId);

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

  // Palace nodes by branch
  const palaceNodes = nodes.filter((n) => n.branch);
  const pos: Record<string, [number, number]> = {};
  palaceNodes.forEach((n, i) => {
    const a = -Math.PI / 2 + (i / palaceNodes.length) * 2 * Math.PI;
    const branch = n.branch ?? "";
    pos[branch] = [cx + R0 * Math.cos(a), cy + R0 * Math.sin(a)];
  });

  // Also use RING order for stable positioning
  RING.forEach((br, i) => {
    const a = -Math.PI / 2 + (i / 12) * 2 * Math.PI;
    if (!pos[br]) pos[br] = [cx + R0 * Math.cos(a), cy + R0 * Math.sin(a)];
  });

  return (
    <svg
      viewBox="0 0 760 760"
      className="graph on"
      style={{ opacity: 1, pointerEvents: "auto" }}
    >
      {/* edges */}
      <g>
        {edges.map((e, i) => {
          const fromNode = nodes.find((n) => n.id === e.from);
          const toNode = nodes.find((n) => n.id === e.to);
          const from = fromNode?.branch ? pos[fromNode.branch] : null;
          const to = toNode?.branch ? pos[toNode.branch] : null;
          if (!from || !to) return null;
          return (
            <line
              key={i}
              className={`gedge ${e.kind === "trine" ? "trine" : "opp"}`}
              x1={from[0]} y1={from[1]}
              x2={to[0]} y2={to[1]}
            />
          );
        })}
      </g>
      {/* palace nodes */}
      {palaceNodes.map((n) => {
        const p = pos[n.branch ?? ""];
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
    </svg>
  );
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
