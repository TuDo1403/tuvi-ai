"use client";

import { create } from "zustand";
import { createJSONStorage, persist } from "zustand/middleware";
import type { BirthInput, BoardDTO } from "@/lib/types";
import { DEFAULT_BIRTH, DEFAULT_VIEW_YEAR } from "@/lib/hooks";

type ViewMode = "board" | "graph";
export type AppearanceMode = "modern" | "classic";

const noopStorage = {
  getItem: () => null,
  setItem: () => undefined,
  removeItem: () => undefined,
};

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
  appearanceMode: AppearanceMode;

  // Actions
  setChart: (id: string, board: BoardDTO, offline?: boolean, birthInput?: BirthInput) => void;
  setViewYear: (year: number) => void;
  setViewMonth: (month: number) => void;
  setBoard: (board: BoardDTO) => void;
  setFocusedRoleId: (roleId: number | null) => void;
  setDimmed: (dimmed: boolean) => void;
  setHoveredBranchId: (branchId: number | null) => void;
  setViewMode: (mode: ViewMode) => void;
  setAppearanceMode: (mode: AppearanceMode) => void;
}

export const useChartStore = create<ChartState>()(
  persist(
    (set) => ({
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
      appearanceMode: "modern",

      setChart: (id, board, offline = false, birthInput) =>
        set((state) => ({ chartId: id, board, isOffline: offline, birthInput: birthInput ?? state.birthInput })),
      setViewYear: (year) => set({ viewYear: year, viewMonth: 0 }),
      setViewMonth: (month) => set({ viewMonth: month }),
      setBoard: (board) => set({ board }),
      setFocusedRoleId: (roleId) => set({ focusedRoleId: roleId }),
      setDimmed: (dimmed) => set({ dimmed }),
      setHoveredBranchId: (branchId) => set({ hoveredBranchId: branchId }),
      setViewMode: (mode) => set({ viewMode: mode }),
      setAppearanceMode: (mode) => set({ appearanceMode: mode }),
    }),
    {
      name: "tuvi.chart.ui",
      version: 1,
      storage: createJSONStorage(() => (typeof window === "undefined" ? noopStorage : window.localStorage)),
      partialize: (state) => ({
        chartId: state.chartId,
        board: state.board,
        birthInput: state.birthInput,
        isOffline: state.isOffline,
        viewYear: state.viewYear,
        viewMonth: state.viewMonth,
        focusedRoleId: state.focusedRoleId,
        dimmed: state.dimmed,
        viewMode: state.viewMode,
        appearanceMode: state.appearanceMode,
      }),
    },
  ),
);
