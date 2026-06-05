import type { AnalysisResponse, BirthInput, ChartResponse, GraphResponse, PalaceResponse } from "./types";

const API_BASE =
  (process.env.NEXT_PUBLIC_API_BASE ?? "/api/backend").replace(/\/$/, "");

const JSON_HEADERS = {
  "Content-Type": "application/json",
  "Cache-Control": "no-cache",
  Pragma: "no-cache",
};

async function readJSON<T>(res: Response, label: string): Promise<T> {
  if (res.ok) return res.json() as Promise<T>;

  let message = `${label}: ${res.status} ${res.statusText}`;
  try {
    const body = (await res.json()) as { error?: { message?: string } };
    if (body.error?.message) message = `${label}: ${body.error.message}`;
  } catch {
    // Keep the status-based message when the backend did not return JSON.
  }
  throw new Error(message);
}

// POST /v1/charts — create / retrieve chart by birth data
export async function createChart(input: BirthInput): Promise<ChartResponse> {
  const res = await fetch(`${API_BASE}/v1/charts`, {
    method: "POST",
    headers: JSON_HEADERS,
    cache: "no-store",
    body: JSON.stringify(input),
  });
  return readJSON<ChartResponse>(res, "createChart");
}

// GET /v1/charts/{id}/view?year=YYYY[&month=MM]
export async function getView(
  id: string,
  year: number,
  month?: number,
): Promise<ChartResponse> {
  const params = new URLSearchParams({ year: String(year) });
  if (month) params.set("month", String(month));
  const res = await fetch(`${API_BASE}/v1/charts/${id}/view?${params}`, {
    headers: JSON_HEADERS,
    cache: "no-store",
  });
  return readJSON<ChartResponse>(res, "getView");
}

// GET /v1/charts/{id}/graph
export async function getGraph(
  id: string,
  year: number,
  month?: number,
): Promise<GraphResponse> {
  const params = new URLSearchParams({ year: String(year) });
  if (month) params.set("month", String(month));
  const res = await fetch(`${API_BASE}/v1/charts/${id}/graph?${params}`, {
    headers: JSON_HEADERS,
    cache: "no-store",
  });
  return readJSON<GraphResponse>(res, "getGraph");
}

// GET /v1/charts/{id}/palace/{role_id}
export async function getPalace(
  id: string,
  roleId: number,
  year?: number,
  month?: number,
): Promise<PalaceResponse> {
  const params = new URLSearchParams();
  if (year) params.set("year", String(year));
  if (month) params.set("month", String(month));
  const suffix = params.size > 0 ? `?${params}` : "";
  const res = await fetch(`${API_BASE}/v1/charts/${id}/palace/${roleId}${suffix}`, {
    headers: JSON_HEADERS,
    cache: "no-store",
  });
  return readJSON<PalaceResponse>(res, "getPalace");
}

// GET /v1/charts/{id}/analysis?scope=...&entity=...&year=YYYY[&month=MM]
export async function getAnalysis(
  id: string,
  scope: string,
  entity?: string,
  year?: number,
  month?: number,
): Promise<AnalysisResponse> {
  const params = new URLSearchParams({ scope });
  if (entity) params.set("entity", entity);
  if (year) params.set("year", String(year));
  if (month) params.set("month", String(month));
  const res = await fetch(`${API_BASE}/v1/charts/${id}/analysis?${params}`, {
    headers: JSON_HEADERS,
    cache: "no-store",
  });
  return readJSON<AnalysisResponse>(res, "getAnalysis");
}

// GET /v1/charts/{id}/analyze?scope=...&entity=...&year=YYYY  → SSE stream
// Returns an EventSource. Caller is responsible for closing it.
export function openAnalyzeStream(
  id: string,
  scope: string,
  entity: string,
  year?: number,
  month?: number,
  question?: string,
  topic?: string,
): EventSource {
  const params = new URLSearchParams({
    scope,
    entity,
    _: String(Date.now()),
  });
  if (year) params.set("year", String(year));
  if (month) params.set("month", String(month));
  if (question?.trim()) params.set("question", question.trim());
  if (topic?.trim()) params.set("topic", topic.trim());
  return new EventSource(`${API_BASE}/v1/charts/${id}/analyze?${params}`);
}
