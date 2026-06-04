"use client";

import { useMutation, useQuery } from "@tanstack/react-query";
import { createChart, getGraph, getPalace, getView } from "./api";
import type { BirthInput } from "./types";

// Default birth data: solar 3/12/2004, hour 2:30, female
export const DEFAULT_BIRTH: BirthInput = {
  calendar: "solar",
  day: 3,
  month: 12,
  year: 2004,
  hour: 2,
  minute: 30,
  male: false,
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

export function useGraph(id: string | null) {
  return useQuery({
    queryKey: ["graph", id],
    queryFn: () => getGraph(id!),
    enabled: !!id && id !== "sample",
    staleTime: 300_000,
  });
}

export function usePalace(id: string | null, roleId: number | null) {
  return useQuery({
    queryKey: ["palace", id, roleId],
    queryFn: () => getPalace(id!, roleId!),
    enabled: !!id && roleId !== null && id !== "sample",
    staleTime: 300_000,
  });
}
