"use client";

import { useCallback, useEffect, useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { createChart, getView } from "@/lib/api";
import { DEFAULT_BIRTH, DEFAULT_VIEW_YEAR } from "@/lib/hooks";
import { SAMPLE_BOARD, SAMPLE_CHART_ID } from "@/lib/sample";
import { useChartStore } from "@/store/chart";
import type { BirthInput, BoardDTO } from "@/lib/types";
import { Rail } from "./Rail";
import { Board } from "./Board";
import { AspectOverlay } from "./AspectOverlay";
import { Markers } from "./Markers";
import { GraphView } from "./GraphView";
import { FocusDrawer } from "./FocusDrawer";
import { Scrubber } from "./Scrubber";

// Derive the current board with cycles overlay from live API
async function fetchView(id: string, year: number, month: number): Promise<BoardDTO | null> {
  try {
    const res = await getView(id, year, month > 0 ? month : undefined);
    return res.board;
  } catch {
    return null;
  }
}

export function Observatory() {
  const qc = useQueryClient();
  const {
    chartId, board, isOffline,
    viewYear, viewMonth,
    focusedRoleId, hoveredBranchId,
    viewMode,
    setChart, setBoard, setViewYear, setViewMonth,
    setFocusedRoleId, setHoveredBranchId, setViewMode,
  } = useChartStore();

  const [formLoading, setFormLoading] = useState(false);
  const [toast, setToast] = useState<{ msg: string; on: boolean }>({ msg: "", on: false });

  // Toast helper
  const showToast = useCallback((msg: string) => {
    setToast({ msg, on: true });
    setTimeout(() => setToast((t) => ({ ...t, on: false })), 2000);
  }, []);

  // Boot: POST default chart, then apply 2026 view
  useEffect(() => {
    let cancelled = false;
    async function boot() {
      try {
        const res = await createChart(DEFAULT_BIRTH);
        if (cancelled) return;
        // Apply năm 2026 view immediately
        const viewRes = await getView(res.id, DEFAULT_VIEW_YEAR);
        if (cancelled) return;
        setChart(res.id, viewRes.board, false);
        // Focus the Mệnh palace (role_id 0)
        setFocusedRoleId(0);
        showToast("Lưu niên 2026 · kéo thanh thời gian / chọn tháng để xem vận");
      } catch {
        // API unreachable — show sample board
        if (!cancelled) {
          setChart(SAMPLE_CHART_ID, SAMPLE_BOARD, true);
          setFocusedRoleId(0);
          showToast("API offline — đang xem lá số mẫu");
        }
      }
    }
    boot();
    return () => { cancelled = true; };
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // When year/month scrubber changes, fetch new view
  const handleYearChange = useCallback(
    async (year: number) => {
      setViewYear(year);
      if (!chartId || chartId === SAMPLE_CHART_ID) return;
      const b = await fetchView(chartId, year, 0);
      if (b) { setBoard(b); qc.invalidateQueries({ queryKey: ["view", chartId] }); }
      showToast(`Lưu niên ${year}`);
    },
    [chartId, setViewYear, setBoard, qc, showToast],
  );

  const handleMonthChange = useCallback(
    async (month: number) => {
      setViewMonth(month);
      if (!chartId || chartId === SAMPLE_CHART_ID) return;
      const b = await fetchView(chartId, viewYear, month);
      if (b) setBoard(b);
    },
    [chartId, viewYear, setViewMonth, setBoard],
  );

  // Birth form submit
  const handleBirthSubmit = useCallback(
    async (input: BirthInput) => {
      setFormLoading(true);
      try {
        const res = await createChart(input);
        // Apply current view year
        const viewRes = await getView(res.id, viewYear);
        setChart(res.id, viewRes.board, false);
        setFocusedRoleId(0);
        showToast(`Lập lá số ${input.year} · ${input.day}/${input.month}`);
      } catch {
        showToast("Lỗi kết nối API — kiểm tra server");
      } finally {
        setFormLoading(false);
      }
    },
    [viewYear, setChart, setFocusedRoleId, showToast],
  );

  // Focus a palace and set aspect overlay
  const handleCellClick = useCallback(
    (roleId: number) => {
      setFocusedRoleId(roleId);
    },
    [setFocusedRoleId],
  );

  // Hover → show aspects
  const handleCellHover = useCallback(
    (branchId: number | null) => {
      setHoveredBranchId(branchId);
    },
    [setHoveredBranchId],
  );

  // Star click — TODO: show pattern panel (out of scope for MVP)
  // eslint-disable-next-line @typescript-eslint/no-unused-vars
  const handleStarClick = useCallback((_starName: string) => {
    // No-op in MVP — pattern DAG left as future work
  }, []);

  // Ref click from analysis — highlight the referenced palace
  const handleRefClick = useCallback(
    (roleName: string) => {
      const cell = board?.cells.find((c) => c.role === roleName);
      if (cell) setFocusedRoleId(cell.role_id);
    },
    [board, setFocusedRoleId],
  );

  // Determine which branch to show aspects for
  const activeBranch = (() => {
    if (!board) return null;
    // Hover takes precedence
    if (hoveredBranchId !== null) {
      return board.cells.find((c) => c.branch_id === hoveredBranchId)?.branch ?? null;
    }
    if (focusedRoleId !== null) {
      return board.cells.find((c) => c.role_id === focusedRoleId)?.branch ?? null;
    }
    return null;
  })();

  const focusedCell = focusedRoleId !== null
    ? board?.cells.find((c) => c.role_id === focusedRoleId) ?? null
    : null;

  const birthYear = DEFAULT_BIRTH.year;

  return (
    <div className="app">
      {/* Cosmos backdrop */}
      <div className="sky" aria-hidden="true" />
      <div className="starfield" aria-hidden="true" />
      <div className="grain" aria-hidden="true" />

      {/* Left rail */}
      <Rail
        board={board}
        viewMode={viewMode}
        onBirthSubmit={handleBirthSubmit}
        onViewModeChange={setViewMode}
        loading={formLoading}
        isOffline={isOffline}
      />

      {/* Center stage */}
      <main className="stage">
        <div className="board-wrap">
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
                hoveredBranchId={hoveredBranchId}
                onCellHover={handleCellHover}
                onCellClick={handleCellClick}
                onStarClick={handleStarClick}
              />
            )}
          </div>

          {/* Aspect SVG overlay */}
          {viewMode === "board" && (
            <AspectOverlay
              activeBranch={activeBranch}
              visible={activeBranch !== null}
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
              onNodeClick={(roleId) => {
                if (roleId !== undefined) setFocusedRoleId(roleId);
              }}
            />
          )}
        </div>
      </main>

      {/* Right panel — focus drawer */}
      <FocusDrawer
        cell={focusedCell}
        chartId={chartId}
        viewYear={viewYear}
        onRefClick={handleRefClick}
      />

      {/* Bottom scrubber */}
      <Scrubber
        year={viewYear}
        month={viewMonth}
        birthYear={birthYear}
        onYearChange={handleYearChange}
        onMonthChange={handleMonthChange}
      />

      {/* Toast notification */}
      <div className={`toast${toast.on ? " on" : ""}`}>{toast.msg}</div>
    </div>
  );
}
