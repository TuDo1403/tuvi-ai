"use client";

import { create } from "zustand";
import type { BirthInput, BoardDTO } from "@/lib/types";
import { DEFAULT_BIRTH, DEFAULT_VIEW_YEAR } from "@/lib/hooks";

type ViewMode = "board" | "graph";

interface ChartState {
  // Chart identity
  chartId: string | null;
  board: BoardDTO | null;
  birthInput: BirthInput;
  isOffline: boolean; // true when showing the sample fallback

  // Temporal controls
  viewYear: number;
  viewMonth: number; // 0 = "year" (no month selected)

  // UI focus state
  focusedRoleId: number | null; // role_id of focused palace (drives the drawer)
  dimmed: boolean; // true → emphasise the focused palace's tam-phương-tứ-chính
  hoveredBranchId: number | null; // branch_id of hovered palace
  viewMode: ViewMode;

  // Actions
  setChart: (id: string, board: BoardDTO, offline?: boolean, birthInput?: BirthInput) => void;
  setViewYear: (year: number) => void;
  setViewMonth: (month: number) => void;
  setBoard: (board: BoardDTO) => void;
  setFocusedRoleId: (roleId: number | null) => void;
  setDimmed: (dimmed: boolean) => void;
  setHoveredBranchId: (branchId: number | null) => void;
  setViewMode: (mode: ViewMode) => void;
}

export const useChartStore = create<ChartState>((set) => ({
  chartId: null,
  board: null,
  birthInput: DEFAULT_BIRTH,
  isOffline: false,
  viewYear: DEFAULT_VIEW_YEAR,
  viewMonth: 0,
  focusedRoleId: null,
  dimmed: false,
  hoveredBranchId: null,
  viewMode: "board",

  setChart: (id, board, offline = false, birthInput) =>
    set((state) => ({ chartId: id, board, isOffline: offline, birthInput: birthInput ?? state.birthInput })),
  setViewYear: (year) => set({ viewYear: year, viewMonth: 0 }),
  setViewMonth: (month) => set({ viewMonth: month }),
  setBoard: (board) => set({ board }),
  setFocusedRoleId: (roleId) => set({ focusedRoleId: roleId }),
  setDimmed: (dimmed) => set({ dimmed }),
  setHoveredBranchId: (branchId) => set({ hoveredBranchId: branchId }),
  setViewMode: (mode) => set({ viewMode: mode }),
}));
