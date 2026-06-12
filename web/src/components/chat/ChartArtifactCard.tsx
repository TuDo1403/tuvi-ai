"use client";

import { Board } from "@/components/chart/Board";
import { t } from "@/i18n/t";
import type { BoardDTO } from "@/lib/types";

const NO_OP = () => {};

// Read-only, inert mini board anchoring a reading. Tap → open full Lá số.
//
// The Board component renders a React fragment of CSS-grid items; the actual
// grid container is the parent `.board` div. Here we create a standalone
// `.mini-board-grid` container sized to the real board pixel dimensions
// (~760×760px) and then use CSS `transform: scale()` to fit it into the
// 120×120px `.artifact-board` frame (scale ≈ 120/760 ≈ 0.158).
export function ChartArtifactCard({
  board,
  subtitle,
  onOpen,
}: {
  board: BoardDTO;
  subtitle: string;
  onOpen: () => void;
}) {
  return (
    <button type="button" className="artifact-card" onClick={onOpen} aria-label={t("chat.artifactOpen")}>
      <span className="artifact-head">
        {"📜 "}{t("chat.artifactTitle")} <span className="artifact-expand" aria-hidden="true">⤢</span>
      </span>
      <span className="artifact-board" aria-hidden="true">
        {/* .board provides the 4×4 CSS grid required by Board's fragment children.
            position:absolute on .board is overridden to relative here so it
            participates in normal flow at its natural (scaled) size. */}
        <div className="board artifact-board-inner">
          <Board
            board={board}
            focusedRoleId={null}
            dimmed={false}
            hoveredBranchId={null}
            viewMonth={0}
            onCellHover={NO_OP}
            onCellClick={NO_OP}
            onStarClick={NO_OP}
          />
        </div>
      </span>
      {subtitle && <span className="artifact-sub">{subtitle}</span>}
    </button>
  );
}
