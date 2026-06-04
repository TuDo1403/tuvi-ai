"use client";

// Branch order index (Tý=0, Sửu=1, ..., Hợi=11)
const RING = ["Tý","Sửu","Dần","Mão","Thìn","Tỵ","Ngọ","Mùi","Thân","Dậu","Tuất","Hợi"];

// Grid layout for the 4×4 board — each branch → [row, col]
const GRID_MAP: Record<string, [number, number]> = {
  Tỵ: [0, 0], Ngọ: [0, 1], Mùi: [0, 2], Thân: [0, 3],
  Thìn: [1, 0],                                Dậu: [1, 3],
  Mão: [2, 0],                                Tuất: [2, 3],
  Dần: [3, 0], Sửu: [3, 1], Tý: [3, 2], Hợi: [3, 3],
};

function branchAt(idx: number): string {
  return RING[((idx % 12) + 12) % 12];
}

// Center of a palace cell in SVG viewBox 0-100 coordinates
function cc(branch: string): [number, number] {
  const coord = GRID_MAP[branch];
  if (!coord) return [50, 50];
  const [r, c] = coord;
  return [(c + 0.5) / 4 * 100, (r + 0.5) / 4 * 100];
}

interface AspectOverlayProps {
  // The branch currently hovered or focused
  activeBranch: string | null;
  visible: boolean;
}

export function AspectOverlay({ activeBranch, visible }: AspectOverlayProps) {
  if (!activeBranch || !GRID_MAP[activeBranch]) return null;

  const idx = RING.indexOf(activeBranch);
  const trines = [branchAt(idx + 4), branchAt(idx + 8)];
  const opp = branchAt(idx + 6);

  const [ax, ay] = cc(activeBranch);
  const [t1x, t1y] = cc(trines[0]);
  const [t2x, t2y] = cc(trines[1]);
  const [ox, oy] = cc(opp);

  return (
    <svg
      className={`aspects${visible ? " on" : ""}`}
      viewBox="0 0 100 100"
      preserveAspectRatio="none"
    >
      {/* Tam phương triangle fill */}
      <polygon
        className="tri-fill"
        points={`${ax},${ay} ${t1x},${t1y} ${t2x},${t2y}`}
      />
      {/* Tứ chính trine lines */}
      <line className="trine" x1={ax} y1={ay} x2={t1x} y2={t1y} />
      <line className="trine" x1={t1x} y1={t1y} x2={t2x} y2={t2y} />
      <line className="trine" x1={t2x} y1={t2y} x2={ax} y2={ay} />
      {/* Xung chiếu opposition line */}
      <line className="opp" x1={ax} y1={ay} x2={ox} y2={oy} />
    </svg>
  );
}

export { RING, GRID_MAP, branchAt };
