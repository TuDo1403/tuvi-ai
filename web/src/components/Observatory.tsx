"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { createChart, getView } from "@/lib/api";
import { DEFAULT_BIRTH } from "@/lib/hooks";
import { SAMPLE_BOARD, SAMPLE_CHART_ID } from "@/lib/sample";
import { useChartStore } from "@/store/chart";
import type { BirthInput, BoardDTO, CellDTO, StarDTO } from "@/lib/types";
import { Rail } from "./Rail";
import { Board } from "./chart/Board";
import { AspectOverlay } from "./chart/AspectOverlay";
import { Markers } from "./chart/Markers";
import { PhiHoaOverlay } from "./chart/PhiHoaOverlay";
import { GraphView } from "./chart/GraphView";
import { FocusDrawer, type SelectedStarContext } from "./FocusDrawer";
import { Scrubber } from "./chart/Scrubber";

// Derive the current board with cycles overlay from live API
async function fetchView(id: string, year: number, month: number): Promise<BoardDTO | null> {
  try {
    const res = await getView(id, year, month > 0 ? month : undefined);
    return res.board;
  } catch {
    return null;
  }
}

async function loadLiveDefaultChart(year: number, month: number): Promise<{ id: string; board: BoardDTO }> {
  const res = await createChart(DEFAULT_BIRTH);
  const viewRes = await getView(res.id, year, month > 0 ? month : undefined);
  return { id: res.id, board: viewRes.board };
}

const CAN = ["Giáp", "Ất", "Bính", "Đinh", "Mậu", "Kỷ", "Canh", "Tân", "Nhâm", "Quý"];
const CHI = ["Tý", "Sửu", "Dần", "Mão", "Thìn", "Tỵ", "Ngọ", "Mùi", "Thân", "Dậu", "Tuất", "Hợi"];
const MOBILE_BOARD_SIZE = 700;

function canChi(year: number): string {
  return `${CAN[(year + 6) % 10]} ${CHI[(year + 8) % 12]}`;
}

function timelineToastLabel(year: number, month: number, birthYear: number): string {
  const monthLabel = month > 0 ? `Tháng ${month} · ` : "";
  return `${monthLabel}Lưu niên ${year} (${canChi(year)}) · ${year - birthYear + 1} tuổi`;
}

export function Observatory() {
  const qc = useQueryClient();
  const {
    chartId, board, isOffline,
    birthInput,
    viewYear, viewMonth,
    focusedRoleId, dimmed, hoveredBranchId,
    viewMode, appearanceMode,
    setChart, setBoard, setViewYear, setViewMonth,
    setFocusedRoleId, setDimmed, setHoveredBranchId, setViewMode, setAppearanceMode,
  } = useChartStore();

  const [formLoading, setFormLoading] = useState(false);
  const [toast, setToast] = useState<{ msg: string; on: boolean }>({ msg: "", on: false });
  const toastTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const viewRequestSeqRef = useRef(0);
  const viewYearRef = useRef(viewYear);
  const viewMonthRef = useRef(viewMonth);
  const [selectedStar, setSelectedStar] = useState<SelectedStarContext | null>(null);
  const stageRef = useRef<HTMLElement | null>(null);

  // Toast helper
  const showToast = useCallback((msg: string) => {
    if (toastTimerRef.current) clearTimeout(toastTimerRef.current);
    setToast({ msg, on: true });
    toastTimerRef.current = setTimeout(() => setToast((t) => ({ ...t, on: false })), 3200);
  }, []);

  useEffect(() => {
    viewYearRef.current = viewYear;
    viewMonthRef.current = viewMonth;
  }, [viewYear, viewMonth]);

  useEffect(() => {
    if (!chartId || chartId === SAMPLE_CHART_ID) return;
    const requestSeq = ++viewRequestSeqRef.current;
    const timer = setTimeout(async () => {
      const b = await fetchView(chartId, viewYear, viewMonth);
      if (requestSeq !== viewRequestSeqRef.current) return;
      if (b) {
        setBoard(b);
        qc.invalidateQueries({ queryKey: ["view", chartId] });
      }
    }, 120);

    return () => {
      clearTimeout(timer);
    };
  }, [chartId, viewYear, viewMonth, setBoard, qc]);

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

  // Boot: restore the persisted chart when present; otherwise POST default chart.
  useEffect(() => {
    let cancelled = false;
    async function boot() {
      const bootChartId = chartId;
      const bootBirthInput = birthInput;
      const bootYear = viewYear;
      const bootMonth = viewMonth;
      try {
        if (bootChartId && bootChartId !== SAMPLE_CHART_ID && !isOffline) {
          const restoredBoard = await fetchView(bootChartId, bootYear, bootMonth);
          if (restoredBoard) {
            if (cancelled) return;
            setBoard(restoredBoard);
            showToast(`Đã khôi phục lá số · lưu niên ${bootYear}`);
            return;
          }
        }

        const res = await createChart(bootBirthInput);
        const viewRes = await getView(res.id, bootYear, bootMonth > 0 ? bootMonth : undefined);
        if (cancelled) return;
        setChart(res.id, viewRes.board, false, bootBirthInput);
        setSelectedStar(null);
        // Focus the Mệnh palace (role_id 0)
        setFocusedRoleId(0);
        showToast(`Timeline hiển thị: Lưu niên ${bootYear} · agent chỉ luận vận khi câu hỏi có thời gian`);
      } catch {
        // API unreachable — show sample board
        if (!cancelled) {
          setChart(SAMPLE_CHART_ID, SAMPLE_BOARD, true, bootBirthInput);
          setSelectedStar(null);
          setFocusedRoleId(0);
          showToast("API offline — đang xem lá số mẫu");
        }
      }
    }
    boot();
    return () => { cancelled = true; };
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // If the app booted before the API was ready, recover automatically instead
  // of leaving users stuck on the sample chart until a full page reload.
  useEffect(() => {
    if (!isOffline) return;
    let cancelled = false;
    let timer: ReturnType<typeof setTimeout> | null = null;

    async function reconnect() {
      try {
        const res = await loadLiveDefaultChart(viewYear, viewMonth);
        if (cancelled) return;
        setChart(res.id, res.board, false, DEFAULT_BIRTH);
        setSelectedStar(null);
        setFocusedRoleId(0);
        showToast(`API đã kết nối · lưu niên ${viewYear}`);
      } catch {
        if (!cancelled) timer = setTimeout(reconnect, 5000);
      }
    }

    timer = setTimeout(reconnect, 1500);
    return () => {
      cancelled = true;
      if (timer) clearTimeout(timer);
    };
  }, [isOffline, viewYear, viewMonth, setChart, setFocusedRoleId, showToast]);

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

  // When year/month scrubber changes, fetch new view
  const handleYearChange = useCallback(
    (year: number) => {
      const month = viewMonthRef.current;
      viewYearRef.current = year;
      setViewYear(year);
      showToast(`Timeline hiển thị: ${timelineToastLabel(year, month, birthInput.year)} · agent chỉ luận vận khi câu hỏi có thời gian`);
    },
    [birthInput.year, setViewYear, showToast],
  );

  const handleMonthChange = useCallback(
    (month: number) => {
      const year = viewYearRef.current;
      viewMonthRef.current = month;
      setViewMonth(month);
      showToast(`Timeline hiển thị: ${timelineToastLabel(year, month, birthInput.year)} · tháng chỉ dùng cho câu hỏi vận hạn`);
    },
    [birthInput.year, setViewMonth, showToast],
  );

  // Birth form submit
  const handleBirthSubmit = useCallback(
    async (input: BirthInput) => {
      setFormLoading(true);
      try {
        const res = await createChart(input);
        // Apply current view year
        const viewRes = await getView(res.id, viewYear);
        setChart(res.id, viewRes.board, false, input);
        setSelectedStar(null);
        setFocusedRoleId(0);
        setDimmed(false);
        showToast(`Lập lá số ${input.year} · ${input.day}/${input.month}`);
      } catch {
        showToast("Lỗi kết nối API — kiểm tra server");
      } finally {
        setFormLoading(false);
      }
    },
    [viewYear, setChart, setFocusedRoleId, setDimmed, showToast],
  );

  // Click a palace → focus it and emphasise its tam-phương-tứ-chính.
  const handleCellClick = useCallback(
    (roleId: number) => {
      setFocusedRoleId(roleId);
      setDimmed(true);
      setSelectedStar(null);
    },
    [setFocusedRoleId, setDimmed],
  );

  // Click outside any palace (empty stage / board centre) → un-focus: every
  // palace lights up again. The drawer keeps the last palace for reference.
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
  }, [setFocusedRoleId, setDimmed]);

  // Ref click from analysis — highlight the referenced palace
  const handleRefClick = useCallback(
    (roleName: string) => {
      const cell = board?.cells.find((c) => c.role === roleName);
      if (cell) {
        setFocusedRoleId(cell.role_id);
        setDimmed(true);
        setSelectedStar(null);
      }
    },
    [board, setFocusedRoleId, setDimmed],
  );

  const recoverChart = useCallback(async () => {
    const res = await createChart(birthInput);
    const viewRes = await getView(res.id, viewYear, viewMonth > 0 ? viewMonth : undefined);
    setChart(res.id, viewRes.board, false, birthInput);
    setSelectedStar(null);
    setFocusedRoleId(0);
    setDimmed(false);
    qc.invalidateQueries();
    showToast("Đã khôi phục lá số sau khi API restart");
    return res.id;
  }, [birthInput, viewYear, viewMonth, setChart, setFocusedRoleId, setDimmed, qc, showToast]);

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

  const focusedCell = focusedRoleId !== null
    ? board?.cells.find((c) => c.role_id === focusedRoleId) ?? null
    : null;

  const birthYear = birthInput.year;

  return (
    <div className={`app theme-${appearanceMode}`}>
      {/* Cosmos backdrop */}
      <div className="sky" aria-hidden="true" />
      <div className="starfield" aria-hidden="true" />
      <div className="grain" aria-hidden="true" />

      {/* Left rail */}
      <Rail
        board={board}
        viewMode={viewMode}
        appearanceMode={appearanceMode}
        onBirthSubmit={handleBirthSubmit}
        onViewModeChange={setViewMode}
        onAppearanceModeChange={setAppearanceMode}
        loading={formLoading}
        isOffline={isOffline}
      />

      {/* Center stage */}
      <main ref={stageRef} className="stage" onClick={handleStageClick}>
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
      </main>

      {/* Right panel — focus drawer */}
      <FocusDrawer
        cell={focusedCell}
        board={board}
        selectedStar={selectedStar}
        chartId={chartId}
        viewYear={viewYear}
        viewMonth={viewMonth}
        onRefClick={handleRefClick}
        onRecoverChart={recoverChart}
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
