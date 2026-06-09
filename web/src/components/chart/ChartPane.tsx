"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { useRouter } from "next/navigation";
import dynamic from "next/dynamic";
import { useChartStore } from "@/store/chart";
import { useIsDesktop } from "@/lib/useMediaQuery";
import { t } from "@/i18n/t";
import type { CellDTO, StarDTO } from "@/lib/types";
import type { SelectedStarContext } from "./types";
import { Board } from "./Board";
import { AspectOverlay } from "./AspectOverlay";
import { Markers } from "./Markers";
import { PhiHoaOverlay } from "./PhiHoaOverlay";
import { Scrubber } from "./Scrubber";

import { BottomSheet } from "@/components/overlay/BottomSheet";
import { SlideOver } from "@/components/overlay/SlideOver";
import { EntityInspector } from "@/components/overlay/EntityInspector";

// GraphView (Tinh Đồ) is only shown in "graph" mode. Lazy-load it so its
// SVG layout and graph-data hooks are excluded from the initial bundle.
const GraphView = dynamic(
  () => import("./GraphView").then((m) => m.GraphView),
  {
    ssr: false,
    loading: () => <div className="skeleton" style={{ height: 480 }} />,
  },
);

const MOBILE_BOARD_SIZE = 700;

export function ChartPane() {
  const {
    chartId, board, birthInput,
    viewYear, viewMonth,
    focusedRoleId, dimmed, hoveredBranchId,
    viewMode,
    setViewYear, setViewMonth,
    setFocusedRoleId, setDimmed, setHoveredBranchId,
  } = useChartStore();

  const router = useRouter();
  const isDesktop = useIsDesktop();
  const viewYearRef = useRef(viewYear);
  const viewMonthRef = useRef(viewMonth);
  const [selectedStar, setSelectedStar] = useState<SelectedStarContext | null>(null);
  // Gate the inspector layer on an explicit user click. Deriving `open` from
  // focusedRoleId would open it on boot, since ChartProvider seeds
  // focusedRoleId=0 (Mệnh) and that value is persisted.
  const [inspectorOpen, setInspectorOpen] = useState(false);
  const stageRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    viewYearRef.current = viewYear;
    viewMonthRef.current = viewMonth;
  }, [viewYear, viewMonth]);

  // Mobile board-fit: scale the 700px board down to the available stage box
  // (ported from Observatory:98-132).
  useEffect(() => {
    const stage = stageRef.current;
    if (!stage) return;

    const syncMobileBoardFit = () => {
      if (!window.matchMedia("(max-width: 900px)").matches) {
        stage.style.removeProperty("--mobile-board-scale");
        stage.style.removeProperty("--mobile-board-visual-size");
        return;
      }

      const style = window.getComputedStyle(stage);
      const paddingX = parseFloat(style.paddingLeft) + parseFloat(style.paddingRight);
      const paddingY = parseFloat(style.paddingTop) + parseFloat(style.paddingBottom);
      const availableWidth = Math.max(1, stage.clientWidth - paddingX);
      const availableHeight = Math.max(1, stage.clientHeight - paddingY);
      const scale = Math.min(1, availableWidth / MOBILE_BOARD_SIZE, availableHeight / MOBILE_BOARD_SIZE);

      stage.style.setProperty("--mobile-board-scale", scale.toFixed(4));
      stage.style.setProperty("--mobile-board-visual-size", `${Math.floor(MOBILE_BOARD_SIZE * scale)}px`);
    };

    syncMobileBoardFit();

    const observer = typeof ResizeObserver !== "undefined"
      ? new ResizeObserver(syncMobileBoardFit)
      : null;
    observer?.observe(stage);
    window.addEventListener("resize", syncMobileBoardFit);

    return () => {
      observer?.disconnect();
      window.removeEventListener("resize", syncMobileBoardFit);
    };
  }, []);

  // Re-sync the locally-selected star when the board updates (ported from
  // Observatory:203-219). Drops the selection if its palace/star disappeared.
  useEffect(() => {
    if (!board || !selectedStar) return;
    const id = setTimeout(() => {
      const nextCell = board.cells.find((c) => c.role_id === selectedStar.cell.role_id);
      const nextStar = nextCell?.stars.find((s) => (
        s.star_id === selectedStar.star.star_id && s.prefix === selectedStar.star.prefix
      ));
      if (!nextCell || !nextStar) {
        setSelectedStar(null);
        return;
      }
      if (nextCell !== selectedStar.cell || nextStar !== selectedStar.star) {
        setSelectedStar({ cell: nextCell, star: nextStar });
      }
    }, 0);
    return () => clearTimeout(id);
  }, [board, selectedStar]);

  // Scrubber handlers (ported from Observatory:222-240, toast dropped).
  const handleYearChange = useCallback(
    (year: number) => {
      viewYearRef.current = year;
      setViewYear(year);
    },
    [setViewYear],
  );

  const handleMonthChange = useCallback(
    (month: number) => {
      viewMonthRef.current = month;
      setViewMonth(month);
    },
    [setViewMonth],
  );

  // Click a palace → focus it and emphasise its tam-phương-tứ-chính.
  const handleCellClick = useCallback(
    (roleId: number) => {
      setFocusedRoleId(roleId);
      setDimmed(true);
      setSelectedStar(null);
      setInspectorOpen(true);
    },
    [setFocusedRoleId, setDimmed],
  );

  // Click outside any palace (empty stage / board centre) → un-focus.
  const handleStageClick = useCallback(
    (e: React.MouseEvent) => {
      const target = e.target as HTMLElement;
      if (target.closest(".cell") || target.closest(".star")) return;
      setDimmed(false);
    },
    [setDimmed],
  );

  // Hover → show aspects
  const handleCellHover = useCallback(
    (branchId: number | null) => {
      setHoveredBranchId(branchId);
    },
    [setHoveredBranchId],
  );

  const handleStarClick = useCallback((star: StarDTO, cell: CellDTO) => {
    setSelectedStar({ star, cell });
    setFocusedRoleId(cell.role_id);
    setDimmed(true);
    setInspectorOpen(true);
  }, [setFocusedRoleId, setDimmed]);

  // Close just dismisses the inspector layer; the board keeps its own focus.
  const handleInspectorClose = useCallback(() => {
    setInspectorOpen(false);
    setSelectedStar(null);
    setDimmed(false);
  }, [setDimmed]);

  const handleAsk = useCallback(
    (entityAddr: string) => {
      setInspectorOpen(false);
      router.push("/luan-giai?entity=" + encodeURIComponent(entityAddr));
    },
    [router],
  );

  const focusedCell = focusedRoleId !== null
    ? board?.cells.find((c) => c.role_id === focusedRoleId) ?? null
    : null;
  const open = inspectorOpen && (focusedCell !== null || selectedStar !== null);
  const inspectorEl = (
    <EntityInspector
      cell={focusedCell}
      selectedStar={selectedStar}
      board={board}
      chartId={chartId}
      viewYear={viewYear}
      viewMonth={viewMonth}
      onClose={handleInspectorClose}
      onAsk={handleAsk}
    />
  );

  // Board overlays share the same palace-edge anchors:
  //  · hover/focus → tam-phương-tứ-chính aspect DAG
  //  · focus      → phi-hóa flights + drawer
  const hoveredBranch =
    hoveredBranchId !== null
      ? board?.cells.find((c) => c.branch_id === hoveredBranchId)?.branch ?? null
      : null;
  const focusedBranch =
    focusedRoleId !== null
      ? board?.cells.find((c) => c.role_id === focusedRoleId)?.branch ?? null
      : null;
  const aspectBranch = hoveredBranch ?? (dimmed ? focusedBranch : null);
  const phiBranch = dimmed ? focusedBranch : null;
  const hideCoreContent = viewMode === "board" && phiBranch !== null;

  const birthYear = birthInput.year;

  return (
    <div className="pane pane-chart">
      <div ref={stageRef} className="stage" onClick={handleStageClick}>
        <div className={`board-wrap${hideCoreContent ? " focus-overlay" : ""}`}>
          {/* 4×4 board */}
          <div
            className={`board${viewMode === "graph" ? " off" : ""}`}
            id="board"
            onMouseLeave={() => setHoveredBranchId(null)}
          >
            {board && (
              <Board
                board={board}
                focusedRoleId={focusedRoleId}
                dimmed={dimmed}
                hoveredBranchId={hoveredBranchId}
                viewMonth={viewMonth}
                onCellHover={handleCellHover}
                onCellClick={handleCellClick}
                onStarClick={handleStarClick}
              />
            )}
          </div>

          {/* Aspect SVG overlay — hover (tam phương tứ chính) */}
          {viewMode === "board" && (
            <AspectOverlay
              activeBranch={aspectBranch}
              visible={aspectBranch !== null}
            />
          )}

          {/* Palace-stem Phi Hóa flights — focus (clicked palace) */}
          {viewMode === "board" && board && (
            <PhiHoaOverlay
              flights={board.phi_hoa ?? []}
              activeBranch={phiBranch}
            />
          )}

          {/* Tuần/Triệt markers */}
          {viewMode === "board" && board && (
            <Markers cells={board.cells} />
          )}

          {/* Graph / Tinh Đồ */}
          {viewMode === "graph" && (
            <GraphView
              chartId={chartId}
              year={viewYear}
              month={viewMonth}
              onNodeClick={(roleId) => {
                if (roleId !== undefined) setFocusedRoleId(roleId);
              }}
            />
          )}
        </div>
      </div>

      {/* Bottom scrubber */}
      <Scrubber
        year={viewYear}
        month={viewMonth}
        birthYear={birthYear}
        onYearChange={handleYearChange}
        onMonthChange={handleMonthChange}
      />

      {/* Contextual entity inspector — slide-over on desktop, bottom sheet on mobile */}
      {isDesktop
        ? <SlideOver open={open} onClose={handleInspectorClose} label={t("inspector.emptyTitle")}>{inspectorEl}</SlideOver>
        : <BottomSheet open={open} onClose={handleInspectorClose} label={t("inspector.emptyTitle")}>{inspectorEl}</BottomSheet>}
    </div>
  );
}
