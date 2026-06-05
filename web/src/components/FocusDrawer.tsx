"use client";

import { useCallback, useDeferredValue, useEffect, useRef, useState, type RefObject } from "react";
import ReactMarkdown from "react-markdown";
import remarkGfm from "remark-gfm";
import { createAnalysisRun, getAnalysis, getAnalysisRun, openAnalysisRunStream } from "@/lib/api";
import { useGraph } from "@/lib/hooks";
import { transformClass, transformShortLabel } from "@/lib/elements";
import type { AnalysisEvent, AnalysisRunStatus, AnalysisSectionDTO, BoardDTO, CellDTO, CreateAnalysisRunInput, GraphEdgeDTO, GraphNodeDTO, PhiHoaDTO, StarDTO } from "@/lib/types";

export interface SelectedStarContext {
  star: StarDTO;
  cell: CellDTO;
}

interface FocusDrawerProps {
  cell: CellDTO | null;
  board: BoardDTO | null;
  selectedStar: SelectedStarContext | null;
  chartId: string | null;
  viewYear: number;
  viewMonth: number;
  onRefClick?: (roleName: string) => void;
  onRecoverChart?: () => Promise<string>;
}

interface AnalysisSection {
  title: string;
  markdown: string;
}

type AnalysisTarget = "chart" | "palace" | "pattern" | "phi_hoa";
type WorkspaceTab = "current" | "history";

interface MemoryProgress {
  reused: number;
  updated: number;
  error: number;
}

type AgentThreadStatus = "running" | "done" | "error" | "saved" | "interrupted";

interface AgentThread {
  id: string;
  runId?: string;
  lastSeq?: number;
  title: string;
  subtitle: string;
  target: AnalysisTarget;
  pattern: GraphNodeDTO | null;
  focusCell: CellDTO | null;
  sections: AnalysisSection[];
  progressSteps: string[];
  memoryProgress: MemoryProgress;
  progressOpen: boolean;
  status: AgentThreadStatus;
  source: "live" | "history";
  entityAddr: string;
  updatedAt: string;
}

interface CreateThreadInput {
  runId?: string;
  lastSeq?: number;
  title: string;
  subtitle: string;
  target: AnalysisTarget;
  pattern?: GraphNodeDTO | null;
  focusCell?: CellDTO | null;
  sections?: AnalysisSection[];
  status?: AgentThreadStatus;
  source?: "live" | "history";
  entityAddr: string;
}

interface StoredAgentWorkspace {
  version: 1;
  chartId: string;
  activeThreadID: string | null;
  activeTab: WorkspaceTab;
  workspaceOpen: boolean;
  askInput: string;
  threads: AgentThread[];
}

const AGENT_WORKSPACE_STORAGE_PREFIX = "tuvi.agent.workspace";
const MAX_STORED_AGENT_THREADS = 12;
const STREAM_DELTA_FLUSH_MS = 80;
const INTERRUPTED_STEP = "Phiên live bị ngắt do refresh. Nếu agent đã kịp lưu kết quả, tab này sẽ tự đồng bộ từ lịch sử.";
const RECONNECT_STEP = "Đang nối lại phiên agent đã lưu sau refresh.";

type Sequenced<T> = T & { seq?: number };

interface StreamDeltaBuffer {
  text: string;
  seq: number;
  timer: number | null;
}

function workspaceStorageKey(chartId: string): string {
  return `${AGENT_WORKSPACE_STORAGE_PREFIX}:${chartId}`;
}

function readStoredWorkspace(chartId: string): StoredAgentWorkspace | null {
  if (typeof window === "undefined") return null;
  try {
    const raw = window.localStorage.getItem(workspaceStorageKey(chartId));
    if (!raw) return null;
    const parsed = JSON.parse(raw) as Partial<StoredAgentWorkspace>;
    if (parsed.version !== 1 || parsed.chartId !== chartId || !Array.isArray(parsed.threads)) return null;
    const threads = parsed.threads
      .filter(isStoredAgentThread)
      .slice(0, MAX_STORED_AGENT_THREADS)
      .map((thread) => {
        if ((thread.status === "running" || thread.status === "interrupted") && thread.runId) return reconnectingThread(thread);
        return thread.status === "running" ? interruptedThread(thread) : thread;
      });
    const activeThreadID = threads.some((thread) => thread.id === parsed.activeThreadID)
      ? parsed.activeThreadID ?? null
      : threads[0]?.id ?? null;
    return {
      version: 1,
      chartId,
      activeThreadID,
      activeTab: parsed.activeTab === "history" ? "history" : "current",
      workspaceOpen: Boolean(parsed.workspaceOpen && threads.length > 0),
      askInput: typeof parsed.askInput === "string" ? parsed.askInput : "",
      threads,
    };
  } catch {
    return null;
  }
}

function writeStoredWorkspace(chartId: string, payload: Omit<StoredAgentWorkspace, "version" | "chartId">): void {
  if (typeof window === "undefined" || chartId === "sample") return;
  try {
    const threads = payload.threads.slice(0, MAX_STORED_AGENT_THREADS);
    if (threads.length === 0 && !payload.workspaceOpen && !payload.askInput.trim()) {
      window.localStorage.removeItem(workspaceStorageKey(chartId));
      return;
    }
    const data: StoredAgentWorkspace = {
      version: 1,
      chartId,
      ...payload,
      threads,
    };
    window.localStorage.setItem(workspaceStorageKey(chartId), JSON.stringify(data));
  } catch {
    // Storage is a convenience cache; ignore quota/private-mode failures.
  }
}

function isStoredAgentThread(value: unknown): value is AgentThread {
  if (!value || typeof value !== "object") return false;
  const thread = value as Partial<AgentThread>;
  return typeof thread.id === "string"
    && typeof thread.title === "string"
    && typeof thread.subtitle === "string"
    && typeof thread.entityAddr === "string"
    && (thread.runId === undefined || typeof thread.runId === "string")
    && (thread.lastSeq === undefined || typeof thread.lastSeq === "number")
    && Array.isArray(thread.sections)
    && Array.isArray(thread.progressSteps)
    && (thread.target === "chart" || thread.target === "palace" || thread.target === "pattern" || thread.target === "phi_hoa")
    && (thread.status === "running" || thread.status === "done" || thread.status === "error" || thread.status === "saved" || thread.status === "interrupted")
    && (thread.source === "live" || thread.source === "history");
}

function interruptedThread(thread: AgentThread): AgentThread {
  const progressSteps = thread.progressSteps.includes(INTERRUPTED_STEP)
    ? thread.progressSteps
    : [...thread.progressSteps, INTERRUPTED_STEP].slice(-80);
  return {
    ...thread,
    status: "interrupted",
    progressSteps,
    progressOpen: true,
    updatedAt: new Date().toISOString(),
  };
}

function reconnectingThread(thread: AgentThread): AgentThread {
  const progressSteps = thread.progressSteps.includes(RECONNECT_STEP)
    ? thread.progressSteps
    : [...thread.progressSteps, RECONNECT_STEP].slice(-80);
  return {
    ...thread,
    status: "running",
    progressSteps,
    progressOpen: true,
    updatedAt: new Date().toISOString(),
  };
}

export function FocusDrawer({ cell, board, selectedStar, chartId, viewYear, viewMonth, onRefClick, onRecoverChart }: FocusDrawerProps) {
  const [threads, setThreads] = useState<AgentThread[]>([]);
  const [activeThreadID, setActiveThreadID] = useState<string | null>(null);
  const [activeTab, setActiveTab] = useState<WorkspaceTab>("current");
  const [workspaceOpen, setWorkspaceOpen] = useState(false);
  const [historySections, setHistorySections] = useState<AnalysisSectionDTO[]>([]);
  const [historyLoading, setHistoryLoading] = useState(false);
  const [historyError, setHistoryError] = useState<string | null>(null);
  const [streamThreadID, setStreamThreadID] = useState<string | null>(null);
  const esRef = useRef<EventSource | null>(null);
  const streamThreadRef = useRef<string | null>(null);
  const threadSeqRef = useRef(0);
  const [askInput, setAskInput] = useState("");
  const bodyRef = useRef<HTMLDivElement>(null);
  const articleRef = useRef<HTMLDivElement>(null);
  const autoFollowArticleRef = useRef(true);
  const workspaceHydratedRef = useRef<string | null>(null);
  const deltaBuffersRef = useRef<Map<string, StreamDeltaBuffer>>(new Map());

  // Restore analysis workspace only when the chart changes. Navigating
  // palaces/stars should not wipe the current agent conversation.
  useEffect(() => {
    const es = esRef.current;
    if (es) { es.close(); esRef.current = null; }
    for (const entry of deltaBuffersRef.current.values()) {
      if (entry.timer !== null) window.clearTimeout(entry.timer);
    }
    deltaBuffersRef.current.clear();
    workspaceHydratedRef.current = null;
    const id = setTimeout(() => {
      const restored = chartId && chartId !== "sample" ? readStoredWorkspace(chartId) : null;
      setThreads(restored?.threads ?? []);
      setActiveThreadID(restored?.activeThreadID ?? null);
      setActiveTab(restored?.activeTab ?? "current");
      setWorkspaceOpen(restored?.workspaceOpen ?? false);
      setAskInput(restored?.askInput ?? "");
      setStreamThreadID(null);
      streamThreadRef.current = null;
      workspaceHydratedRef.current = chartId ?? "__none";
    }, 0);
    return () => clearTimeout(id);
  }, [chartId]);

  useEffect(() => {
    if (!chartId || chartId === "sample" || workspaceHydratedRef.current !== chartId) return;
    const id = setTimeout(() => {
      writeStoredWorkspace(chartId, {
        activeThreadID,
        activeTab,
        workspaceOpen,
        askInput,
        threads,
      });
    }, 0);
    return () => clearTimeout(id);
  }, [chartId, threads, activeThreadID, activeTab, workspaceOpen, askInput]);

  const activeCell = selectedStar?.cell ?? cell;
  const activeThread = threads.find((thread) => thread.id === activeThreadID) ?? null;
  const isAnalyzing = threads.some((thread) => thread.status === "running");
  const agentBusy = isAnalyzing || streamThreadID !== null;
  const graphQuery = useGraph(chartId, viewYear, viewMonth > 0 ? viewMonth : undefined);
  const hasPersistedChartSummary = chartId === "sample" || (!!chartId && historySections.some(isPersistedChartSummary));
  const summaryGateMessage = historyLoading
    ? "Đang kiểm tra tổng luận đã lưu…"
    : "Cần chạy và lưu “Luận giải toàn lá số” trước.";
  const detailAnalysisDisabled = agentBusy || !hasPersistedChartSummary;
  const detailAnalysisDisabledReason = agentBusy ? "Agent đang chạy" : summaryGateMessage;
  const askDisabled = agentBusy || !hasPersistedChartSummary;

  const refreshHistory = useCallback(async () => {
    if (!chartId || chartId === "sample") {
      setHistorySections([]);
      setHistoryLoading(false);
      return;
    }
    setHistoryLoading(true);
    setHistoryError(null);
    try {
      const res = await getAnalysis(chartId, "history.reading");
      setHistorySections([...res.sections].sort((a, b) => Date.parse(b.updated_at) - Date.parse(a.updated_at)));
    } catch (err) {
      const message = err instanceof Error ? err.message : "Không tải được lịch sử luận giải.";
      if (isRecoverableChartError(message) && onRecoverChart) {
        try {
          const recoveredID = await onRecoverChart();
          const res = await getAnalysis(recoveredID, "history.reading");
          setHistorySections([...res.sections].sort((a, b) => Date.parse(b.updated_at) - Date.parse(a.updated_at)));
          setHistoryError(null);
          return;
        } catch (recoverErr) {
          setHistoryError(recoverErr instanceof Error ? recoverErr.message : "Không khôi phục được lá số.");
          return;
        }
      }
      setHistoryError(message);
    } finally {
      setHistoryLoading(false);
    }
  }, [chartId, onRecoverChart]);

  useEffect(() => {
    const id = setTimeout(() => {
      setHistorySections([]);
      setHistoryError(null);
    }, 0);
    return () => clearTimeout(id);
  }, [chartId, viewYear, viewMonth]);

  useEffect(() => {
    const id = setTimeout(() => { void refreshHistory(); }, 0);
    return () => clearTimeout(id);
  }, [refreshHistory]);

  useEffect(() => {
    if (historySections.length === 0) return;
    const latestByEntity = new Map<string, AnalysisSectionDTO>();
    for (const section of historySections) {
      if (!latestByEntity.has(section.entity_addr)) latestByEntity.set(section.entity_addr, section);
    }
    const id = setTimeout(() => {
      setThreads((prev) => prev.map((thread) => {
        if (thread.status !== "interrupted") return thread;
        const section = latestByEntity.get(thread.entityAddr);
        if (!section) return thread;
        return {
          ...thread,
          title: section.title || thread.title,
          subtitle: historyMeta(section),
          sections: [{ title: section.title || thread.title, markdown: section.markdown }],
          progressSteps: [...thread.progressSteps, "Đã đồng bộ với bản luận giải đã lưu sau refresh."].slice(-80),
          progressOpen: false,
          status: "saved",
          source: "history",
          updatedAt: section.updated_at,
        };
      }));
    }, 0);
    return () => clearTimeout(id);
  }, [historySections]);

  const createThread = useCallback((input: CreateThreadInput) => {
    const id = `${input.source ?? "live"}:${Date.now()}:${threadSeqRef.current += 1}`;
    const status = input.status ?? "running";
    if (status === "running") autoFollowArticleRef.current = true;
    const thread: AgentThread = {
      id,
      runId: input.runId,
      lastSeq: input.lastSeq,
      title: input.title,
      subtitle: input.subtitle,
      target: input.target,
      pattern: input.pattern ?? null,
      focusCell: input.focusCell ?? null,
      sections: input.sections ?? [{ title: input.title, markdown: "" }],
      progressSteps: status === "running" ? ["Đang mở phiên phân tích live…"] : [],
      memoryProgress: { reused: 0, updated: 0, error: 0 },
      progressOpen: false,
      status,
      source: input.source ?? "live",
      entityAddr: input.entityAddr,
      updatedAt: new Date().toISOString(),
    };
    setThreads((prev) => [thread, ...prev]);
    setActiveThreadID(id);
    setActiveTab("current");
    setWorkspaceOpen(true);
    return id;
  }, []);

  const updateThread = useCallback((threadID: string, updater: (thread: AgentThread) => AgentThread) => {
    setThreads((prev) => prev.map((thread) => (
      thread.id === threadID ? { ...updater(thread), updatedAt: new Date().toISOString() } : thread
    )));
  }, []);

  const appendProgress = useCallback((threadID: string, step: string) => {
    const clean = step.trim();
    if (!clean) return;
    updateThread(threadID, (thread) => {
      if (thread.progressSteps[thread.progressSteps.length - 1] === clean) return thread;
      return { ...thread, progressSteps: [...thread.progressSteps, clean].slice(-80) };
    });
  }, [updateThread]);

  const recordEventSeq = useCallback((threadID: string, event: MessageEvent, data?: { seq?: number }) => {
    const seq = sequenceFromEvent(event, data);
    if (seq <= 0) return;
    updateThread(threadID, (thread) => ({
      ...thread,
      lastSeq: Math.max(thread.lastSeq ?? 0, seq),
    }));
  }, [updateThread]);

  const clearLiveStream = useCallback((threadID: string, es?: EventSource) => {
    if (es) es.close();
    if (streamThreadRef.current === threadID) streamThreadRef.current = null;
    setStreamThreadID((current) => (current === threadID ? null : current));
    if (esRef.current === es) esRef.current = null;
  }, []);

  const applyRunStatus = useCallback((threadID: string, runID: string, status: AnalysisRunStatus, error?: string, es?: EventSource) => {
    if (status === "queued" || status === "running") return;
    clearLiveStream(threadID, es);
    if (status === "done") {
      updateThread(threadID, (thread) => ({ ...thread, status: "done" }));
      void refreshHistory();
      return;
    }
    const message = error?.trim() || `Phiên agent đã dừng: ${status}`;
    appendProgress(threadID, message);
    updateThread(threadID, (thread) => ({
      ...thread,
      status: status === "interrupted" ? "interrupted" : "error",
      progressOpen: true,
      runId: runID,
    }));
  }, [appendProgress, clearLiveStream, refreshHistory, updateThread]);

  const checkRunAfterStreamError = useCallback(async (threadID: string, runID: string, es: EventSource) => {
    try {
      const res = await getAnalysisRun(runID);
      applyRunStatus(threadID, runID, res.run.status, res.run.error, es);
    } catch (err) {
      appendProgress(threadID, err instanceof Error ? err.message : "Không kiểm tra được trạng thái phiên agent.");
      updateThread(threadID, (thread) => ({ ...thread, status: "interrupted", progressOpen: true }));
      clearLiveStream(threadID, es);
    }
  }, [appendProgress, applyRunStatus, clearLiveStream, updateThread]);

  const handleArticleScroll = useCallback(() => {
    const article = articleRef.current;
    if (!article) return;
    autoFollowArticleRef.current = article.scrollHeight - article.scrollTop - article.clientHeight < 96;
  }, []);

  const scrollArticleToBottom = useCallback(() => {
    if (!autoFollowArticleRef.current) return;
    requestAnimationFrame(() => {
      const article = articleRef.current;
      if (!article || !autoFollowArticleRef.current) return;
      article.scrollTo({ top: article.scrollHeight, behavior: "auto" });
    });
  }, []);

  const flushStreamDelta = useCallback((threadID: string) => {
    const entry = deltaBuffersRef.current.get(threadID);
    if (!entry) return;
    if (entry.timer !== null) window.clearTimeout(entry.timer);
    deltaBuffersRef.current.delete(threadID);
    if (!entry.text && entry.seq <= 0) return;
    updateThread(threadID, (thread) => {
      const sections = thread.sections.length === 0 ? [{ title: "", markdown: "" }] : thread.sections;
      const last = sections[sections.length - 1];
      return {
        ...thread,
        lastSeq: Math.max(thread.lastSeq ?? 0, entry.seq),
        sections: entry.text
          ? [...sections.slice(0, -1), { ...last, markdown: last.markdown + entry.text }]
          : sections,
      };
    });
    if (entry.text) scrollArticleToBottom();
  }, [scrollArticleToBottom, updateThread]);

  const queueStreamDelta = useCallback((threadID: string, text: string, seq: number) => {
    if (!text && seq <= 0) return;
    const existing = deltaBuffersRef.current.get(threadID);
    const entry = existing ?? { text: "", seq: 0, timer: null };
    entry.text += text;
    entry.seq = Math.max(entry.seq, seq);
    if (entry.timer === null) {
      entry.timer = window.setTimeout(() => flushStreamDelta(threadID), STREAM_DELTA_FLUSH_MS);
    }
    deltaBuffersRef.current.set(threadID, entry);
  }, [flushStreamDelta]);

  const attachStreamListeners = useCallback((es: EventSource, threadID: string, runID?: string) => {
    es.addEventListener("state", (e: MessageEvent) => {
      const data = parseSSE<Sequenced<NonNullable<AnalysisEvent["state"]>>>(e);
      recordEventSeq(threadID, e, data ?? undefined);
      if (data?.label) appendProgress(threadID, data.label);
    });

    es.addEventListener("thinking", (e: MessageEvent) => {
      const data = parseSSE<Sequenced<{ text?: string }>>(e);
      recordEventSeq(threadID, e, data ?? undefined);
      // Raw model reasoning is intentionally not rendered. Keep only a safe
      // progress marker if a backend ever emits a thinking event.
      if (e.data) appendProgress(threadID, "Agent đang suy luận…");
    });

    es.addEventListener("tool_call", (e: MessageEvent) => {
      const data = parseSSE<Sequenced<NonNullable<AnalysisEvent["tool"]>>>(e);
      recordEventSeq(threadID, e, data ?? undefined);
      if (data?.name && data.state !== "pending") appendProgress(threadID, `Đang gọi ${toolLabel(data.name)}`);
    });

    es.addEventListener("tool_result", (e: MessageEvent) => {
      const data = parseSSE<Sequenced<NonNullable<AnalysisEvent["tool"]>>>(e);
      recordEventSeq(threadID, e, data ?? undefined);
      if (data?.name) appendProgress(threadID, `${data.state === "error" ? "Lỗi" : "Xong"} ${toolLabel(data.name)}`);
    });

    es.addEventListener("memory_update", (e: MessageEvent) => {
      const data = parseSSE<Sequenced<NonNullable<AnalysisEvent["memory_update"]>>>(e);
      recordEventSeq(threadID, e, data ?? undefined);
      if (!data?.scope) return;
      updateThread(threadID, (thread) => ({
        ...thread,
        memoryProgress: {
          reused: thread.memoryProgress.reused + (data.status === "reused" ? 1 : 0),
          updated: thread.memoryProgress.updated + (data.status === "updated" ? 1 : 0),
          error: thread.memoryProgress.error + (data.status === "error" ? 1 : 0),
        },
      }));
      if (data.scope.startsWith("baseline.")) appendProgress(threadID, `Đã nạp ${scopeLabel(data.scope)}`);
    });

    es.addEventListener("validation", (e: MessageEvent) => {
      const data = parseSSE<Sequenced<NonNullable<AnalysisEvent["validation"]>>>(e);
      recordEventSeq(threadID, e, data ?? undefined);
      if (data?.status) appendProgress(threadID, `Kiểm chứng: ${data.status}`);
    });

    es.addEventListener("section", (e: MessageEvent) => {
      const data = parseSSE<Sequenced<AnalysisSection>>(e);
      flushStreamDelta(threadID);
      recordEventSeq(threadID, e, data ?? undefined);
      if (!data) return;
      updateThread(threadID, (thread) => ({ ...thread, sections: [...thread.sections, data] }));
      scrollArticleToBottom();
    });

    es.addEventListener("delta", (e: MessageEvent) => {
      const data = parseSSE<Sequenced<{ text?: string }>>(e);
      queueStreamDelta(threadID, data?.text ?? "", sequenceFromEvent(e, data ?? undefined));
    });

    es.addEventListener("done", (e: MessageEvent) => {
      const data = parseSSE<Sequenced<{ ok?: boolean; cached?: boolean }>>(e);
      flushStreamDelta(threadID);
      recordEventSeq(threadID, e, data ?? undefined);
      updateThread(threadID, (thread) => ({ ...thread, status: "done" }));
      clearLiveStream(threadID, es);
      void refreshHistory();
    });

    es.addEventListener("error", (event: Event) => {
      const e = event as MessageEvent;
      if (typeof e.data !== "string" || e.data === "") {
        if (runID) void checkRunAfterStreamError(threadID, runID, es);
        return;
      }
      const data = parseSSE<Sequenced<{ error?: string; text?: string }>>(e);
      flushStreamDelta(threadID);
      recordEventSeq(threadID, e, data ?? undefined);
      const message = data?.error ?? data?.text ?? "Analysis stream error";
      appendProgress(threadID, message);
      updateThread(threadID, (thread) => ({ ...thread, status: "error" }));
      clearLiveStream(threadID, es);
      if (isRecoverableChartError(message) && onRecoverChart) {
        void onRecoverChart()
          .then(() => appendProgress(threadID, "Đã khôi phục lá số. Bấm lại nút luận giải để chạy lại agent."))
          .catch(() => appendProgress(threadID, "Không khôi phục được lá số. Kiểm tra API hoặc refresh trang."));
      }
    });
  }, [appendProgress, checkRunAfterStreamError, clearLiveStream, flushStreamDelta, onRecoverChart, queueStreamDelta, recordEventSeq, refreshHistory, scrollArticleToBottom, updateThread]);

  const openRunStreamForThread = useCallback((threadID: string, runID: string, afterSeq = 0) => {
    esRef.current?.close();
    streamThreadRef.current = threadID;
    setStreamThreadID(threadID);
    updateThread(threadID, (thread) => ({
      ...thread,
      runId: runID,
      lastSeq: Math.max(thread.lastSeq ?? 0, afterSeq),
      status: "running",
    }));
    const es = openAnalysisRunStream(runID, afterSeq);
    esRef.current = es;
    attachStreamListeners(es, threadID, runID);
  }, [attachStreamListeners, updateThread]);

  const startDurableAnalysis = useCallback((threadID: string, input: CreateAnalysisRunInput) => {
    if (!chartId || chartId === "sample" || streamThreadRef.current) return;
    streamThreadRef.current = threadID;
    setStreamThreadID(threadID);
    appendProgress(threadID, "Đang tạo phiên agent bền vững…");
    void createAnalysisRun(chartId, input)
      .then((res) => {
        if (streamThreadRef.current !== threadID) return;
        appendProgress(threadID, res.run.status === "done" ? "Đang phát lại kết quả đã lưu…" : "Đã tạo phiên agent; đang mở stream…");
        openRunStreamForThread(threadID, res.run.id, 0);
      })
      .catch((err) => {
        if (streamThreadRef.current !== threadID) return;
        clearLiveStream(threadID);
        const message = err instanceof Error ? err.message : "Không tạo được phiên agent.";
        appendProgress(threadID, message);
        updateThread(threadID, (thread) => ({ ...thread, status: "error", progressOpen: true }));
      });
  }, [appendProgress, chartId, clearLiveStream, openRunStreamForThread, updateThread]);

  useEffect(() => {
    if (!chartId || chartId === "sample" || workspaceHydratedRef.current !== chartId || streamThreadRef.current) return;
    const reconnectable = threads.find((thread) => (thread.status === "running" || thread.status === "interrupted") && thread.runId);
    if (!reconnectable?.runId) return;
    const runID = reconnectable.runId;
    const id = setTimeout(() => {
      if (streamThreadRef.current) return;
      appendProgress(reconnectable.id, "Đang nối lại stream từ sự kiện đã lưu…");
      openRunStreamForThread(reconnectable.id, runID, reconnectable.lastSeq ?? 0);
    }, 0);
    return () => clearTimeout(id);
  }, [appendProgress, chartId, openRunStreamForThread, threads]);

  const startAnalysis = useCallback((target: AnalysisTarget) => {
    if (isAnalyzing || streamThreadRef.current) return;
    autoFollowArticleRef.current = true;
    const isPalace = target === "palace";
    const title = isPalace && activeCell ? `Luận giải cung ${activeCell.role}` : "Luận giải toàn lá số";
    const entity = isPalace && activeCell ? `palace:${roleSlug(activeCell.role_id)}` : "chart";
    const question = isPalace && activeCell
      ? `Luận giải cung ${activeCell.role} tổng quát theo nguyên cục. Không luận Đại vận, Tiểu hạn, Lưu niên hoặc lưu tinh nếu câu hỏi không nêu thời gian.`
      : "Luận giải toàn lá số tổng quát theo nguyên cục. Không gắn vào cung đang chọn và không luận Đại vận, Tiểu hạn, Lưu niên hoặc lưu tinh nếu câu hỏi không nêu thời gian.";
    const subtitle = isPalace && activeCell ? `${activeCell.role} · Nguyên cục` : "Toàn lá số · Nguyên cục";

    if (isPalace && !hasPersistedChartSummary) {
      createThread({
        title,
        subtitle,
        target,
        focusCell: activeCell ?? null,
        sections: [{ title, markdown: `*${summaryGateMessage}*` }],
        status: "done",
        source: "live",
        entityAddr: entity,
      });
      return;
    }

    if (!chartId || chartId === "sample" || (isPalace && !activeCell)) {
      // Stub for offline/sample mode
      const threadID = createThread({
        title,
        subtitle,
        target,
        focusCell: isPalace ? activeCell : null,
        entityAddr: entity,
      });
      updateThread(threadID, (thread) => ({
        ...thread,
        progressSteps: ["Đọc cấu trúc cung…", "Phân tích sao chủ…", "Soạn luận giải…"],
      }));
      setTimeout(() => {
        updateThread(threadID, (thread) => ({
          ...thread,
          status: "done",
          sections: [{
            title,
            markdown: isPalace
            ? `**${activeCell?.stars.filter((s) => s.class === "major" || s.order < 100).map((s) => s.name).join(", ") || "Vô chính diệu"}** tọa cung ${activeCell?.role}. Đây là chế độ xem mẫu — kết nối API để xem luận giải đầy đủ.`
            : "Đây là chế độ xem mẫu — kết nối API/OpenCode để xem luận giải toàn lá số trực tiếp.",
          }],
        }));
      }, 2000);
      return;
    }

    const threadID = createThread({
      title,
      subtitle,
      target,
      focusCell: isPalace ? activeCell : null,
      entityAddr: entity,
    });
    const topic = isPalace && activeCell ? topicForCell(activeCell, question) : "general";

    startDurableAnalysis(threadID, {
      scope: "reading",
      entity,
      question,
      topic,
    });
  }, [isAnalyzing, activeCell, hasPersistedChartSummary, chartId, createThread, updateThread, summaryGateMessage, startDurableAnalysis]);

  const startPatternAnalysis = useCallback((pattern: GraphNodeDTO) => {
    if (isAnalyzing || streamThreadRef.current) return;
    const title = `Luận giải cách cục ${pattern.pattern ?? pattern.label}`;
    const focusCell = activeCell ?? cellForPatternFocus(board, pattern);
    const focus = focusCell ? ` trong cung ${focusCell.role}` : "";
    const evidence = patternEvidence(pattern).join("; ");
    const patternIsTimed = isTimeLayerPattern(pattern);
    const analysisYear = patternIsTimed ? viewYear : undefined;
    const analysisMonth = analysisYear && viewMonth > 0 ? viewMonth : undefined;
    const subtitle = analysisSubtitle(focusCell ? focusCell.role : "Cách cục", analysisYear, analysisMonth);
    const context = [
      patternContext(pattern),
      focusCell ? palaceContext(focusCell, board) : "Cung trọng tâm: chưa xác định được từ FE; dùng pattern_focus/evidence từ graph.",
      focusCell ? relatedPatternsContext(graphQuery.data?.graph.nodes ?? [], graphQuery.data?.graph.edges ?? [], focusCell, pattern.id) : "",
    ].filter(Boolean).join("\n");
    const question = patternIsTimed
      ? `Luận giải cách cục ${pattern.pattern ?? pattern.label}${focus} được kích hoạt trong năm ${viewYear}. Đây là yêu cầu phân tích cách cục lưu/thời gian, không phải tổng luận dài. Hãy dùng bối cảnh deterministic cụ thể bên dưới, giải thích điều kiện lập cách/phá cách, cung trọng tâm, sao/cung liên quan, Tứ Hóa nếu có liên hệ, lưu tinh/lưu cách năm ${viewYear}, và kết luận thực tế.\n\nBối cảnh deterministic từ giao diện:\n${context}\n\nBằng chứng rút gọn: ${evidence || "chưa có evidence rút gọn trên FE"}.`
      : `Luận giải cách cục ${pattern.pattern ?? pattern.label}${focus} theo nguyên cục. Đây là yêu cầu phân tích cách cục gốc, không phải tổng luận dài. Hãy dùng bối cảnh deterministic cụ thể bên dưới, giải thích điều kiện lập cách/phá cách, cung trọng tâm, sao/cung liên quan, Tứ Hóa nguyên cục nếu có liên hệ, và kết luận thực tế. Không luận Đại vận, Tiểu hạn, Lưu niên hoặc lưu tinh nếu bằng chứng/câu hỏi không nêu thời gian.\n\nBối cảnh deterministic từ giao diện:\n${context}\n\nBằng chứng rút gọn: ${evidence || "chưa có evidence rút gọn trên FE"}.`;

    if (!hasPersistedChartSummary) {
      createThread({
        title,
        subtitle,
        target: "pattern",
        pattern,
        focusCell: focusCell ?? null,
        sections: [{ title, markdown: `*${summaryGateMessage}*` }],
        status: "done",
        source: "live",
        entityAddr: `pattern:${patternEntityID(pattern)}`,
      });
      return;
    }

    if (!chartId || chartId === "sample") {
      createThread({
        title,
        subtitle,
        target: "pattern",
        pattern,
        focusCell: focusCell ?? null,
        sections: [{ title, markdown: "*(Luận giải agent cho cách cục cần API/OpenCode đang chạy.)*" }],
        status: "done",
        source: "live",
        entityAddr: `pattern:${patternEntityID(pattern)}`,
      });
      return;
    }

    esRef.current?.close();
    const threadID = createThread({
      title,
      subtitle,
      target: "pattern",
      pattern,
      focusCell: focusCell ?? null,
      entityAddr: `pattern:${patternEntityID(pattern)}`,
    });
    startDurableAnalysis(threadID, {
      scope: "reading",
      entity: `pattern:${patternEntityID(pattern)}`,
      time: analysisRunTime(analysisYear, analysisMonth),
      question,
      topic: "custom",
    });
  }, [isAnalyzing, activeCell, board, graphQuery.data?.graph.edges, graphQuery.data?.graph.nodes, viewYear, hasPersistedChartSummary, chartId, viewMonth, createThread, summaryGateMessage, startDurableAnalysis]);

  const startPhiHoaAnalysis = useCallback((flights: PhiHoaDTO[], sourceCell: CellDTO) => {
    if (isAnalyzing || streamThreadRef.current || flights.length === 0) return;
    const entity = `phi_hoa:${roleSlug(sourceCell.role_id)}`;
    const title = `Luận giải Phi Hóa cung ${sourceCell.role}`;
    const subtitle = `${flights.length} tuyến · Nguyên cục`;
    const focusCell = sourceCell;
    const evidence = flights.map(phiHoaEvidence).join("; ");
    const context = [
      palaceContext(sourceCell, board),
      phiHoaGroupContext(flights),
      relatedPatternsContext(graphQuery.data?.graph.nodes ?? [], graphQuery.data?.graph.edges ?? [], sourceCell),
    ].filter(Boolean).join("\n");
    const question = `Luận giải nhóm Phi Hóa nguyên cục xuất phát từ cung ${sourceCell.role} (${sourceCell.branch}, can ${sourceCell.stem}). Đây là yêu cầu phân tích nhóm Phi Hóa cung, không phải tổng luận dài. Hãy dùng đầy đủ thông tin cung bên dưới, phân tích ${flights.length} tuyến Phi Hóa xuất từ can cung này, cung nhập, sao nhận hóa, tam phương tứ chính liên quan, cách cục nguyên cục liên quan, điểm mạnh/yếu và khuyến nghị thực tế. Không luận Đại vận, Tiểu hạn, Lưu niên hoặc lưu tinh nếu câu hỏi không nêu thời gian.\n\nBối cảnh deterministic từ giao diện:\n${context}\n\nBằng chứng rút gọn: ${evidence}.`;

    if (!hasPersistedChartSummary) {
      createThread({
        title,
        subtitle,
        target: "phi_hoa",
        focusCell,
        sections: [{ title, markdown: `*${summaryGateMessage}*` }],
        status: "done",
        source: "live",
        entityAddr: entity,
      });
      return;
    }

    if (!chartId || chartId === "sample") {
      createThread({
        title,
        subtitle,
        target: "phi_hoa",
        focusCell,
        sections: [{ title, markdown: "*(Luận giải agent cho Phi Hóa cần API/OpenCode đang chạy.)*" }],
        status: "done",
        source: "live",
        entityAddr: entity,
      });
      return;
    }

    esRef.current?.close();
    const threadID = createThread({
      title,
      subtitle,
      target: "phi_hoa",
      focusCell,
      entityAddr: entity,
    });
    startDurableAnalysis(threadID, {
      scope: "reading",
      entity,
      question,
      topic: "custom",
    });
  }, [isAnalyzing, board, graphQuery.data?.graph.edges, graphQuery.data?.graph.nodes, hasPersistedChartSummary, chartId, createThread, summaryGateMessage, startDurableAnalysis]);

  const handleAsk = useCallback(() => {
    if (isAnalyzing || streamThreadRef.current || !hasPersistedChartSummary) return;
    const question = askInput.trim();
    if (!question) return;
    const target: AnalysisTarget = activeThread?.target ?? "chart";
    const entity = activeThread?.entityAddr ?? "chart";
    const focusCell = (target === "palace" || target === "phi_hoa" || target === "pattern") ? activeThread?.focusCell ?? null : null;
    const analysisYear = yearForQuestion(question, viewYear);
    const analysisMonth = analysisYear && viewMonth > 0 ? viewMonth : undefined;
    const subtitle = analysisSubtitle(focusCell ? focusCell.role : "Toàn lá số", analysisYear, analysisMonth);
    if (!chartId || chartId === "sample") {
      createThread({
        title: question,
        subtitle,
        target,
        focusCell,
        sections: [{ title: question, markdown: "*(Chức năng hỏi đáp cần API/OpenCode đang chạy.)*" }],
        status: "done",
        source: "live",
        entityAddr: entity,
      });
      setAskInput("");
      return;
    }

    const threadID = createThread({
      title: question,
      subtitle,
      target,
      focusCell,
      entityAddr: entity,
    });
    setAskInput("");

    const topic = topicForCell(focusCell, question);
    startDurableAnalysis(threadID, {
      scope: "reading",
      entity,
      time: analysisRunTime(analysisYear, analysisMonth),
      question,
      topic,
    });
  }, [isAnalyzing, hasPersistedChartSummary, askInput, chartId, activeThread, viewYear, viewMonth, createThread, startDurableAnalysis]);

  const openHistoryThread = useCallback((section: AnalysisSectionDTO) => {
    const id = historyThreadID(section);
    const target = targetFromEntity(section.entity_addr);
    const focusCell = target === "palace" || target === "phi_hoa" ? cellForEntity(board, section.entity_addr) : null;
    const title = section.title || "Luận giải đã lưu";
    const thread: AgentThread = {
      id,
      title,
      subtitle: historyMeta(section),
      target,
      pattern: null,
      focusCell,
      sections: [{ title, markdown: section.markdown }],
      progressSteps: [],
      memoryProgress: { reused: 0, updated: 0, error: 0 },
      progressOpen: false,
      status: "saved",
      source: "history",
      entityAddr: section.entity_addr,
      updatedAt: section.updated_at,
    };
    setThreads((prev) => [thread, ...prev.filter((item) => item.id !== id)]);
    setActiveThreadID(id);
    setActiveTab("current");
    setWorkspaceOpen(true);
  }, [board]);

  const closeThread = useCallback((threadID: string) => {
    if (streamThreadRef.current === threadID) {
      esRef.current?.close();
      esRef.current = null;
      streamThreadRef.current = null;
      setStreamThreadID(null);
    }
    const nextActive = threads.find((thread) => thread.id !== threadID)?.id ?? null;
    setThreads((prev) => prev.filter((thread) => thread.id !== threadID));
    setActiveThreadID((current) => (current === threadID ? nextActive : current));
  }, [threads]);

  const currentAnalysisTarget = activeThread?.target ?? (activeCell ? "palace" : "chart");
  const currentAnalysisCell = currentAnalysisTarget === "chart"
    ? null
    : activeThread?.focusCell ?? activeCell;
  const agentWorkspace = workspaceOpen && (
    <AgentWorkspace
      activeTab={activeTab}
      activeThread={activeThread}
      activeThreadID={activeThreadID}
      articleRef={articleRef}
      askDisabled={askDisabled}
      askInput={askInput}
      board={board}
      graphEdges={graphQuery.data?.graph.edges ?? []}
      graphLoading={graphQuery.isLoading}
      graphNodes={graphQuery.data?.graph.nodes ?? []}
      hasPersistedChartSummary={hasPersistedChartSummary}
      historyError={historyError}
      historyLoading={historyLoading}
      historySections={historySections}
      onAsk={handleAsk}
      onClose={() => setWorkspaceOpen(false)}
      onCloseThread={closeThread}
      onArticleScroll={handleArticleScroll}
      onOpenHistory={openHistoryThread}
      onRefClick={onRefClick}
      onRefreshHistory={refreshHistory}
      onSelectThread={(threadID) => {
        setActiveThreadID(threadID);
        setActiveTab("current");
      }}
      onTabChange={setActiveTab}
      onToggleProgress={(threadID) => updateThread(threadID, (thread) => ({ ...thread, progressOpen: !thread.progressOpen }))}
      onUpdateAskInput={setAskInput}
      target={currentAnalysisTarget}
      targetCell={currentAnalysisCell}
      threads={threads}
      viewYear={viewYear}
    />
  );

  if (!activeCell) {
    return (
      <>
        <aside className="aside inspector">
          <div className="ahead">
            <div className="k">TỬ VI</div>
            <div className="r">Tử Vi <small>— chọn cung để xem</small></div>
          </div>
          <div className="body" ref={bodyRef}>
            <div className="quick-actions empty-actions">
              <button className="analyze analyze-primary" onClick={() => startAnalysis("chart")} disabled={agentBusy}>
                {agentBusy ? "⟳ Đang luận giải…" : "◎ Luận giải toàn lá số"}
              </button>
              <button className="analyze" type="button" onClick={() => setWorkspaceOpen(true)}>
                Mở Agent Workspace{historySections.length > 0 ? ` · ${historySections.length}` : ""}
              </button>
            </div>
            <div className="inspector-empty">
              <span>Inspector</span>
              <p>Chọn một cung hoặc một sao trên lá số để xem pattern, Phi Hóa và ngữ cảnh. Luận giải agent sẽ mở trong lớp riêng.</p>
            </div>
          </div>
        </aside>
        {agentWorkspace}
      </>
    );
  }

  const majorStars = activeCell.stars.filter((s) => s.class === "major" || s.order < 100);
  const allHoaStars = activeCell.stars.filter((s) => s.transforms?.length);

  return (
    <>
      <aside className="aside inspector">
        <div className="ahead">
          <div className="k">{selectedStar ? "SAO · PATTERN DAG" : `CUNG · ${activeCell.role.toUpperCase()}`}</div>
          <div className="r">
            {selectedStar ? selectedStar.star.name : activeCell.role}{" "}
            <small>
              — {activeCell.role} · {activeCell.branch} · {activeCell.stem} {activeCell.element}
            </small>
          </div>
        </div>

        <div className="body" ref={bodyRef}>
          <div id="palace-mode">
            <div className="quick-actions analysis-actions">
              <button className="analyze analyze-primary" onClick={() => startAnalysis("chart")} disabled={agentBusy}>
                {agentBusy ? "⟳ Đang luận giải…" : "◎ Luận giải toàn lá số"}
              </button>
              <button className="analyze" onClick={() => startAnalysis("palace")} disabled={detailAnalysisDisabled || !activeCell} title={detailAnalysisDisabled ? detailAnalysisDisabledReason : undefined}>
                {agentBusy ? "Đang chạy live agent" : hasPersistedChartSummary ? "✦ Luận giải cung đang chọn" : "Cần tổng luận đã lưu"}
              </button>
              <button className="analyze analyze-ghost" type="button" onClick={() => setWorkspaceOpen(true)}>
                Mở Workspace{threads.length > 0 ? ` · ${threads.length} tab` : ""}
              </button>
            </div>

            {selectedStar && (
            <StarPatternDag
              cell={selectedStar.cell}
              star={selectedStar.star}
              chartId={chartId}
              viewYear={viewYear}
              viewMonth={viewMonth}
              onAnalyzePattern={startPatternAnalysis}
              analysisDisabled={detailAnalysisDisabled}
              disabledReason={detailAnalysisDisabledReason}
            />
          )}
            {!selectedStar && (
            <PalacePatternPanel
              board={board}
              cell={activeCell}
              chartId={chartId}
              viewYear={viewYear}
              viewMonth={viewMonth}
              onAnalyzePattern={startPatternAnalysis}
              onAnalyzePhiHoa={startPhiHoaAnalysis}
              analysisDisabled={detailAnalysisDisabled}
              disabledReason={detailAnalysisDisabledReason}
            />
          )}

            <div className="tier1">
            <b>{majorStars.map((s) => s.name).join(", ") || "Vô chính diệu"}</b>{" "}
            tọa cung {activeCell.role}. Đại vận khởi {activeCell.major_age} tuổi · Tràng Sinh: {activeCell.life_stage}.
          </div>

            <div className="chips">
            {allHoaStars.map((s) =>
              s.transforms.map((t) => (
                <span
                  key={`${s.name}-${t}`}
                  className={`chip${transformClass(t) ? " hoa-" + transformClass(t) : ""}`}
                >
                  {s.name} ·{transformShortLabel(t)}
                </span>
              )),
            )}
          </div>
        </div>
      </div>
      </aside>
      {agentWorkspace}
    </>
  );
}

function AgentWorkspace({
  activeTab,
  activeThread,
  activeThreadID,
  articleRef,
  askDisabled,
  askInput,
  board,
  graphEdges,
  graphLoading,
  graphNodes,
  hasPersistedChartSummary,
  historyError,
  historyLoading,
  historySections,
  onAsk,
  onClose,
  onCloseThread,
  onArticleScroll,
  onOpenHistory,
  onRefClick,
  onRefreshHistory,
  onSelectThread,
  onTabChange,
  onToggleProgress,
  onUpdateAskInput,
  target,
  targetCell,
  threads,
  viewYear,
}: {
  activeTab: WorkspaceTab;
  activeThread: AgentThread | null;
  activeThreadID: string | null;
  articleRef: RefObject<HTMLDivElement | null>;
  askDisabled: boolean;
  askInput: string;
  board: BoardDTO | null;
  graphEdges: GraphEdgeDTO[];
  graphLoading: boolean;
  graphNodes: GraphNodeDTO[];
  hasPersistedChartSummary: boolean;
  historyError: string | null;
  historyLoading: boolean;
  historySections: AnalysisSectionDTO[];
  onAsk: () => void;
  onClose: () => void;
  onCloseThread: (threadID: string) => void;
  onArticleScroll: () => void;
  onOpenHistory: (section: AnalysisSectionDTO) => void;
  onRefClick?: (roleName: string) => void;
  onRefreshHistory: () => void | Promise<void>;
  onSelectThread: (threadID: string) => void;
  onTabChange: (tab: WorkspaceTab) => void;
  onToggleProgress: (threadID: string) => void;
  onUpdateAskInput: (value: string) => void;
  target: AnalysisTarget;
  targetCell: CellDTO | null;
  threads: AgentThread[];
  viewYear: number;
}) {
  const combinedMarkdown = activeThread?.sections
    .map((section) => section.markdown.trim() || section.title.trim())
    .filter(Boolean)
    .join("\n\n") ?? "";
  const deferredMarkdown = useDeferredValue(combinedMarkdown);
  const running = activeThread?.status === "running";
  const insightMarkdown = running ? deferredMarkdown : combinedMarkdown;
  const title = activeThread?.title ?? "Agent Workspace";
  const subtitle = activeThread?.subtitle ?? (targetCell ? `${targetCell.role} · Nguyên cục` : "Toàn lá số · Nguyên cục");

  return (
    <div className="agent-layer" role="dialog" aria-modal="true" aria-label="Agent Workspace">
      <button className="agent-backdrop" type="button" aria-label="Đóng Agent Workspace" onClick={onClose} />
      <section className="agent-window">
        <header className="agent-window-head">
          <div>
            <span>Agent Workspace</span>
            <h2>{title}</h2>
            <small>{subtitle}</small>
          </div>
          <div className="agent-window-actions">
            <button className={activeTab === "current" ? "on" : ""} type="button" onClick={() => onTabChange("current")}>Đang mở</button>
            <button className={activeTab === "history" ? "on" : ""} type="button" onClick={() => onTabChange("history")}>Lịch sử {historySections.length > 0 ? historySections.length : ""}</button>
            <button type="button" onClick={onClose}>Đóng</button>
          </div>
        </header>

        <div className="agent-window-grid">
          <aside className="agent-workspace-side">
            <div className="agent-side-block">
              <div className="agent-side-title">
                <span>Thread tabs</span>
                <b>{threads.length}</b>
              </div>
              <AgentThreadTabs threads={threads} activeThreadID={activeThreadID} onSelect={onSelectThread} onClose={onCloseThread} />
              {threads.length === 0 && <div className="agent-empty compact">Chưa có tab nào. Chạy tổng luận hoặc mở một mục trong lịch sử.</div>}
            </div>

            {activeThread && activeTab === "current" && (
              <AnalysisInsightGrid
                target={target}
                board={board}
                cell={targetCell}
                graphNodes={graphNodes}
                graphEdges={graphEdges}
                graphLoading={graphLoading}
                pattern={activeThread.pattern}
                markdown={insightMarkdown}
                year={viewYear}
              />
            )}
          </aside>

          <main className="agent-workspace-main">
            {activeTab === "history" ? (
              <HistoryPanel sections={historySections} loading={historyLoading} error={historyError} onRefresh={onRefreshHistory} onOpenSection={onOpenHistory} />
            ) : activeThread ? (
              <div className="agent-reading-shell">
                <div className="thread-headline agent-thread-headline">
                  <span>{activeThread.source === "history" ? "Tab lịch sử" : "Tab live agent"}</span>
                  <b>{activeThread.title}</b>
                  <small>{activeThread.subtitle}</small>
                </div>
                <AgentProgress
                  status={activeThread.status}
                  steps={activeThread.progressSteps}
                  memory={activeThread.memoryProgress}
                  open={activeThread.progressOpen}
                  onToggle={() => onToggleProgress(activeThread.id)}
                />
                <div className="agent-article" ref={articleRef} onScroll={onArticleScroll}>
                  {activeThread.sections.map((section, i) => (
                    <AgentMarkdown key={i} section={section} running={running} onRefClick={onRefClick} />
                  ))}
                </div>
              </div>
            ) : (
              <div className="agent-empty large">
                <span>Chưa có bài luận</span>
                <p>Chạy tổng luận, luận cung, luận cách cục hoặc mở lịch sử để xem bài trong workspace rộng.</p>
              </div>
            )}
          </main>
        </div>

        <form className="agent-ask" onSubmit={(event) => { event.preventDefault(); onAsk(); }}>
          <input
            placeholder={hasPersistedChartSummary ? "Hỏi tiếp về lá số, cung, vận hoặc cách cục…" : "Chạy tổng luận toàn lá số trước…"}
            value={askInput}
            disabled={askDisabled}
            onChange={(event) => onUpdateAskInput(event.target.value)}
          />
          <button type="submit" disabled={askDisabled || !askInput.trim()}>Gửi</button>
        </form>
      </section>
    </div>
  );
}

function AgentMarkdown({ section, running, onRefClick }: {
  section: AnalysisSection;
  running: boolean;
  onRefClick?: (roleName: string) => void;
}) {
  const markdown = section.markdown || (running ? "_Đang nhận dữ liệu từ agent…_" : section.title);
  return <MarkdownView markdown={markdown} onRefClick={onRefClick} />;
}

function MarkdownView({ markdown, onRefClick }: {
  markdown: string;
  onRefClick?: (roleName: string) => void;
}) {
  return (
    <ReactMarkdown
      remarkPlugins={[remarkGfm]}
      components={{
        a: ({ href, children }) => (
          <span
            className="ref"
            data-ref={href ?? ""}
            onClick={() => href && onRefClick?.(href)}
          >
            {children}
          </span>
        ),
        table: ({ children }) => (
          <div className="md-table-scroll">
            <table>{children}</table>
          </div>
        ),
      }}
    >
      {markdown}
    </ReactMarkdown>
  );
}

function AgentThreadTabs({ threads, activeThreadID, onSelect, onClose }: {
  threads: AgentThread[];
  activeThreadID: string | null;
  onSelect: (threadID: string) => void;
  onClose: (threadID: string) => void;
}) {
  if (threads.length === 0) return null;
  return (
    <div className="agent-thread-tabs" aria-label="Agent answer tabs">
      {threads.map((thread) => (
        <div
          key={thread.id}
          className={`agent-thread-tab${thread.id === activeThreadID ? " on" : ""}`}
        >
          <button className="thread-select" type="button" onClick={() => onSelect(thread.id)}>
            <span className={`thread-status ${thread.status}`} />
            <span className="thread-copy">
              <b>{thread.title}</b>
              <small>{thread.subtitle}</small>
            </span>
          </button>
          <button
            className="thread-close"
            type="button"
            onClick={() => onClose(thread.id)}
            aria-label={`Đóng tab ${thread.title}`}
          >
            ×
          </button>
        </div>
      ))}
    </div>
  );
}

function AgentProgress({ status, steps, memory, open, onToggle }: {
  status: AgentThreadStatus;
  steps: string[];
  memory: MemoryProgress;
  open: boolean;
  onToggle: () => void;
}) {
  const isAnalyzing = status === "running";
  const latest = steps[steps.length - 1] ?? statusLabel(status).detail;
  const memoryTotal = memory.reused + memory.updated + memory.error;
  const visibleSteps = steps.slice(-40);
  const label = statusLabel(status).title;

  return (
    <div className="agent-progress">
      <button className="agent-progress-head" type="button" onClick={onToggle} aria-expanded={open}>
        <span className={`agent-dot${isAnalyzing ? " on" : ""}`} />
        <span className="agent-progress-main">
          <b>{label}</b>
          <small>{latest}</small>
        </span>
        <span className="agent-progress-toggle">{open ? "Ẩn" : "Chi tiết"}</span>
      </button>

      <div className="agent-progress-stats">
        {memoryTotal > 0 && <span>Memory {memoryTotal}</span>}
        {memory.reused > 0 && <span>{memory.reused} reused</span>}
        {memory.updated > 0 && <span>{memory.updated} updated</span>}
        {memory.error > 0 && <span className="bad">{memory.error} lỗi</span>}
        {steps.length > 0 && <span>{steps.length} bước</span>}
      </div>

      {open && (
        <div className="agent-progress-detail">
          {visibleSteps.map((step, i) => (
            <div key={`${step}-${i}`} className="thinking-row">
              <span className="tk" />
              <span>{step}</span>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

function statusLabel(status: AgentThreadStatus): { title: string; detail: string } {
  switch (status) {
    case "running":
      return { title: "Agent đang phân tích", detail: "Đang nhận dữ liệu từ agent…" };
    case "error":
      return { title: "Agent gặp lỗi", detail: "Phiên này đã dừng." };
    case "interrupted":
      return { title: "Phiên bị ngắt khi refresh", detail: "Đang chờ đồng bộ từ lịch sử nếu backend đã lưu." };
    case "saved":
      return { title: "Bản luận giải đã lưu", detail: "Mở lại từ lịch sử." };
    default:
      return { title: "Agent đã hoàn tất", detail: "Hoàn tất" };
  }
}

function HistoryPanel({ sections, loading, error, onRefresh, onOpenSection }: {
  sections: AnalysisSectionDTO[];
  loading: boolean;
  error: string | null;
  onRefresh: () => void | Promise<void>;
  onOpenSection: (section: AnalysisSectionDTO) => void;
}) {
  return (
    <section className="history-panel">
      <div className="history-head">
        <div>
          <span>Lịch sử luận giải</span>
          <small>Lưu từ API storage theo lá số và năm đang xem.</small>
        </div>
        <button type="button" onClick={() => void onRefresh()} disabled={loading}>{loading ? "Đang tải" : "Tải lại"}</button>
      </div>
      {error && <div className="history-empty bad">{error}</div>}
      {!error && loading && sections.length === 0 && <div className="history-empty">Đang tải lịch sử…</div>}
      {!error && !loading && sections.length === 0 && <div className="history-empty">Chưa có luận giải nào được lưu. Hãy chạy “Luận giải toàn lá số” hoặc “Luận giải cung đang chọn”.</div>}
      {sections.map((section, index) => (
        <details key={historyThreadID(section)} className="history-card" open={index === 0}>
          <summary>
            <span className="history-summary-copy">
              <span>{section.title || "Luận giải đã lưu"}</span>
              <small>{historyMeta(section)}</small>
            </span>
            <button
              className="history-open summary-open"
              type="button"
              onClick={(event) => {
                event.preventDefault();
                event.stopPropagation();
                onOpenSection(section);
              }}
            >
              Mở Workspace
            </button>
          </summary>
          <div className="history-body">
            <button className="history-open" type="button" onClick={() => onOpenSection(section)}>
              Mở thành tab agent
            </button>
            <MarkdownView markdown={section.markdown} />
          </div>
        </details>
      ))}
    </section>
  );
}

function historyMeta(section: AnalysisSectionDTO): string {
  const updated = Number.isNaN(Date.parse(section.updated_at))
    ? ""
    : new Intl.DateTimeFormat("vi-VN", {
      day: "2-digit",
      month: "2-digit",
      year: "numeric",
      hour: "2-digit",
      minute: "2-digit",
    }).format(new Date(section.updated_at));
  const entity = section.entity_addr === "chart"
    ? "toàn lá số"
    : section.entity_addr.startsWith("pattern:")
      ? section.entity_addr.replace(/^pattern:/, "cách cục ")
      : section.entity_addr.startsWith("phi_hoa:")
        ? section.entity_addr.replace(/^phi_hoa:/, "phi hóa ")
        : section.entity_addr.replace(/^palace:/, "cung ");
  const year = section.time?.year ? ` · ${section.time.year}` : "";
  return `${entity}${year}${updated ? ` · ${updated}` : ""}`;
}

function historyThreadID(section: AnalysisSectionDTO): string {
  const stable = section.signature
    || [section.entity_addr, section.scope, section.updated_at, section.title].filter(Boolean).join(":");
  return `history:${slugify(stable || "saved_reading")}`;
}

function isPersistedChartSummary(section: AnalysisSectionDTO): boolean {
  return section.entity_addr === "chart"
    && section.scope === "history.reading"
    && section.status === "final"
    && section.markdown.trim().length > 0;
}

function targetFromEntity(entityAddr: string): AnalysisTarget {
  if (entityAddr.startsWith("pattern:")) return "pattern";
  if (entityAddr.startsWith("phi_hoa:")) return "phi_hoa";
  if (entityAddr.startsWith("palace:")) return "palace";
  return "chart";
}

function cellForEntity(board: BoardDTO | null, entityAddr: string): CellDTO | null {
  const palace = entityAddr.match(/^palace:(.+)$/)?.[1]
    ?? entityAddr.match(/^phi_hoa:([^:]+)/)?.[1];
  if (!palace) return null;
  return board?.cells.find((cell) => roleSlug(cell.role_id) === palace) ?? null;
}

function AnalysisInsightGrid({ target, board, cell, graphNodes, graphEdges, graphLoading, pattern, markdown, year }: {
  target: AnalysisTarget;
  board: BoardDTO | null;
  cell: CellDTO | null;
  graphNodes: GraphNodeDTO[];
  graphEdges: GraphEdgeDTO[];
  graphLoading: boolean;
  pattern: GraphNodeDTO | null;
  markdown: string;
  year: number;
}) {
  const summaryText = extractMarkdownSection(markdown, ["nhận định", "nhan dinh", "tổng quan", "tong quan", "overview", "tổng quan cung"]);
  const coreText = extractMarkdownSection(markdown, ["luận 12 cung nguyên cục", "luan 12 cung nguyen cuc", "12 cung lõi", "12 cung loi", "luận 12 cung"]);
  const patternText = extractMarkdownSection(markdown, ["cấu trúc gốc và cách cục", "cau truc goc va cach cuc", "cách cục/phá cách", "cach cuc pha cach", "cách cục", "cach cuc", "pattern"]);
  const phiHoaText = extractMarkdownSection(markdown, ["phi hóa lõi", "phi hoa loi", "tứ hóa/phi hóa nguyên cục", "tu hoa phi hoa nguyen cuc", "bảng tuyến phi hóa", "bang tuyen phi hoa", "phi hóa", "phi hoa"]);
  const daiVanText = extractMarkdownSection(markdown, ["4.1 đại vận", "4 1 dai van", "đại vận hiện tại", "dai van hien tai"]);
  const tieuHanText = extractMarkdownSection(markdown, ["4.2 tiểu hạn", "4 2 tieu han", "tiểu hạn", "tieu han"]);
  const luuNienText = extractMarkdownSection(markdown, ["4.3 lưu niên", "4 3 luu nien", "lưu niên", "luu nien"]);
  const patterns = target === "pattern" && pattern
    ? [pattern]
    : target === "palace" && cell
    ? patternMatchesForCell(graphNodes, graphEdges, cell)
    : chartPatterns(graphNodes);
  const flights = phiHoaForAnalysis(board, target, cell);
  const focusLabel = target === "pattern" && pattern
    ? pattern.pattern ?? pattern.label
    : (target === "palace" || target === "phi_hoa") && cell ? (target === "phi_hoa" ? `Phi Hóa ${cell.role}` : cell.role) : "Toàn lá số";

  return (
    <section className="analysis-insights" aria-label="Analysis insight routing">
      <InsightCard
        title="Tóm tắt"
        meta={focusLabel}
        text={summaryText}
        fallback="Phần tổng quan sẽ hiện ở đây khi agent bắt đầu trả lời theo cấu trúc."
      />
      <InsightCard
        title="12 cung lõi"
        meta="nguyên cục"
        text={coreText}
        fallback="Phần 12 cung nguyên cục sẽ hiện ở đây; mục này không trộn Đại vận, Tiểu hạn hay Lưu niên."
        tone="core"
      />
      <InsightCard
        title="Cách cục theo cung"
        meta={graphLoading ? "Đang tải graph" : `${patterns.length} neo`}
        text={patternText}
        fallback="Agent chưa viết đoạn cách cục. Các neo bên dưới là cách cục deterministic đang được dùng làm bằng chứng."
        anchors={patterns.slice(0, 6).map((pattern) => pattern.pattern ?? pattern.label)}
      />
      <InsightCard
        title="Phi Hóa lõi"
        meta={`${flights.length} tuyến`}
        text={phiHoaText}
        fallback="Agent chưa viết đoạn Phi Hóa. Các tuyến bên dưới là Phi Hóa deterministic liên quan đến phạm vi đang phân tích."
        anchors={flights.slice(0, 6).map((flight) => `${transformShortLabel(flight.transform)} ${flight.star} → ${flight.to_role}`)}
        tone="phi"
      />
      <InsightCard
        title="Đại vận"
        meta={`${year}`}
        text={daiVanText}
        fallback="Đại vận sẽ mô tả môi trường 10 năm, cơ hội, lực cản và việc cần xây."
        tone="time"
      />
      <InsightCard
        title="Tiểu hạn"
        meta={`${year}`}
        text={tieuHanText}
        fallback="Tiểu hạn sẽ gom trọng tâm sự kiện và cung bị kích hoạt mạnh trong năm."
        tone="time"
      />
      <InsightCard
        title="Lưu niên"
        meta={`${year}`}
        text={luuNienText}
        fallback="Lưu niên sẽ kết luận chủ đề và kết quả năm, kèm lưu tinh/lưu cách khi có bằng chứng."
        tone="time"
      />
    </section>
  );
}
function InsightCard({ title, meta, text, fallback, anchors = [], tone }: {
  title: string;
  meta: string;
  text: string;
  fallback: string;
  anchors?: string[];
  tone?: "core" | "phi" | "time";
}) {
  const hasText = text.trim().length > 0;
  const uniqueAnchors = [...new Set(anchors.filter(Boolean))];
  return (
    <article className={`insight-card${hasText ? " filled" : ""}${tone ? ` ${tone}-insight` : ""}`}>
      <div className="insight-head">
        <span>{title}</span>
        <b>{meta}</b>
      </div>
      <div className="insight-body">
        {hasText ? <MarkdownView markdown={text} /> : <p>{fallback}</p>}
      </div>
      {uniqueAnchors.length > 0 && (
        <div className="insight-anchors">
          {uniqueAnchors.map((anchor) => <span key={anchor}>{anchor}</span>)}
        </div>
      )}
    </article>
  );
}

function StarPatternDag({ cell, star, chartId, viewYear, viewMonth, onAnalyzePattern, analysisDisabled, disabledReason }: {
  cell: CellDTO;
  star: StarDTO;
  chartId: string | null;
  viewYear: number;
  viewMonth: number;
  onAnalyzePattern: (pattern: GraphNodeDTO) => void;
  analysisDisabled: boolean;
  disabledReason: string;
}) {
  const { data, isLoading } = useGraph(chartId, viewYear, viewMonth > 0 ? viewMonth : undefined);
  const patterns = patternMatchesForStar(data?.graph.nodes ?? [], data?.graph.edges ?? [], star, cell);
  const hoa = star.transforms?.map(transformShortLabel).filter(Boolean) ?? [];

  return (
    <section className="star-detail">
      <div className="star-detail-card">
        <div>
          <div className="sd-k">Đang chọn sao</div>
          <div className="sd-name">
            {star.prefix && <span>{star.prefix}</span>}{star.name}
          </div>
        </div>
        <div className="sd-meta">
          {star.brightness || "—"} · {star.class}
          {hoa.length > 0 && <> · {hoa.join("/")}</>}
        </div>
      </div>

      <PatternList
        title="Pattern DAG"
        isLoading={isLoading}
        patterns={patterns}
        empty="Chưa có cách cục trực tiếp gắn với sao này trong graph hiện tại."
        onAnalyzePattern={onAnalyzePattern}
        analysisDisabled={analysisDisabled}
        disabledReason={disabledReason}
      />
    </section>
  );
}

function PalacePatternPanel({ board, cell, chartId, viewYear, viewMonth, onAnalyzePattern, onAnalyzePhiHoa, analysisDisabled, disabledReason }: {
  board: BoardDTO | null;
  cell: CellDTO;
  chartId: string | null;
  viewYear: number;
  viewMonth: number;
  onAnalyzePattern: (pattern: GraphNodeDTO) => void;
  onAnalyzePhiHoa: (flights: PhiHoaDTO[], cell: CellDTO) => void;
  analysisDisabled: boolean;
  disabledReason: string;
}) {
  const { data, isLoading } = useGraph(chartId, viewYear, viewMonth > 0 ? viewMonth : undefined);
  const patterns = patternMatchesForCell(data?.graph.nodes ?? [], data?.graph.edges ?? [], cell);
  const majorStars = cell.stars.filter((s) => s.class === "major");
  const flowStars = cell.stars.filter((s) => s.prefix);
  const markerText = cell.markers.map((m) => `${m.prefix}${m.kind}`).join(" · ");
  const cycleText = cell.cycles.map((c) => c.kind.toUpperCase()).join(" · ");
  const than = board?.cells.find((c) => c.is_body_seat)?.role;
  const phiHoa = (board?.phi_hoa ?? [])
    .filter((flight) => flight.from_branch_id === cell.branch_id)
    .sort((a, b) => a.transform_id - b.transform_id);

  return (
    <section className="palace-detail">
      <div className="palace-large">
        <div className="pl-head">
          <div>
            <div className="sd-k">Cung đang chọn</div>
            <div className="pl-role">{cell.role}</div>
          </div>
          <div className="pl-branch">{cell.branch}</div>
        </div>
        <div className="pl-meta">
          {cell.stem} {cell.element} · {cell.life_stage} · ĐV {cell.major_age}
          {cell.is_body_seat && <> · Thân cư</>}
        </div>
        <div className="pl-stars">
          {majorStars.map((s) => <span key={s.id}>{s.name}{s.brightness && <small>{s.brightness}</small>}</span>)}
          {majorStars.length === 0 && <span>Vô chính diệu</span>}
        </div>
        {(flowStars.length > 0 || markerText || cycleText) && (
          <div className="pl-tags">
            {cycleText && <span>{cycleText}</span>}
            {markerText && <span>{markerText}</span>}
            {flowStars.slice(0, 4).map((s) => <span key={s.id}>{s.prefix}{s.name}</span>)}
          </div>
        )}
        <div className="pl-foot">Mệnh/Thân context: Thân tại {than ?? "—"}</div>
      </div>

      <PhiHoaList
        flights={phiHoa}
        onAnalyzePhiHoa={() => onAnalyzePhiHoa(phiHoa, cell)}
        analysisDisabled={analysisDisabled}
        disabledReason={disabledReason}
      />

      <PatternList
        title="Child patterns"
        isLoading={isLoading}
        patterns={patterns}
        empty="Chưa có cách cục trực tiếp neo vào cung này."
        onAnalyzePattern={onAnalyzePattern}
        analysisDisabled={analysisDisabled}
        disabledReason={disabledReason}
      />
    </section>
  );
}

function PhiHoaList({ flights, onAnalyzePhiHoa, analysisDisabled, disabledReason }: {
  flights: PhiHoaDTO[];
  onAnalyzePhiHoa: () => void;
  analysisDisabled: boolean;
  disabledReason: string;
}) {
  return (
    <div className="phi-list">
      <div className="pattern-head phi-head">
        <span>Phi Hóa cung</span>
        <div className="phi-head-actions">
          <b>{flights.length}</b>
          {flights.length > 0 && (
            <button className="phi-agent" type="button" onClick={onAnalyzePhiHoa} disabled={analysisDisabled} title={analysisDisabled ? disabledReason : undefined}>
              ✦ Luận giải nhóm
            </button>
          )}
        </div>
      </div>
      {flights.length === 0 && <div className="empty-pattern">Chưa có dữ liệu phi hóa cho cung này.</div>}
      {flights.map((flight) => {
        const cls = transformClass(flight.transform);
        return (
          <div key={`${flight.from_branch_id}-${flight.transform_id}`} className={`phi-row${cls ? " hoa-" + cls : ""}`}>
            <b>{transformShortLabel(flight.transform)}</b>
            <span>{flight.star}</span>
            <small>→ {flight.to_role} · {flight.to_branch}</small>
          </div>
        );
      })}
    </div>
  );
}

function PatternList({ title, isLoading, patterns, empty, onAnalyzePattern, analysisDisabled, disabledReason }: {
  title: string;
  isLoading: boolean;
  patterns: GraphNodeDTO[];
  empty: string;
  onAnalyzePattern: (pattern: GraphNodeDTO) => void;
  analysisDisabled: boolean;
  disabledReason: string;
}) {
  return (
    <div className="pattern-list">
      <div className="pattern-head">
        <span>{title}</span>
        <b>{isLoading ? "…" : patterns.length}</b>
      </div>
      {isLoading && <div className="empty-pattern">Đang tải cách cục…</div>}
      {!isLoading && patterns.length === 0 && <div className="empty-pattern">{empty}</div>}
      {patterns.map((p) => (
        <details key={p.id} className="pattern-card" open={patterns.length <= 4}>
          <summary>
            <span>{p.pattern ?? p.label}</span>
            <small>{p.pattern_relation ?? "lập cách"}{p.pattern_focus ? ` · ${p.pattern_focus}` : ""}</small>
          </summary>
          <div className="pattern-evidence">
            <PatternMiniDag pattern={p} />
            {p.pattern_narrative && <p>{p.pattern_narrative}</p>}
            {p.pattern_explanation?.slice(0, 4).map((e, i) => <p key={i}>{e.text}</p>)}
            <button className="pattern-agent" type="button" onClick={() => { if (!analysisDisabled) onAnalyzePattern(p); }} disabled={analysisDisabled} title={analysisDisabled ? disabledReason : undefined}>
              ✦ Luận giải cách cục này bằng agent
            </button>
          </div>
        </details>
      ))}
    </div>
  );
}

function PatternMiniDag({ pattern }: { pattern: GraphNodeDTO }) {
  const evidence = patternEvidence(pattern);
  return (
    <div className="mini-dag" aria-label="Pattern mini DAG">
      <div className="mini-root">{pattern.pattern ?? pattern.label}</div>
      <div className="mini-edges" />
      <div className="mini-leaves">
        {evidence.map((e) => <span key={e}>{e}</span>)}
      </div>
    </div>
  );
}

function cellForPatternFocus(board: BoardDTO | null, pattern: GraphNodeDTO): CellDTO | null {
  if (pattern.pattern_focus_id === undefined) return null;
  return board?.cells.find((cell) => cell.branch_id === pattern.pattern_focus_id) ?? null;
}

function patternContext(pattern: GraphNodeDTO): string {
  const explanations = (pattern.pattern_explanation ?? [])
    .map((e) => e.text || patternExplanationSummary(e))
    .filter(Boolean)
    .slice(0, 8)
    .map((text) => `  - ${text}`)
    .join("\n");
  return [
    `Cách cục: ${pattern.pattern ?? pattern.label}`,
    pattern.pattern_id ? `Mã cách cục: ${pattern.pattern_id}` : "",
    pattern.pattern_focus ? `Cung trọng tâm: ${pattern.pattern_focus}` : "",
    pattern.pattern_relation ? `Quan hệ lập cách: ${pattern.pattern_relation}` : "",
    pattern.pattern_narrative ? `Diễn giải deterministic: ${pattern.pattern_narrative}` : "",
    explanations ? `Điều kiện/evidence:\n${explanations}` : "",
  ].filter(Boolean).join("\n");
}

function patternExplanationSummary(e: NonNullable<GraphNodeDTO["pattern_explanation"]>[number]): string {
  const subject = e.star ?? e.transform ?? e.marker ?? e.life_stage ?? e.stars?.map((star) => star.name).join("/") ?? e.kind;
  const branches = e.branches?.map((branch) => branch.name).join("/");
  return [e.kind, subject, branches].filter(Boolean).join(" · ");
}

function palaceContext(cell: CellDTO, board: BoardDTO | null): string {
  const stars = [...cell.stars]
    .sort((a, b) => a.order - b.order || a.name.localeCompare(b.name, "vi"))
    .map(starContext)
    .join(", ") || "không có sao";
  const markers = cell.markers.map((m) => `${m.prefix}${m.kind}`).join(", ") || "không có";
  const cycles = cell.cycles.map((c) => `${c.kind}: ${c.label} tại ${c.palace}/${c.branch}`).join("; ") || "không có lớp vận tại cung";
  const outgoing = (board?.phi_hoa ?? [])
    .filter((flight) => flight.from_branch_id === cell.branch_id)
    .sort((a, b) => a.transform_id - b.transform_id)
    .map(phiHoaEvidence)
    .join("; ") || "không có tuyến xuất";
  const incoming = (board?.phi_hoa ?? [])
    .filter((flight) => flight.to_branch_id === cell.branch_id)
    .sort((a, b) => a.from_role_id - b.from_role_id || a.transform_id - b.transform_id)
    .map(phiHoaEvidence)
    .join("; ") || "không có tuyến nhập";
  const center = board?.center
    ? `Năm xem trên bàn: ${board.center.year_stem} ${board.center.year_branch}; cục: ${board.center.bureau}; ${board.center.gender}`
    : "";
  return [
    "Thông tin đầy đủ cung đang xét:",
    center,
    `- Cung: ${cell.role} tại ${cell.branch}, can ${cell.stem}, hành cung ${cell.element}, đại vận khởi ${cell.major_age}, Tràng Sinh ${cell.life_stage}${cell.is_body_seat ? ", Thân cư tại đây" : ""}.`,
    `- Sao trong cung: ${stars}.`,
    `- Tuần/Triệt/marker: ${markers}.`,
    `- Lớp vận/cycle tại cung: ${cycles}.`,
    `- Phi Hóa xuất từ cung: ${outgoing}.`,
    `- Phi Hóa nhập cung: ${incoming}.`,
  ].filter(Boolean).join("\n");
}

function starContext(star: StarDTO): string {
  const parts = [
    `${star.prefix}${star.name}`,
    star.brightness ? `sáng ${star.brightness}` : "",
    star.element ? `hành ${star.element}` : "",
    star.class ? `loại ${star.class}` : "",
    star.transforms?.length ? `hóa ${star.transforms.map(transformShortLabel).join("/")}` : "",
  ].filter(Boolean);
  return parts.join(" ");
}

function phiHoaGroupContext(flights: PhiHoaDTO[]): string {
  const lines = [...flights]
    .sort((a, b) => a.transform_id - b.transform_id)
    .map((flight) => `  - ${phiHoaEvidence(flight)}`)
    .join("\n");
  return lines ? `Nhóm Phi Hóa được bấm phân tích:\n${lines}` : "";
}

function relatedPatternsContext(nodes: GraphNodeDTO[], edges: GraphEdgeDTO[], cell: CellDTO, currentPatternID?: string): string {
  const patterns = patternMatchesForCell(nodes, edges, cell)
    .filter((pattern) => pattern.id !== currentPatternID)
    .slice(0, 5)
    .map((pattern) => `${pattern.pattern ?? pattern.label}${pattern.pattern_focus ? ` tại ${pattern.pattern_focus}` : ""}${pattern.pattern_relation ? ` (${pattern.pattern_relation})` : ""}`);
  return patterns.length > 0 ? `Cách cục khác cùng cung để đối chiếu: ${patterns.join("; ")}.` : "";
}

function patternEvidence(pattern: GraphNodeDTO): string[] {
  const out: string[] = [];
  for (const e of pattern.pattern_explanation ?? []) {
    const label = e.star ?? e.transform ?? e.marker ?? e.life_stage ?? e.stars?.map((s) => s.name).join("/") ?? e.target;
    const branch = e.branches?.[0]?.name;
    const text = branch ? `${label} · ${branch}` : label;
    if (text && !out.includes(text)) out.push(text);
    if (out.length >= 5) break;
  }
  return out;
}

function patternMatchesForStar(nodes: GraphNodeDTO[], edges: { from: string; to: string; kind: string }[], star: StarDTO, cell: CellDTO): GraphNodeDTO[] {
  const placements = nodes.filter((node) => {
    if (node.kind !== "placement" || node.star_id !== star.star_id) return false;
    if (node.branch && node.branch !== cell.branch) return false;
    if (star.prefix && node.prefix !== star.prefix) return false;
    if (!star.prefix && node.prefix) return false;
    return true;
  });
  const placementIDs = new Set(placements.map((node) => node.id));
  const patternIDs = new Set<string>();
  for (const edge of edges) {
    if (edge.kind === "forms_pattern" && placementIDs.has(edge.to)) patternIDs.add(edge.from);
  }
  return nodes
    .filter((node) => node.kind === "pattern" && patternIDs.has(node.id))
    .slice(0, 8);
}

function patternMatchesForCell(nodes: GraphNodeDTO[], edges: { from: string; to: string; kind: string }[], cell: CellDTO): GraphNodeDTO[] {
  const placementIDs = new Set(nodes
    .filter((node) => node.kind === "placement" && node.branch === cell.branch)
    .map((node) => node.id));
  const patternIDs = new Set<string>();
  for (const edge of edges) {
    if (edge.kind === "forms_pattern" && placementIDs.has(edge.to)) patternIDs.add(edge.from);
  }
  for (const node of nodes) {
    if (node.kind !== "pattern") continue;
    const focusedHere = node.pattern_focus === cell.branch;
    const explainsHere = node.pattern_explanation?.some((e) => e.branches?.some((b) => b.id === cell.branch_id));
    if (focusedHere || explainsHere) patternIDs.add(node.id);
  }
  return nodes
    .filter((node) => node.kind === "pattern" && patternIDs.has(node.id) && patternBelongsToCell(node, cell))
    .slice(0, 12);
}

function patternBelongsToCell(pattern: GraphNodeDTO, cell: CellDTO): boolean {
  // Focused patterns such as VCD are only child-patterns of their focus palace.
  if (pattern.pattern_focus_id !== undefined) return pattern.pattern_focus_id === cell.branch_id;
  return pattern.pattern_explanation?.some((e) => e.branches?.some((b) => b.id === cell.branch_id)) ?? false;
}

function chartPatterns(nodes: GraphNodeDTO[]): GraphNodeDTO[] {
  return nodes
    .filter((node) => node.kind === "pattern")
    .sort((a, b) => patternScore(b) - patternScore(a))
    .slice(0, 12);
}

function patternScore(pattern: GraphNodeDTO): number {
  return (pattern.pattern_explanation?.length ?? 0)
    + (pattern.pattern_narrative ? 2 : 0)
    + (pattern.pattern_focus ? 1 : 0);
}

function patternEntityID(pattern: GraphNodeDTO): string {
  return slugify(pattern.pattern_id ?? pattern.pattern ?? pattern.label ?? pattern.id);
}

function phiHoaEvidence(flight: PhiHoaDTO): string {
  return `${flight.from_role} ${flight.from_stem} (${flight.from_branch}) phi ${flight.transform} qua ${flight.star} nhập ${flight.to_role} (${flight.to_branch})`;
}

function slugify(value: string): string {
  return value
    .toLocaleLowerCase("vi-VN")
    .normalize("NFD")
    .replace(/[\u0300-\u036f]/g, "")
    .replace(/đ/g, "d")
    .replace(/[^a-z0-9]+/g, "_")
    .replace(/^_+|_+$/g, "") || "pattern";
}

function phiHoaForAnalysis(board: BoardDTO | null, target: AnalysisTarget, cell: CellDTO | null): PhiHoaDTO[] {
  const flights = board?.phi_hoa ?? [];
  if ((target === "palace" || target === "phi_hoa") && cell) {
    return flights
      .filter((flight) => flight.from_branch_id === cell.branch_id || flight.to_branch_id === cell.branch_id)
      .sort((a, b) => a.from_role_id - b.from_role_id || a.transform_id - b.transform_id);
  }
  const coreRoles = new Set([0, 4, 6, 8, 10]);
  return flights
    .filter((flight) => coreRoles.has(flight.from_role_id) || coreRoles.has(flight.to_role_id))
    .sort((a, b) => a.from_role_id - b.from_role_id || a.transform_id - b.transform_id)
    .slice(0, 16);
}

function extractMarkdownSection(markdown: string, aliases: string[]): string {
  const lines = markdown.split(/\r?\n/);
  let start = -1;
  let end = lines.length;
  let startLevel = 0;
  for (let i = 0; i < lines.length; i += 1) {
    const match = lines[i].match(/^(#{1,4})\s+(.+?)\s*$/);
    if (!match) continue;
    const level = match[1].length;
    const heading = normalizeHeading(match[2]);
    if (start >= 0) {
      if (level <= startLevel) {
        end = i;
        break;
      }
      continue;
    }
    if (aliases.some((alias) => heading.includes(normalizeHeading(alias)))) {
      start = i + 1;
      startLevel = level;
    }
  }
  if (start < 0) return "";
  return lines.slice(start, end).join("\n").trim();
}

function normalizeHeading(value: string): string {
  return value
    .toLocaleLowerCase("vi-VN")
    .normalize("NFD")
    .replace(/[\u0300-\u036f]/g, "")
    .replace(/đ/g, "d")
    .replace(/[^a-z0-9 ]+/g, " ")
    .replace(/\s+/g, " ")
    .trim();
}

function parseSSE<T>(event: MessageEvent): T | null {
  try {
    return JSON.parse(event.data) as T;
  } catch {
    return null;
  }
}

function sequenceFromEvent(event: MessageEvent, data?: { seq?: number }): number {
  const eventSeq = Number(event.lastEventId);
  const payloadSeq = typeof data?.seq === "number" ? data.seq : 0;
  return Math.max(Number.isFinite(eventSeq) ? eventSeq : 0, payloadSeq);
}

function isRecoverableChartError(message: string): boolean {
  return /chart not found|invalid byte sequence/i.test(message);
}

function toolLabel(name: string): string {
  return name
    .replace(/^tuvi_chart_/, "")
    .replace(/_/g, ".");
}

function scopeLabel(scope: string): string {
  return scope
    .replace(/^baseline\./, "baseline ")
    .replace(/\./g, " ");
}

function roleTopic(roleId: number): string {
  return [
    "personality",
    "family",
    "relationship",
    "children",
    "wealth",
    "health",
    "travel",
    "friends",
    "career",
    "property",
    "fortune",
    "family",
  ][roleId] ?? "general";
}

function roleSlug(roleId: number): string {
  return [
    "self",
    "siblings",
    "spouse",
    "children",
    "wealth",
    "health",
    "travel",
    "friends",
    "career",
    "property",
    "fortune",
    "parents",
  ][roleId] ?? "self";
}

function analysisRunTime(year?: number, month?: number): CreateAnalysisRunInput["time"] {
  if (!year) return undefined;
  return month ? { year, month } : { year };
}

function analysisSubtitle(base: string, year?: number, month?: number): string {
  if (!year) return `${base} · Nguyên cục`;
  return `${base} · ${month ? `tháng ${month}/` : ""}${year}`;
}

function isTimeLayerPattern(pattern: GraphNodeDTO): boolean {
  const layer = (pattern.layer ?? "").toLocaleLowerCase("vi-VN");
  if (layer && layer !== "natal") return true;
  return pattern.pattern_explanation?.some((item) => {
    const text = `${item.text} ${item.star ?? ""} ${item.transform ?? ""}`.toLocaleLowerCase("vi-VN");
    return /\bl\.|lưu|luu|annual|major|minor|monthly|daily|hourly/.test(text);
  }) ?? false;
}

function yearForQuestion(question: string, fallbackYear: number): number | undefined {
  const explicitYear = question.match(/\b(19\d{2}|20\d{2}|21\d{2})\b/);
  if (explicitYear) return Number(explicitYear[1]);
  return questionNeedsTimeline(question) ? fallbackYear : undefined;
}

function questionNeedsTimeline(question: string): boolean {
  const lower = question.toLocaleLowerCase("vi-VN");
  return /(năm nay|nam nay|năm sau|nam sau|năm tới|nam toi|năm hiện tại|nam hien tai|năm này|nam nay|tháng|thang|hạn|han|vận|van|đại vận|dai van|tiểu hạn|tieu han|lưu niên|luu nien|lưu nguyệt|luu nguyet|lưu tinh|luu tinh|l\.|khi nào|khi nao|thời điểm|thoi diem|bao giờ|bao gio|timing|when|this year|next year)/.test(lower);
}

function topicForCell(cell: CellDTO | null | undefined, question: string): string {
  const lower = question.toLocaleLowerCase("vi-VN");
  if (/(career|job|work|công việc|cong viec|sự nghiệp|su nghiep|quan lộc|quan loc)/.test(lower)) return "career";
  if (/(money|wealth|finance|tiền|tien|tài|tai|tài bạch|tai bach)/.test(lower)) return "wealth";
  if (/(love|relationship|marriage|tình|tinh|hôn nhân|hon nhan|phu thê|phu the)/.test(lower)) return "relationship";
  if (/(health|sức khỏe|suc khoe|tật|tat)/.test(lower)) return "health";
  if (/(children|con cái|con cai|tử tức|tu tuc)/.test(lower)) return "children";
  if (/(property|house|nhà|nha|đất|dat|điền|dien)/.test(lower)) return "property";
  if (/(friend|partner|bạn|ban|nô bộc|no boc)/.test(lower)) return "friends";
  if (/(travel|move|đi xa|di xa|thiên di|thien di)/.test(lower)) return "travel";
  if (/(when|timing|khi nào|khi nao|thời điểm|thoi diem)/.test(lower)) return "timing";
  return cell ? roleTopic(cell.role_id) : "general";
}
