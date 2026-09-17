"use client";

import { createContext, useCallback, useContext, useEffect, useRef } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { createChart, getView } from "@/lib/api";
import { DEFAULT_BIRTH } from "@/lib/hooks";
import { SAMPLE_BOARD, SAMPLE_CHART_ID } from "@/lib/sample";
import { useChartStore } from "@/store/chart";
import type { BirthInput, BoardDTO } from "@/lib/types";

async function fetchView(id: string, year: number, month: number): Promise<BoardDTO | null> {
  try {
    const res = await getView(id, year, month > 0 ? month : undefined);
    return res.board;
  } catch {
    return null;
  }
}

interface ChartContextValue {
  recoverChart: () => Promise<string>;
  relapseChart: (input: BirthInput) => Promise<void>;
}

const ChartContext = createContext<ChartContextValue | null>(null);

export function useChartContext(): ChartContextValue {
  const ctx = useContext(ChartContext);
  if (!ctx) throw new Error("useChartContext must be used within ChartProvider");
  return ctx;
}

export function ChartProvider({ children }: { children: React.ReactNode }) {
  const qc = useQueryClient();
  const {
    chartId, isOffline, birthInput, viewYear, viewMonth,
    setChart, setBoard, setFocusedRoleId,
  } = useChartStore();
  const viewRequestSeqRef = useRef(0);

  // View refetch when chart/year/month change (ported from Observatory:81-96).
  useEffect(() => {
    if (!chartId || chartId === SAMPLE_CHART_ID) return;
    const seq = ++viewRequestSeqRef.current;
    const timer = setTimeout(async () => {
      const b = await fetchView(chartId, viewYear, viewMonth);
      if (seq !== viewRequestSeqRef.current) return;
      if (b) {
        setBoard(b);
        qc.invalidateQueries({ queryKey: ["view", chartId] });
      }
    }, 120);
    return () => clearTimeout(timer);
  }, [chartId, viewYear, viewMonth, setBoard, qc]);

  // Boot: restore persisted chart or POST the default (ported from Observatory:135-174).
  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        if (chartId && chartId !== SAMPLE_CHART_ID && !isOffline) {
          const restored = await fetchView(chartId, viewYear, viewMonth);
          if (restored && !cancelled) { setBoard(restored); return; }
        }
        const res = await createChart(birthInput);
        const viewRes = await getView(res.id, viewYear, viewMonth > 0 ? viewMonth : undefined);
        if (cancelled) return;
        setChart(res.id, viewRes.board, false, birthInput);
        setFocusedRoleId(0);
      } catch {
        if (!cancelled) { setChart(SAMPLE_CHART_ID, SAMPLE_BOARD, true, birthInput); setFocusedRoleId(0); }
      }
    })();
    return () => { cancelled = true; };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // Reconnect loop when booted offline (ported from Observatory:178-201).
  useEffect(() => {
    if (!isOffline) return;
    let cancelled = false;
    let timer: ReturnType<typeof setTimeout> | null = null;
    async function reconnect() {
      try {
        const res = await createChart(DEFAULT_BIRTH);
        const viewRes = await getView(res.id, viewYear, viewMonth > 0 ? viewMonth : undefined);
        if (cancelled) return;
        setChart(res.id, viewRes.board, false, DEFAULT_BIRTH);
        setFocusedRoleId(0);
      } catch {
        if (!cancelled) timer = setTimeout(reconnect, 5000);
      }
    }
    timer = setTimeout(reconnect, 1500);
    return () => { cancelled = true; if (timer) clearTimeout(timer); };
  }, [isOffline, viewYear, viewMonth, setChart, setFocusedRoleId]);

  const recoverChart = useCallback(async () => {
    const res = await createChart(birthInput);
    const viewRes = await getView(res.id, viewYear, viewMonth > 0 ? viewMonth : undefined);
    setChart(res.id, viewRes.board, false, birthInput);
    setFocusedRoleId(0);
    qc.invalidateQueries();
    return res.id;
  }, [birthInput, viewYear, viewMonth, setChart, setFocusedRoleId, qc]);

  // Create a fresh chart with new birth data, then load its view and update the store.
  const relapseChart = useCallback(async (input: BirthInput): Promise<void> => {
    const res = await createChart(input);
    const viewRes = await getView(res.id, viewYear, viewMonth > 0 ? viewMonth : undefined);
    setChart(res.id, viewRes.board, false, input);
    setFocusedRoleId(0);
    qc.invalidateQueries();
  }, [viewYear, viewMonth, setChart, setFocusedRoleId, qc]);

  return <ChartContext.Provider value={{ recoverChart, relapseChart }}>{children}</ChartContext.Provider>;
}
