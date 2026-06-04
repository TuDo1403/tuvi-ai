import type { BirthInput, ChartResponse, GraphResponse, PalaceResponse } from "./types";

const API_BASE =
  (process.env.NEXT_PUBLIC_API_BASE ?? "http://localhost:8081").replace(/\/$/, "");

// POST /v1/charts — create / retrieve chart by birth data
export async function createChart(input: BirthInput): Promise<ChartResponse> {
  const res = await fetch(`${API_BASE}/v1/charts`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  });
  if (!res.ok) throw new Error(`createChart: ${res.status} ${res.statusText}`);
  return res.json();
}

// GET /v1/charts/{id}/view?year=YYYY[&month=MM]
export async function getView(
  id: string,
  year: number,
  month?: number,
): Promise<ChartResponse> {
  const params = new URLSearchParams({ year: String(year) });
  if (month) params.set("month", String(month));
  const res = await fetch(`${API_BASE}/v1/charts/${id}/view?${params}`);
  if (!res.ok) throw new Error(`getView: ${res.status} ${res.statusText}`);
  return res.json();
}

// GET /v1/charts/{id}/graph
export async function getGraph(id: string): Promise<GraphResponse> {
  const res = await fetch(`${API_BASE}/v1/charts/${id}/graph`);
  if (!res.ok) throw new Error(`getGraph: ${res.status} ${res.statusText}`);
  return res.json();
}

// GET /v1/charts/{id}/palace/{role_id}
export async function getPalace(
  id: string,
  roleId: number,
): Promise<PalaceResponse> {
  const res = await fetch(`${API_BASE}/v1/charts/${id}/palace/${roleId}`);
  if (!res.ok) throw new Error(`getPalace: ${res.status} ${res.statusText}`);
  return res.json();
}

// GET /v1/charts/{id}/analyze?scope=...&entity=...&year=YYYY  → SSE stream
// Returns an EventSource. Caller is responsible for closing it.
export function openAnalyzeStream(
  id: string,
  scope: string,
  entity: string,
  year: number,
): EventSource {
  const params = new URLSearchParams({ scope, entity, year: String(year) });
  return new EventSource(`${API_BASE}/v1/charts/${id}/analyze?${params}`);
}
