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

const BOARD_WIDTH = 100;
const BOARD_HEIGHT = 140;
const CELL_WIDTH = BOARD_WIDTH / 4;
const CELL_HEIGHT = BOARD_HEIGHT / 4;
const BOARD_CENTER_X = BOARD_WIDTH / 2;
const BOARD_CENTER_Y = BOARD_HEIGHT / 2;
const BOARD_VIEW_BOX = `0 0 ${BOARD_WIDTH} ${BOARD_HEIGHT}`;

function branchAt(idx: number): string {
  return RING[((idx % 12) + 12) % 12];
}

// Anchor for board overlay lines, in SVG viewBox coordinates. The viewBox uses
// the same 1:1.4 rectangle as the board, so each palace is 25 x 35 units. Each
// palace has one stable visual anchor: inner edge center for side palaces, inner
// corner for corner palaces.
function branchAnchor(branch: string): [number, number] {
  const coord = GRID_MAP[branch];
  if (!coord) return [BOARD_CENTER_X, BOARD_CENTER_Y];
  const [r, c] = coord;
  let x = (c + 0.5) * CELL_WIDTH;
  let y = (r + 0.5) * CELL_HEIGHT;
  if (c === 0) x = CELL_WIDTH;
  else if (c === 3) x = BOARD_WIDTH - CELL_WIDTH;
  if (r === 0) y = CELL_HEIGHT;
  else if (r === 3) y = BOARD_HEIGHT - CELL_HEIGHT;
  return [x, y];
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

  const trineEdges = [
    edge(activeBranch, trines[0]),
    edge(trines[0], trines[1]),
    edge(trines[1], activeBranch),
  ];
  const oppEdge = edge(activeBranch, opp);
  const endpointDots = [
    ...trineEdges.flatMap((e) => [
      { x: e.x1, y: e.y1, cls: e.from === activeBranch ? " active" : "" },
      { x: e.x2, y: e.y2, cls: e.to === activeBranch ? " active" : "" },
    ]),
    { x: oppEdge.x1, y: oppEdge.y1, cls: " active oppose-source" },
    { x: oppEdge.x2, y: oppEdge.y2, cls: " oppose" },
  ];

  return (
    <svg
      className={`aspects${visible ? " on" : ""}`}
      viewBox={BOARD_VIEW_BOX}
      preserveAspectRatio="none"
    >
      {/* Tam phương triangle edges */}
      {trineEdges.map((e) => (
        <line key={`trine-${e.from}-${e.to}`} className="trine" x1={e.x1} y1={e.y1} x2={e.x2} y2={e.y2} />
      ))}
      {/* Tứ chính / xung chiếu edge */}
      <line className="opp" x1={oppEdge.x1} y1={oppEdge.y1} x2={oppEdge.x2} y2={oppEdge.y2} />
      <g className="aspect-points">
        {endpointDots.map((dot, i) => (
          <circle
            key={`${dot.x}-${dot.y}-${i}`}
            className={`aspect-point${dot.cls}`}
            cx={dot.x}
            cy={dot.y}
            r={dot.cls.includes("active") ? "1.35" : "1.05"}
          />
        ))}
      </g>
    </svg>
  );
}

function edge(from: string, to: string) {
  const [x1, y1] = branchAnchor(from);
  const [x2, y2] = branchAnchor(to);
  return { from, to, x1, y1, x2, y2 };
}

export {
  RING,
  GRID_MAP,
  BOARD_WIDTH,
  BOARD_HEIGHT,
  CELL_WIDTH,
  CELL_HEIGHT,
  BOARD_CENTER_X,
  BOARD_CENTER_Y,
  BOARD_VIEW_BOX,
  branchAt,
  branchAnchor,
};
