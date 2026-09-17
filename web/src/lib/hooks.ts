"use client";

import { useMutation, useQuery } from "@tanstack/react-query";
import { createChart, getGraph, getPalace, getView } from "./api";
import type { BirthInput } from "./types";

// Default birth data: solar 14/03/2000, hour 15:30, male
export const DEFAULT_BIRTH: BirthInput = {
  calendar: "solar",
  day: 14,
  month: 3,
  year: 2000,
  hour: 15,
  minute: 30,
  male: true,
  leap_month: false,
};

export const DEFAULT_VIEW_YEAR = 2026;

export function useCreateChart() {
  return useMutation({ mutationFn: createChart });
}

export function useView(id: string | null, year: number, month?: number) {
  return useQuery({
    queryKey: ["view", id, year, month],
    queryFn: () => getView(id!, year, month),
    enabled: !!id && id !== "sample",
    staleTime: 60_000,
  });
}

export function useGraph(id: string | null, year: number, month?: number) {
  return useQuery({
    queryKey: ["graph", id, year, month],
    queryFn: () => getGraph(id!, year, month),
    enabled: !!id && id !== "sample",
    staleTime: 300_000,
  });
}

export function usePalace(id: string | null, roleId: number | null, year?: number, month?: number) {
  return useQuery({
    queryKey: ["palace", id, roleId, year, month],
    queryFn: () => getPalace(id!, roleId!, year, month),
    enabled: !!id && roleId !== null && id !== "sample",
    staleTime: 300_000,
  });
}
