import type { AnalysisConversationResponse, AnalysisConversationsResponse, AnalysisMessageResponse, AnalysisMessagesResponse, AnalysisResponse, AnalysisRunResponse, BirthInput, ChartResponse, CreateAnalysisConversationInput, CreateAnalysisMessageInput, CreateAnalysisRunInput, GraphResponse, PalaceResponse } from "./types";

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

// POST /v1/charts/{id}/analysis-runs — create/reuse a durable agent run.
export async function createAnalysisRun(
  id: string,
  input: CreateAnalysisRunInput,
): Promise<AnalysisRunResponse> {
  const res = await fetch(`${API_BASE}/v1/charts/${id}/analysis-runs`, {
    method: "POST",
    headers: JSON_HEADERS,
    cache: "no-store",
    body: JSON.stringify(input),
  });
  return readJSON<AnalysisRunResponse>(res, "createAnalysisRun");
}

// GET /v1/analysis-conversations — list user-scoped durable chat threads for a chart.
export async function getAnalysisConversations(
  id: string,
  limit = 50,
): Promise<AnalysisConversationsResponse> {
  const params = new URLSearchParams({ chart_id: id, limit: String(limit) });
  const res = await fetch(`${API_BASE}/v1/analysis-conversations?${params}`, {
    headers: JSON_HEADERS,
    cache: "no-store",
  });
  return readJSON<AnalysisConversationsResponse>(res, "getAnalysisConversations");
}

// POST /v1/charts/{id}/analysis-conversations — create a durable chat thread.
export async function createAnalysisConversation(
  id: string,
  input: CreateAnalysisConversationInput,
): Promise<AnalysisConversationResponse> {
  const res = await fetch(`${API_BASE}/v1/charts/${id}/analysis-conversations`, {
    method: "POST",
    headers: JSON_HEADERS,
    cache: "no-store",
    body: JSON.stringify(input),
  });
  return readJSON<AnalysisConversationResponse>(res, "createAnalysisConversation");
}

// GET /v1/analysis-conversations/{id}/messages — list durable turns.
export async function getAnalysisMessages(
  conversationId: string,
  limit = 200,
): Promise<AnalysisMessagesResponse> {
  const params = new URLSearchParams({ limit: String(limit) });
  const res = await fetch(`${API_BASE}/v1/analysis-conversations/${conversationId}/messages?${params}`, {
    headers: JSON_HEADERS,
    cache: "no-store",
  });
  return readJSON<AnalysisMessagesResponse>(res, "getAnalysisMessages");
}

// POST /v1/analysis-conversations/{id}/messages — append a durable turn.
export async function createAnalysisMessage(
  conversationId: string,
  input: CreateAnalysisMessageInput,
): Promise<AnalysisMessageResponse> {
  const res = await fetch(`${API_BASE}/v1/analysis-conversations/${conversationId}/messages`, {
    method: "POST",
    headers: JSON_HEADERS,
    cache: "no-store",
    body: JSON.stringify(input),
  });
  return readJSON<AnalysisMessageResponse>(res, "createAnalysisMessage");
}

// GET /v1/analysis-runs/{run_id} — fetch durable run status.
export async function getAnalysisRun(runId: string): Promise<AnalysisRunResponse> {
  const res = await fetch(`${API_BASE}/v1/analysis-runs/${runId}`, {
    headers: JSON_HEADERS,
    cache: "no-store",
  });
  return readJSON<AnalysisRunResponse>(res, "getAnalysisRun");
}

// GET /v1/analysis-runs/{run_id}/stream?after=N — replay/tail durable SSE.
export function openAnalysisRunStream(runId: string, afterSeq = 0): EventSource {
  const params = new URLSearchParams({ _: String(Date.now()) });
  if (afterSeq > 0) params.set("after", String(afterSeq));
  return new EventSource(`${API_BASE}/v1/analysis-runs/${runId}/stream?${params}`);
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
