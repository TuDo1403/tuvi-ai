"use client";

import { Suspense, useCallback, useEffect, useRef, useState, type FormEvent, type ReactNode, type RefObject } from "react";
import { useSearchParams } from "next/navigation";
import ReactMarkdown from "react-markdown";
import remarkGfm from "remark-gfm";
import { createAnalysisConversation, createAnalysisMessage, createAnalysisRun, getAnalysisConversations, getAnalysisMessages, getAnalysisRunEvents } from "@/lib/api";
import { normalizeStreamedMarkdown } from "@/lib/markdown";
import { SmoothStreamText } from "./SmoothStreamText";
import { progressMemoryLabel, progressStateLabel, progressToolLabel, progressValidationLabel } from "@/lib/progress";
import { useChartStore } from "@/store/chart";
import { useChartContext } from "@/components/shell/ChartProvider";
import type { AnalysisConversationDTO, AnalysisMessageDTO, AnalysisRunEventDTO, AnalysisRunStatus, AnalysisSectionDTO, BoardDTO, CellDTO, CreateAnalysisRunInput, GraphNodeDTO } from "@/lib/types";

interface AnalysisSection {
  title: string;
  markdown: string;
  role?: "assistant" | "user";
  messageId?: string;
  status?: "pending" | "final" | "error";
}

interface ArticleHeading {
  id: string;
  level: 1 | 2 | 3;
  text: string;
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
  conversationID?: string;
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
  conversationID?: string;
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
const MAX_HYDRATED_MESSAGES = 80;
const RUN_EVENT_PAGE_LIMIT = 200;
const RUN_EVENT_FAST_POLL_MS = 120;
const RUN_EVENT_VISIBLE_POLL_MS = 2500;
const RUN_EVENT_HIDDEN_POLL_MS = 6000;
const STREAM_DELTA_FLUSH_MS = 80;
const INTERRUPTED_STEP = "Phiên live bị ngắt do refresh. Nếu agent đã kịp lưu kết quả, tab này sẽ tự đồng bộ từ lịch sử.";
const RECONNECT_STEP = "Đang nối lại phiên agent đã lưu sau refresh.";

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
        if (thread.status === "running") return interruptedThread(thread);
        return { ...thread, sections: normalizeThreadSections(thread.sections) };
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

function normalizeThreadSections(sections: AnalysisSection[]): AnalysisSection[] {
  return sections.map((section) => ({
    ...section,
    role: section.role === "user" ? "user" : "assistant",
    status: section.status === "pending" || section.status === "error" ? section.status : "final",
  }));
}

function assistantSection(title: string, markdown = "", messageId?: string, status: AnalysisSection["status"] = "final"): AnalysisSection {
  return { title, markdown, role: "assistant", messageId, status };
}

function userSection(markdown: string, messageId?: string): AnalysisSection {
  return { title: "Bạn hỏi", markdown, role: "user", messageId, status: "final" };
}

function threadFromConversation(conversation: AnalysisConversationDTO, messages: AnalysisMessageDTO[], board: BoardDTO): AgentThread {
  const entityAddr = conversation.entity_addr || "chart";
  const target = isAnalysisTarget(conversation.target) ? conversation.target : targetFromEntity(entityAddr);
  const sections = messages.map((message) => sectionFromMessage(message, conversation.title)).filter(Boolean) as AnalysisSection[];
  const runId = latestRunID(messages);
  const status = statusFromMessages(messages);
  const progressSteps = status === "running" ? [RECONNECT_STEP] : [];
  return {
    id: conversationThreadID(conversation.id),
    runId: runId || undefined,
    conversationID: conversation.id,
    title: conversation.title || titleFromMessages(messages) || "Agent conversation",
    subtitle: conversation.subtitle || entityLabel(entityAddr),
    target,
    pattern: null,
    focusCell: target === "palace" || target === "phi_hoa" ? cellForEntity(board, entityAddr) : null,
    sections: normalizeThreadSections(sections.length > 0 ? sections : [assistantSection(conversation.title || "Agent conversation")]),
    progressSteps,
    memoryProgress: { reused: 0, updated: 0, error: 0 },
    progressOpen: status === "running",
    status,
    source: "live",
    entityAddr,
    updatedAt: latestMessageTime(messages) || conversation.updated_at || new Date().toISOString(),
  };
}

function sectionFromMessage(message: AnalysisMessageDTO, fallbackTitle: string): AnalysisSection | null {
  const markdown = (message.markdown || message.title || "").trim();
  if (message.role === "user") return userSection(markdown, message.id);
  if (message.role !== "assistant") return null;
  return assistantSection(message.title || fallbackTitle || "Agent", message.markdown, message.id, messageStatus(message.status));
}

async function getUserHistorySections(chartId: string): Promise<AnalysisSectionDTO[]> {
  const conversations = await getAnalysisConversations(chartId, MAX_STORED_AGENT_THREADS);
  const sections = await Promise.all(conversations.conversations.map(async (conversation) => {
    const messages = await getAnalysisMessages(conversation.id, MAX_HYDRATED_MESSAGES);
    return historySectionFromConversation(conversation, messages.messages);
  }));
  return sections
    .filter((section): section is AnalysisSectionDTO => section !== null)
    .sort((a, b) => Date.parse(b.updated_at) - Date.parse(a.updated_at));
}

function historySectionFromConversation(conversation: AnalysisConversationDTO, messages: AnalysisMessageDTO[]): AnalysisSectionDTO | null {
  for (let index = messages.length - 1; index >= 0; index -= 1) {
    const message = messages[index];
    if (message.role !== "assistant") continue;
    const markdown = message.markdown.trim();
    if (!markdown) continue;
    return {
      signature: message.id || conversation.id,
      chart_id: conversation.chart_id,
      entity_addr: conversation.entity_addr || "chart",
      scope: "history.reading",
      time: {},
      locale: "",
      model: "",
      title: message.title || conversation.title || "Agent conversation",
      markdown,
      refs: [],
      trace: {},
      status: message.status === "final" ? "final" : "draft",
      created_at: message.created_at || conversation.created_at,
      updated_at: message.updated_at || conversation.updated_at,
    };
  }
  return null;
}

function mergeHydratedThreads(localThreads: AgentThread[], hydratedThreads: AgentThread[]): AgentThread[] {
  const usedLocal = new Set<string>();
  const localByConversation = new Map<string, AgentThread>();
  for (const thread of localThreads) {
    if (thread.conversationID) localByConversation.set(thread.conversationID, thread);
  }

  const merged = hydratedThreads.map((hydrated) => {
    const local = hydrated.conversationID ? localByConversation.get(hydrated.conversationID) : undefined;
    if (!local) return hydrated;
    usedLocal.add(local.id);
    return mergeHydratedThread(local, hydrated);
  });

  for (const local of localThreads) {
    if (!usedLocal.has(local.id)) merged.push(local);
  }
  return merged.sort((a, b) => Date.parse(b.updatedAt) - Date.parse(a.updatedAt)).slice(0, MAX_STORED_AGENT_THREADS);
}

function mergeHydratedThread(local: AgentThread, hydrated: AgentThread): AgentThread {
  const status = local.status === "running" && hydrated.status === "running" ? "running" : hydrated.status;
  const progressSteps = status === "running"
    ? (local.progressSteps.length > 0 ? local.progressSteps : hydrated.progressSteps)
    : local.status === "running" || local.status === "interrupted"
      ? [...local.progressSteps, "Đã đồng bộ hội thoại đã lưu."].slice(-80)
      : local.progressSteps;
  return {
    ...hydrated,
    id: local.id,
    runId: hydrated.runId || local.runId,
    lastSeq: local.lastSeq,
    progressSteps,
    memoryProgress: local.memoryProgress,
    progressOpen: status === "running" ? true : local.progressOpen && progressSteps.length > 0,
    status,
  };
}

function statusFromMessages(messages: AnalysisMessageDTO[]): AgentThreadStatus {
  if (messages.some((message) => message.role === "assistant" && message.status === "pending" && message.run_id)) return "running";
  if (messages.some((message) => message.role === "assistant" && message.status === "error")) return "error";
  return "done";
}

function messageStatus(status: AnalysisMessageDTO["status"]): AnalysisSection["status"] {
  if (status === "pending" || status === "error") return status;
  return "final";
}

function latestRunID(messages: AnalysisMessageDTO[]): string {
  for (let index = messages.length - 1; index >= 0; index -= 1) {
    const runID = messages[index].run_id?.trim();
    if (runID) return runID;
  }
  return "";
}

function latestMessageTime(messages: AnalysisMessageDTO[]): string {
  let latest = "";
  let latestMs = 0;
  for (const message of messages) {
    const ms = Date.parse(message.updated_at);
    if (!Number.isNaN(ms) && ms >= latestMs) {
      latestMs = ms;
      latest = message.updated_at;
    }
  }
  return latest;
}

function titleFromMessages(messages: AnalysisMessageDTO[]): string {
  const firstUser = messages.find((message) => message.role === "user");
  return truncateForPrompt(firstUser?.markdown || firstUser?.title || "", 80);
}

function conversationThreadID(id: string): string {
  return `conversation:${id}`;
}

function isAnalysisTarget(value: string): value is AnalysisTarget {
  return value === "chart" || value === "palace" || value === "pattern" || value === "phi_hoa";
}

function entityLabel(entityAddr: string): string {
  if (entityAddr === "chart") return "Toàn lá số";
  if (entityAddr.startsWith("pattern:")) return entityAddr.replace(/^pattern:/, "Cách cục ");
  if (entityAddr.startsWith("phi_hoa:")) return entityAddr.replace(/^phi_hoa:/, "Phi hóa ");
  if (entityAddr.startsWith("palace:")) return entityAddr.replace(/^palace:/, "Cung ");
  return entityAddr;
}

function interruptedThread(thread: AgentThread): AgentThread {
  const progressSteps = thread.progressSteps.includes(INTERRUPTED_STEP)
    ? thread.progressSteps
    : [...thread.progressSteps, INTERRUPTED_STEP].slice(-80);
  return {
    ...thread,
    status: "interrupted",
    progressSteps,
    sections: normalizeThreadSections(thread.sections),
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
    sections: normalizeThreadSections(thread.sections),
    progressOpen: true,
    updatedAt: new Date().toISOString(),
  };
}

// useSearchParams() forces the closest Suspense boundary to render on the
// client during prerender, so ChatSurfaceInner is wrapped below.
export function ChatSurface() {
  return (
    <Suspense fallback={<div className="pane pane-chat" />}>
      <ChatSurfaceInner />
    </Suspense>
  );
}

function ChatSurfaceInner() {
  const { chartId, board, viewYear, viewMonth, setFocusedRoleId, setDimmed } = useChartStore();
  const { recoverChart } = useChartContext();
  const searchParams = useSearchParams();
  const entityParam = searchParams.get("entity");
  const conversationParam = searchParams.get("conversation");
  // Apply the ?entity= deep link at most once per param value, after threads
  // hydrate. Selecting an existing thread is behavior-safe; we never fabricate
  // a thread (that would interfere with hydration/streaming bookkeeping).
  const appliedEntityRef = useRef<string | null>(null);
  // Same once-per-value guard for ?conversation= deep links from /lich-su.
  const appliedConversationRef = useRef<string | null>(null);

  // Ref click from analysis — highlight the referenced palace via the store
  // (ported from Observatory's handleRefClick: role NAME → role_id via board.cells).
  const onRefClick = useCallback(
    (roleName: string) => {
      const cell = board?.cells.find((c) => c.role === roleName);
      if (cell) {
        setFocusedRoleId(cell.role_id);
        setDimmed(true);
      }
    },
    [board, setFocusedRoleId, setDimmed],
  );

  const [threads, setThreads] = useState<AgentThread[]>([]);
  const [activeThreadID, setActiveThreadID] = useState<string | null>(null);
  const [activeTab, setActiveTab] = useState<WorkspaceTab>("current");
  const [historySections, setHistorySections] = useState<AnalysisSectionDTO[]>([]);
  const [historyLoading, setHistoryLoading] = useState(false);
  const [historyError, setHistoryError] = useState<string | null>(null);
  const [streamThreadID, setStreamThreadID] = useState<string | null>(null);
  // The open/close affordance (MainAskButton) was dropped when the chat became
  // the page; the focus effect now only re-runs on tab change. Keep a stable
  // token so the AgentWorkspace focus effect signature stays unchanged.
  const askFocusToken = 0;
  const pollTimerRef = useRef<number | null>(null);
  const pollTokenRef = useRef(0);
  const streamThreadRef = useRef<string | null>(null);
  const threadSeqRef = useRef(0);
  const [askInput, setAskInput] = useState("");
  const articleRef = useRef<HTMLDivElement>(null);
  const autoFollowArticleRef = useRef(true);
  const workspaceHydratedRef = useRef<string | null>(null);
  const conversationHydratedRef = useRef<string | null>(null);
  const deltaBuffersRef = useRef<Map<string, StreamDeltaBuffer>>(new Map());
  const threadDraftsRef = useRef<Map<string, AgentThread>>(new Map());

  // Stop the live poll loop and pending delta timers when the component
  // unmounts (e.g. navigating away from /luan-giai mid-stream). The
  // chartId-change effect below handles teardown on chart switch, but it does
  // NOT run when the component fully unmounts — this empty-dep effect fills
  // that gap.
  //
  // We capture the ref's .current map into a local variable so that the
  // cleanup closure sees the same Map instance as was live at mount time;
  // this also satisfies react-hooks/exhaustive-deps (ref.current in cleanup).
  useEffect(() => {
    const deltaBuffers = deltaBuffersRef.current;
    return () => {
      pollTokenRef.current += 1;
      if (pollTimerRef.current !== null) {
        window.clearTimeout(pollTimerRef.current);
        pollTimerRef.current = null;
      }
      streamThreadRef.current = null;
      for (const entry of deltaBuffers.values()) {
        if (entry.timer !== null) window.clearTimeout(entry.timer);
      }
      deltaBuffers.clear();
    };
  }, []);

  // Restore analysis workspace only when the chart changes. Navigating
  // palaces/stars should not wipe the current agent conversation.
  useEffect(() => {
    pollTokenRef.current += 1;
    if (pollTimerRef.current !== null) {
      window.clearTimeout(pollTimerRef.current);
      pollTimerRef.current = null;
    }
    for (const entry of deltaBuffersRef.current.values()) {
      if (entry.timer !== null) window.clearTimeout(entry.timer);
    }
    deltaBuffersRef.current.clear();
    workspaceHydratedRef.current = null;
    conversationHydratedRef.current = null;
    const id = setTimeout(() => {
      const restored = chartId && chartId !== "sample" ? readStoredWorkspace(chartId) : null;
      setThreads(restored?.threads ?? []);
      setActiveThreadID(restored?.activeThreadID ?? null);
      setActiveTab(restored?.activeTab ?? "current");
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
        activeThreadID: activeThreadID && threads.some((thread) => thread.id === activeThreadID) ? activeThreadID : threads[0]?.id ?? null,
        activeTab,
        workspaceOpen: true,
        askInput,
        threads,
      });
    }, 0);
    return () => clearTimeout(id);
  }, [chartId, threads, activeThreadID, activeTab, askInput]);

  useEffect(() => {
    if (!chartId || chartId === "sample" || !board) return;
    if (workspaceHydratedRef.current !== chartId || conversationHydratedRef.current === chartId) return;
    let cancelled = false;
    conversationHydratedRef.current = chartId;
    void (async () => {
      const conversations = await getAnalysisConversations(chartId, MAX_STORED_AGENT_THREADS);
      const hydrated = await Promise.all(conversations.conversations.map(async (conversation) => {
        const messages = await getAnalysisMessages(conversation.id, MAX_HYDRATED_MESSAGES);
        return threadFromConversation(conversation, messages.messages, board);
      }));
      if (cancelled) return;
      setThreads((prev) => {
        return mergeHydratedThreads(prev, hydrated);
      });
    })().catch(() => {
      if (!cancelled) conversationHydratedRef.current = null;
    });
    return () => { cancelled = true; };
  }, [board, chartId]);

  // Deep link: ?entity=palace:... preselects the matching thread so the user
  // can immediately ask about it. No-op when no matching thread exists yet —
  // the compose target then falls back to the active thread / chart, which is
  // the existing behavior.
  useEffect(() => {
    if (!entityParam || appliedEntityRef.current === entityParam) return;
    const match = threads.find((thread) => thread.entityAddr === entityParam);
    if (!match) return;
    const id = setTimeout(() => {
      appliedEntityRef.current = entityParam;
      setActiveThreadID(match.id);
      setActiveTab("current");
    }, 0);
    return () => clearTimeout(id);
  }, [entityParam, threads]);

  // Deep link: ?conversation=<id> — navigated from /lich-su. Selects the
  // hydrated thread whose conversationID matches. Applied at most once per
  // param value; safe no-op if hydration hasn't surfaced that thread yet.
  useEffect(() => {
    if (!conversationParam || appliedConversationRef.current === conversationParam) return;
    const match = threads.find((thread) => thread.conversationID === conversationParam);
    if (!match) return;
    const id = setTimeout(() => {
      appliedConversationRef.current = conversationParam;
      setActiveThreadID(match.id);
      setActiveTab("current");
    }, 0);
    return () => clearTimeout(id);
  }, [conversationParam, threads]);

  const effectiveActiveThreadID = activeThreadID && threads.some((thread) => thread.id === activeThreadID)
    ? activeThreadID
    : threads[0]?.id ?? null;
  const activeThread = threads.find((thread) => thread.id === effectiveActiveThreadID) ?? null;
  const isAnalyzing = threads.some((thread) => thread.status === "running");
  const agentBusy = isAnalyzing || streamThreadID !== null;
  const hasPersistedChartSummary = chartId === "sample" || (!!chartId && historySections.some(isPersistedChartSummary));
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
      setHistorySections(await getUserHistorySections(chartId));
    } catch (err) {
      const message = err instanceof Error ? err.message : "Không tải được lịch sử luận giải.";
      if (isRecoverableChartError(message) && recoverChart) {
        try {
          const recoveredID = await recoverChart();
          setHistorySections(await getUserHistorySections(recoveredID));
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
  }, [chartId, recoverChart]);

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
          sections: [assistantSection(section.title || thread.title, section.markdown)],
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
      conversationID: input.conversationID,
      title: input.title,
      subtitle: input.subtitle,
      target: input.target,
      pattern: input.pattern ?? null,
      focusCell: input.focusCell ?? null,
      sections: normalizeThreadSections(input.sections ?? [assistantSection(input.title)]),
      progressSteps: status === "running" ? ["Đang mở phiên phân tích live…"] : [],
      memoryProgress: { reused: 0, updated: 0, error: 0 },
      progressOpen: false,
      status,
      source: input.source ?? "live",
      entityAddr: input.entityAddr,
      updatedAt: new Date().toISOString(),
    };
    threadDraftsRef.current.set(id, thread);
    setThreads((prev) => [thread, ...prev]);
    setActiveThreadID(id);
    setActiveTab("current");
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

  const appendFollowUpTurn = useCallback((threadID: string, question: string, assistantMarkdown = "", status: AgentThreadStatus = "running") => {
    autoFollowArticleRef.current = true;
    updateThread(threadID, (thread) => ({
      ...thread,
      source: "live",
      status,
      progressOpen: false,
      progressSteps: [...thread.progressSteps, `Bạn hỏi: ${question}`].slice(-80),
      sections: [
        ...normalizeThreadSections(thread.sections),
        userSection(question),
        assistantSection(question, assistantMarkdown),
      ],
    }));
  }, [updateThread]);

  const ensureDurableRunInput = useCallback(async (threadID: string, input: CreateAnalysisRunInput): Promise<CreateAnalysisRunInput> => {
    if (!chartId || chartId === "sample" || input.conversation_id || input.assistant_message_id) return input;
    const thread = threads.find((item) => item.id === threadID) ?? threadDraftsRef.current.get(threadID);
    const conversationID = thread?.conversationID || (await createAnalysisConversation(chartId, {
      entity_addr: input.entity,
      target: thread?.target ?? targetFromEntity(input.entity),
      title: thread?.title ?? visibleQuestionForRun(input.question) ?? "Agent conversation",
      subtitle: thread?.subtitle ?? "",
      status: "active",
    })).conversation.id;

    if (!thread?.conversationID) {
      updateThread(threadID, (item) => ({ ...item, conversationID }));
    }

    const visibleQuestion = visibleQuestionForRun(input.question) || thread?.title || "Yêu cầu luận giải";
    await createAnalysisMessage(conversationID, {
      role: "user",
      title: "Bạn hỏi",
      markdown: visibleQuestion,
      status: "final",
    });
    const assistant = await createAnalysisMessage(conversationID, {
      role: "assistant",
      title: visibleQuestion,
      markdown: "",
      status: "pending",
    });
    updateThread(threadID, (item) => attachAssistantMessage(item, assistant.message.id));
    return {
      ...input,
      conversation_id: conversationID,
      assistant_message_id: assistant.message.id,
    };
  }, [chartId, threads, updateThread]);

  const recordRunSeq = useCallback((threadID: string, seq: number) => {
    if (seq <= 0) return;
    updateThread(threadID, (thread) => ({
      ...thread,
      lastSeq: Math.max(thread.lastSeq ?? 0, seq),
    }));
  }, [updateThread]);

  const clearLiveRun = useCallback((threadID: string) => {
    pollTokenRef.current += 1;
    if (pollTimerRef.current !== null) {
      window.clearTimeout(pollTimerRef.current);
      pollTimerRef.current = null;
    }
    if (streamThreadRef.current === threadID) streamThreadRef.current = null;
    setStreamThreadID((current) => (current === threadID ? null : current));
  }, []);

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
      const sections = normalizeThreadSections(thread.sections.length === 0 ? [assistantSection("")] : thread.sections);
      const last = sections[sections.length - 1];
      const nextSections = last.role === "user"
        ? [...sections, assistantSection(thread.title, normalizeStreamedMarkdown(entry.text))]
        : entry.text
          ? [...sections.slice(0, -1), { ...last, markdown: normalizeStreamedMarkdown(last.markdown + entry.text), role: "assistant" as const }]
          : sections;
      return {
        ...thread,
        lastSeq: Math.max(thread.lastSeq ?? 0, entry.seq),
        sections: nextSections,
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

  const applyRunStatus = useCallback((threadID: string, runID: string, status: AnalysisRunStatus, error?: string) => {
    if (status === "queued" || status === "running") return;
    clearLiveRun(threadID);
    if (status === "done") {
      flushStreamDelta(threadID);
      updateThread(threadID, (thread) => ({ ...thread, status: "done", sections: markLastAssistantStatus(thread.sections, "final") }));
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
  }, [appendProgress, clearLiveRun, flushStreamDelta, refreshHistory, updateThread]);

  // Process ONE durable run event from a poll page. This is the poll-model
  // replacement for the SSE listeners: each branch mirrors the matching
  // EventSource handler, but reads from the AnalysisRunEventDTO shape (seq +
  // typed payload) instead of MessageEvent/SSE frames. Sequence bookkeeping is
  // skipped for `delta` events — those are batched through the delta buffer and
  // flushed under their own accumulated seq.
  const applyRunEvent = useCallback((threadID: string, event: AnalysisRunEventDTO) => {
    const seq = event.seq;
    const payload = (event.payload ?? {}) as Record<string, unknown>;
    if (event.event_type !== "delta") recordRunSeq(threadID, seq);
    switch (event.event_type) {
    case "state": {
      const label = typeof payload.label === "string" ? payload.label : "";
      if (label) appendProgress(threadID, progressStateLabel(label));
      return;
    }
    case "thinking":
      // Raw model reasoning is intentionally not rendered. Keep only a safe
      // progress marker.
      appendProgress(threadID, "Agent đang suy luận…");
      return;
    case "tool_call": {
      const name = typeof payload.name === "string" ? payload.name : "";
      const state = typeof payload.state === "string" ? payload.state : "";
      if (name && state !== "pending") appendProgress(threadID, progressToolLabel(name, state || "running"));
      return;
    }
    case "tool_result": {
      const name = typeof payload.name === "string" ? payload.name : "";
      const state = typeof payload.state === "string" ? payload.state : "";
      if (name) appendProgress(threadID, progressToolLabel(name, state || "completed"));
      return;
    }
    case "memory_update": {
      const scope = typeof payload.scope === "string" ? payload.scope : "";
      const status = typeof payload.status === "string" ? payload.status : "";
      if (!scope) return;
      updateThread(threadID, (thread) => ({
        ...thread,
        memoryProgress: {
          reused: thread.memoryProgress.reused + (status === "reused" ? 1 : 0),
          updated: thread.memoryProgress.updated + (status === "updated" ? 1 : 0),
          error: thread.memoryProgress.error + (status === "error" ? 1 : 0),
        },
      }));
      if (scope.startsWith("baseline.")) appendProgress(threadID, progressMemoryLabel(scope));
      return;
    }
    case "validation": {
      const status = typeof payload.status === "string" ? payload.status : "";
      if (status) appendProgress(threadID, progressValidationLabel(status));
      return;
    }
    case "section": {
      flushStreamDelta(threadID);
      const data = payload as unknown as AnalysisSection;
      updateThread(threadID, (thread) => {
        const sections = normalizeThreadSections(thread.sections);
        const last = sections[sections.length - 1];
        const incoming = assistantSection(data.title, data.markdown);
        if (last?.role === "assistant" && !last.markdown.trim()) {
          return { ...thread, sections: [...sections.slice(0, -1), incoming] };
        }
        return { ...thread, sections: [...sections, incoming] };
      });
      scrollArticleToBottom();
      return;
    }
    case "delta": {
      const text = event.text || (typeof payload.text === "string" ? payload.text : "");
      queueStreamDelta(threadID, text, seq);
      return;
    }
    case "done": {
      flushStreamDelta(threadID);
      updateThread(threadID, (thread) => ({ ...thread, status: "done", sections: markLastAssistantStatus(thread.sections, "final") }));
      clearLiveRun(threadID);
      void refreshHistory();
      return;
    }
    case "error": {
      flushStreamDelta(threadID);
      const message = typeof payload.error === "string"
        ? payload.error
        : event.text || (typeof payload.text === "string" ? payload.text : "Analysis run error");
      appendProgress(threadID, message);
      updateThread(threadID, (thread) => ({ ...thread, status: "error", sections: markLastAssistantStatus(thread.sections, "error") }));
      clearLiveRun(threadID);
      if (isRecoverableChartError(message) && recoverChart) {
        void recoverChart()
          .then(() => appendProgress(threadID, "Đã khôi phục lá số. Bấm lại nút luận giải để chạy lại agent."))
          .catch(() => appendProgress(threadID, "Không khôi phục được lá số. Kiểm tra API hoặc refresh trang."));
      }
      return;
    }
    default:
      return;
    }
  }, [appendProgress, clearLiveRun, flushStreamDelta, recoverChart, queueStreamDelta, recordRunSeq, refreshHistory, scrollArticleToBottom, updateThread]);

  const openRunPollForThread = useCallback((threadID: string, runID: string, afterSeq = 0) => {
    pollTokenRef.current += 1;
    if (pollTimerRef.current !== null) {
      window.clearTimeout(pollTimerRef.current);
      pollTimerRef.current = null;
    }
    const token = pollTokenRef.current;
    streamThreadRef.current = threadID;
    setStreamThreadID(threadID);
    updateThread(threadID, (thread) => ({
      ...thread,
      runId: runID,
      lastSeq: thread.runId === runID ? Math.max(thread.lastSeq ?? 0, afterSeq) : afterSeq,
      status: "running",
    }));
    const poll = async (cursor: number) => {
      if (pollTokenRef.current !== token || streamThreadRef.current !== threadID) return;
      try {
        let nextSeq = cursor;
        let lastStatus: AnalysisRunStatus = "running";
        let lastError = "";
        let hasMore = false;
        do {
          const page = await getAnalysisRunEvents(runID, nextSeq, RUN_EVENT_PAGE_LIMIT);
          if (pollTokenRef.current !== token || streamThreadRef.current !== threadID) return;
          for (const event of page.events) {
            applyRunEvent(threadID, event);
            if (pollTokenRef.current !== token || streamThreadRef.current !== threadID) return;
          }
          nextSeq = Math.max(nextSeq, page.next_seq);
          lastStatus = page.run.status;
          lastError = page.run.error;
          hasMore = page.has_more && page.events.length > 0;
        } while (hasMore);
        applyRunStatus(threadID, runID, lastStatus, lastError);
        if (pollTokenRef.current !== token || streamThreadRef.current !== threadID) return;
        const delay = hasMore ? RUN_EVENT_FAST_POLL_MS : document.hidden ? RUN_EVENT_HIDDEN_POLL_MS : RUN_EVENT_VISIBLE_POLL_MS;
        pollTimerRef.current = window.setTimeout(() => { void poll(nextSeq); }, delay);
      } catch (err) {
        if (pollTokenRef.current !== token || streamThreadRef.current !== threadID) return;
        appendProgress(threadID, err instanceof Error ? err.message : "Không tải được tiến trình luận giải.");
        updateThread(threadID, (thread) => ({ ...thread, status: "interrupted", progressOpen: true }));
        clearLiveRun(threadID);
      }
    };
    void poll(afterSeq);
  }, [appendProgress, applyRunEvent, applyRunStatus, clearLiveRun, updateThread]);

  const startDurableAnalysis = useCallback((threadID: string, input: CreateAnalysisRunInput) => {
    if (!chartId || chartId === "sample" || streamThreadRef.current) return;
    streamThreadRef.current = threadID;
    setStreamThreadID(threadID);
    appendProgress(threadID, "Đang tạo phiên agent bền vững…");
    void ensureDurableRunInput(threadID, input)
      .then((durableInput) => createAnalysisRun(chartId, durableInput))
      .then((res) => {
        if (streamThreadRef.current !== threadID) return;
        appendProgress(threadID, res.run.status === "done" ? "Đang phát lại kết quả đã lưu…" : "Đã tạo phiên agent; đang tải tiến trình…");
        updateThread(threadID, (thread) => ({
          ...attachAssistantMessage(thread, res.run.assistant_message_id),
          conversationID: res.run.conversation_id || thread.conversationID,
        }));
        openRunPollForThread(threadID, res.run.id, 0);
      })
      .catch((err) => {
        if (streamThreadRef.current !== threadID) return;
        clearLiveRun(threadID);
        const message = err instanceof Error ? err.message : "Không tạo được phiên agent.";
        appendProgress(threadID, message);
        updateThread(threadID, (thread) => ({ ...thread, status: "error", progressOpen: true }));
      });
  }, [appendProgress, chartId, clearLiveRun, ensureDurableRunInput, openRunPollForThread, updateThread]);

  useEffect(() => {
    if (!chartId || chartId === "sample" || workspaceHydratedRef.current !== chartId || streamThreadRef.current) return;
    const reconnectable = threads.find((thread) => (thread.status === "running" || thread.status === "interrupted") && thread.runId);
    if (!reconnectable?.runId) return;
    const runID = reconnectable.runId;
    const id = setTimeout(() => {
      if (streamThreadRef.current) return;
      appendProgress(reconnectable.id, "Đang nối lại phiên luận giải từ tiến trình đã lưu…");
      openRunPollForThread(reconnectable.id, runID, reconnectable.lastSeq ?? 0);
    }, 0);
    return () => clearTimeout(id);
  }, [appendProgress, chartId, openRunPollForThread, threads]);

  const startAnalysis = useCallback((target: AnalysisTarget) => {
    if (isAnalyzing || streamThreadRef.current) return;
    autoFollowArticleRef.current = true;
    const title = "Luận giải toàn lá số";
    const entity = "chart";
    const question = "Luận giải toàn lá số.";
    const subtitle = "Toàn lá số · Nguyên cục";

    if (!chartId || chartId === "sample") {
      // Stub for offline/sample mode
      const threadID = createThread({
        title,
        subtitle,
        target,
        focusCell: null,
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
          sections: [assistantSection(
            title,
            "Đây là chế độ xem mẫu — kết nối API/OpenCode để xem luận giải toàn lá số trực tiếp.",
          )],
        }));
      }, 2000);
      return;
    }

    const threadID = createThread({
      title,
      subtitle,
      target,
      focusCell: null,
      entityAddr: entity,
    });

    startDurableAnalysis(threadID, {
      scope: "reading",
      entity,
      question,
      topic: "general",
    });
  }, [isAnalyzing, chartId, createThread, updateThread, startDurableAnalysis]);

  const handleAsk = useCallback(() => {
    if (isAnalyzing || streamThreadRef.current || !hasPersistedChartSummary) return;
    const question = askInput.trim();
    if (!question) return;
    setActiveTab("current");
    const target: AnalysisTarget = activeThread?.target ?? "chart";
    const entity = activeThread?.entityAddr ?? "chart";
    const focusCell = (target === "palace" || target === "phi_hoa" || target === "pattern") ? activeThread?.focusCell ?? null : null;
    const analysisYear = yearForQuestion(question, viewYear);
    const analysisMonth = analysisYear && viewMonth > 0 ? viewMonth : undefined;
    const subtitle = analysisSubtitle(focusCell ? focusCell.role : "Toàn lá số", analysisYear, analysisMonth);
    const continueThreadID = activeThread?.id ?? null;
    if (!chartId || chartId === "sample") {
      if (continueThreadID) {
        appendFollowUpTurn(continueThreadID, question, "*(Chức năng hỏi đáp cần API/OpenCode đang chạy.)*", "done");
      } else {
        createThread({
          title: question,
          subtitle,
          target,
          focusCell,
          sections: [userSection(question), assistantSection(question, "*(Chức năng hỏi đáp cần API/OpenCode đang chạy.)*")],
          status: "done",
          source: "live",
          entityAddr: entity,
        });
      }
      setAskInput("");
      return;
    }

    const threadID = continueThreadID ?? createThread({
      title: question,
      subtitle,
      target,
      focusCell,
      sections: [userSection(question), assistantSection(question)],
      entityAddr: entity,
    });
    const runQuestion = continueThreadID && activeThread
      ? followUpRunQuestion(activeThread, question)
      : question;
    if (continueThreadID) appendFollowUpTurn(continueThreadID, question);
    setAskInput("");

    const topic = topicForCell(focusCell, question);
    startDurableAnalysis(threadID, {
      scope: "reading",
      entity,
      time: analysisRunTime(analysisYear, analysisMonth),
      question: runQuestion,
      topic,
    });
  }, [isAnalyzing, hasPersistedChartSummary, askInput, chartId, activeThread, viewYear, viewMonth, createThread, appendFollowUpTurn, startDurableAnalysis]);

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
      sections: [assistantSection(title, section.markdown)],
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
  }, [board]);

  const closeThread = useCallback((threadID: string) => {
    if (streamThreadRef.current === threadID) {
      clearLiveRun(threadID);
    }
    const nextActive = threads.find((thread) => thread.id !== threadID)?.id ?? null;
    setThreads((prev) => prev.filter((thread) => thread.id !== threadID));
    setActiveThreadID((current) => (current === threadID ? nextActive : current));
  }, [clearLiveRun, threads]);

  const currentAnalysisCell = activeThread?.target === "chart"
    ? null
    : activeThread?.focusCell ?? null;

  return (
    <div className="pane pane-chat">
      <AgentWorkspace
        activeTab={activeTab}
        activeThread={activeThread}
        activeThreadID={effectiveActiveThreadID}
        articleRef={articleRef}
        askDisabled={askDisabled}
        askFocusToken={askFocusToken}
        askInput={askInput}
        agentBusy={agentBusy}
        hasPersistedChartSummary={hasPersistedChartSummary}
        historyError={historyError}
        historyLoading={historyLoading}
        historySections={historySections}
        onAsk={handleAsk}
        onAnalyzeChart={() => startAnalysis("chart")}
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
        targetCell={currentAnalysisCell}
        threads={threads}
      />
    </div>
  );
}

function AgentWorkspace({
  activeTab,
  activeThread,
  activeThreadID,
  articleRef,
  askDisabled,
  askFocusToken,
  askInput,
  agentBusy,
  hasPersistedChartSummary,
  historyError,
  historyLoading,
  historySections,
  onAsk,
  onAnalyzeChart,
  onCloseThread,
  onArticleScroll,
  onOpenHistory,
  onRefClick,
  onRefreshHistory,
  onSelectThread,
  onTabChange,
  onToggleProgress,
  onUpdateAskInput,
  targetCell,
  threads,
}: {
  activeTab: WorkspaceTab;
  activeThread: AgentThread | null;
  activeThreadID: string | null;
  articleRef: RefObject<HTMLDivElement | null>;
  askDisabled: boolean;
  askFocusToken: number;
  askInput: string;
  agentBusy: boolean;
  hasPersistedChartSummary: boolean;
  historyError: string | null;
  historyLoading: boolean;
  historySections: AnalysisSectionDTO[];
  onAsk: () => void;
  onAnalyzeChart: () => void;
  onCloseThread: (threadID: string) => void;
  onArticleScroll: () => void;
  onOpenHistory: (section: AnalysisSectionDTO) => void;
  onRefClick?: (roleName: string) => void;
  onRefreshHistory: () => void | Promise<void>;
  onSelectThread: (threadID: string) => void;
  onTabChange: (tab: WorkspaceTab) => void;
  onToggleProgress: (threadID: string) => void;
  onUpdateAskInput: (value: string) => void;
  targetCell: CellDTO | null;
  threads: AgentThread[];
}) {
  const askInputRef = useRef<HTMLInputElement>(null);
  const running = activeThread?.status === "running";
  const title = activeThread?.title ?? "Agent Workspace";
  const subtitle = activeThread?.subtitle ?? (targetCell ? `${targetCell.role} · Nguyên cục` : "Toàn lá số · Nguyên cục");
  const articleHeadings = activeTab === "current" && activeThread ? extractArticleHeadings(activeThread) : [];

  useEffect(() => {
    if (activeTab !== "current") return;
    const frame = requestAnimationFrame(() => askInputRef.current?.focus());
    return () => cancelAnimationFrame(frame);
  }, [activeTab, askFocusToken]);

  const scrollToHeading = (id: string) => {
    const target = articleRef.current?.querySelector<HTMLElement>(`[data-heading-id="${id}"]`);
    target?.scrollIntoView({ behavior: "smooth", block: "start" });
  };

  const handleAskSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (askDisabled || !askInput.trim()) return;
    onAsk();
  };

  return (
    <section className="agent-window agent-window-page">
      <header className="agent-window-head">
        <div>
          <span>Agent Workspace</span>
          <h2>{title}</h2>
          <small>{subtitle}</small>
        </div>
        <div className="agent-window-actions">
          <button className={activeTab === "current" ? "on" : ""} type="button" onClick={() => onTabChange("current")}>Đang mở</button>
          <button className={activeTab === "history" ? "on" : ""} type="button" onClick={() => onTabChange("history")}>Lịch sử {historySections.length > 0 ? historySections.length : ""}</button>
        </div>
      </header>

      <div className={`agent-window-grid${articleHeadings.length > 0 ? " has-side" : ""}`}>
        {articleHeadings.length > 0 && <ArticleSectionNav headings={articleHeadings} onSelect={scrollToHeading} />}
        <main className="agent-workspace-main">
          {activeTab === "history" ? (
            <HistoryPanel sections={historySections} loading={historyLoading} error={historyError} onRefresh={onRefreshHistory} onOpenSection={onOpenHistory} />
          ) : activeThread ? (
            <div className="agent-reading-shell">
              <AgentThreadTabs threads={threads} activeThreadID={activeThreadID} onSelect={onSelectThread} onClose={onCloseThread} />
              <AgentProgress
                status={activeThread.status}
                steps={activeThread.progressSteps}
                memory={activeThread.memoryProgress}
                open={activeThread.progressOpen}
                onToggle={() => onToggleProgress(activeThread.id)}
              />
              <div className="agent-article" ref={articleRef} onScroll={onArticleScroll}>
                {activeThread.sections.map((section, i) => (
                  <AgentMarkdown key={i} section={section} sectionIndex={i} running={running} onRefClick={onRefClick} />
                ))}
              </div>
            </div>
          ) : (
            <div className="agent-empty large">
              <span>Chưa có bài luận</span>
              <p>Chạy tổng luận toàn lá số hoặc mở lịch sử để xem bài trong workspace rộng.</p>
              <button className="analyze analyze-primary" type="button" onClick={onAnalyzeChart} disabled={agentBusy}>
                {agentBusy ? "⟳ Đang luận giải…" : "◎ Luận giải toàn lá số"}
              </button>
            </div>
          )}
        </main>
      </div>

      <form className="agent-ask" onSubmit={handleAskSubmit}>
        <input
          ref={askInputRef}
          placeholder={hasPersistedChartSummary ? "Hỏi tiếp về lá số, cung, vận hoặc cách cục…" : "Chạy tổng luận toàn lá số trước…"}
          value={askInput}
          disabled={askDisabled}
          onChange={(event) => onUpdateAskInput(event.target.value)}
        />
        <button type="submit" disabled={askDisabled || !askInput.trim()}>Gửi</button>
      </form>
    </section>
  );
}

function ArticleSectionNav({ headings, onSelect }: {
  headings: ArticleHeading[];
  onSelect: (id: string) => void;
}) {
  return (
    <aside className="agent-workspace-side" aria-label="Mục lục bài luận">
      <div className="agent-side-block">
        <div className="agent-side-title">
          <span>Mục lục</span>
          <b>{headings.length}</b>
        </div>
        <nav className="agent-section-nav">
          {headings.map((heading) => (
            <button
              key={heading.id}
              className={`agent-section-link level-${heading.level}`}
              type="button"
              onClick={() => onSelect(heading.id)}
            >
              {heading.text}
            </button>
          ))}
        </nav>
      </div>
    </aside>
  );
}

function AgentMarkdown({ section, sectionIndex, running, onRefClick }: {
  section: AnalysisSection;
  sectionIndex: number;
  running: boolean;
  onRefClick?: (roleName: string) => void;
}) {
  const role = section.role === "user" ? "user" : "assistant";
  const markdown = section.markdown || (running ? "_Đang nhận dữ liệu từ agent…_" : section.title);
  return (
    <section className={`agent-message ${role}`}>
      <div className="agent-message-label">{role === "user" ? "Bạn" : "Agent"}</div>
      <div className="agent-message-body">
        {running ? (
          <SmoothStreamText
            markdown={markdown}
            active={running}
            headingPrefix={role === "assistant" ? articleHeadingPrefix(sectionIndex) : undefined}
            onRefClick={onRefClick}
          />
        ) : (
          <MarkdownView
            markdown={markdown}
            headingPrefix={role === "assistant" ? articleHeadingPrefix(sectionIndex) : undefined}
            onRefClick={onRefClick}
          />
        )}
      </div>
    </section>
  );
}

export function MarkdownView({ markdown, headingPrefix, onRefClick }: {
  markdown: string;
  headingPrefix?: string;
  onRefClick?: (roleName: string) => void;
}) {
  const normalizedMarkdown = normalizeStreamedMarkdown(markdown);
  const headingIDsByLine = headingPrefix ? markdownHeadingIDsByLine(normalizedMarkdown, headingPrefix) : null;
  const renderHeading = (level: ArticleHeading["level"], children: ReactNode, id?: string) => {
    const Tag = `h${level}` as "h1" | "h2" | "h3";
    return <Tag id={id} data-heading-id={id}>{children}</Tag>;
  };

  return (
    <ReactMarkdown
      remarkPlugins={[remarkGfm]}
      components={{
        h1: ({ node, children }) => renderHeading(1, children, headingIDForNode(headingIDsByLine, node)),
        h2: ({ node, children }) => renderHeading(2, children, headingIDForNode(headingIDsByLine, node)),
        h3: ({ node, children }) => renderHeading(3, children, headingIDForNode(headingIDsByLine, node)),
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
      {normalizedMarkdown}
    </ReactMarkdown>
  );
}

function markdownHeadingIDsByLine(markdown: string, prefix: string): Map<number, string> {
  const ids = new Map<number, string>();
  let headingIndex = 0;
  markdown.split(/\r?\n/).forEach((line, index) => {
    if (!/^(#{1,3})\s+(.+?)\s*#*\s*$/.test(line.trim())) return;
    ids.set(index + 1, articleHeadingID(prefix, headingIndex));
    headingIndex += 1;
  });
  return ids;
}

function headingIDForNode(idsByLine: Map<number, string> | null, node: unknown): string | undefined {
  if (!idsByLine || !node || typeof node !== "object") return undefined;
  const position = (node as { position?: { start?: { line?: number } } }).position;
  const line = position?.start?.line;
  return typeof line === "number" ? idsByLine.get(line) : undefined;
}

function extractArticleHeadings(thread: AgentThread): ArticleHeading[] {
  const headings: ArticleHeading[] = [];
  thread.sections.forEach((section, sectionIndex) => {
    if (section.role === "user") return;
    let headingIndex = 0;
    for (const line of section.markdown.split(/\r?\n/)) {
      const match = /^(#{1,3})\s+(.+?)\s*#*\s*$/.exec(line.trim());
      if (!match) continue;
      const id = articleHeadingID(articleHeadingPrefix(sectionIndex), headingIndex);
      headingIndex += 1;
      const text = stripInlineMarkdown(match[2]);
      if (!text) continue;
      headings.push({
        id,
        level: match[1].length as ArticleHeading["level"],
        text,
      });
    }
  });
  return headings;
}

function articleHeadingPrefix(sectionIndex: number): string {
  return `agent-heading-${sectionIndex}`;
}

function articleHeadingID(prefix: string, headingIndex: number): string {
  return `${prefix}-${headingIndex}`;
}

function stripInlineMarkdown(value: string): string {
  return value
    .replace(/\[([^\]]+)]\([^)]+\)/g, "$1")
    .replace(/[`*_~]/g, "")
    .replace(/<[^>]+>/g, "")
    .trim();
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
  const stepLines = progressDisplayLines(steps);
  const latest = stepLines[stepLines.length - 1] ?? statusLabel(status).detail;
  const memoryTotal = memory.reused + memory.updated + memory.error;
  const visibleSteps = stepLines.slice(-40);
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

function progressDisplayLines(steps: string[]): string[] {
  return steps.flatMap((step) => step
    .split(/\r?\n/)
    .map((line) => line.trim())
    .filter(Boolean));
}

function attachAssistantMessage(thread: AgentThread, messageId: string): AgentThread {
  if (!messageId) return thread;
  const sections = normalizeThreadSections(thread.sections);
  for (let index = sections.length - 1; index >= 0; index -= 1) {
    if (sections[index].role !== "assistant") continue;
    const next = [...sections];
    next[index] = { ...next[index], messageId, status: "pending" };
    return { ...thread, sections: next };
  }
  return { ...thread, sections: [...sections, assistantSection(thread.title, "", messageId, "pending")] };
}

function markLastAssistantStatus(sections: AnalysisSection[], status: AnalysisSection["status"]): AnalysisSection[] {
  const normalized = normalizeThreadSections(sections);
  for (let index = normalized.length - 1; index >= 0; index -= 1) {
    if (normalized[index].role !== "assistant") continue;
    const next = [...normalized];
    next[index] = { ...next[index], status };
    return next;
  }
  return normalized;
}

function visibleQuestionForRun(question?: string): string {
  const clean = (question ?? "").trim();
  if (!clean) return "";
  const followUpMarker = "Câu hỏi mới của người dùng:";
  const followUpIndex = clean.lastIndexOf(followUpMarker);
  if (followUpIndex >= 0) return clean.slice(followUpIndex + followUpMarker.length).trim();
  const contextIndex = clean.search(/\n\s*Bối cảnh deterministic từ giao diện:/i);
  const evidenceIndex = clean.search(/\n\s*Bằng chứng rút gọn:/i);
  const cutAt = [contextIndex, evidenceIndex].filter((index) => index >= 0).sort((a, b) => a - b)[0];
  const visible = (cutAt >= 0 ? clean.slice(0, cutAt) : clean).trim();
  if (visible.length <= 420) return visible;
  return `${visible.slice(0, 420).trim()}…`;
}

function followUpRunQuestion(thread: AgentThread, question: string): string {
  const transcript = compactTranscript(thread.sections);
  return [
    "[follow_up]",
    "Yêu cầu tiếp nối trong cùng một thread. Không mở bài luận mới nếu không cần; trả lời trực tiếp câu hỏi mới, dùng bối cảnh hội thoại gần nhất bên dưới.",
    transcript ? `Hội thoại gần nhất:\n${transcript}` : "Hội thoại gần nhất: chưa có nội dung lưu trong client.",
    `Câu hỏi mới của người dùng: ${question}`,
  ].join("\n\n");
}

function compactTranscript(sections: AnalysisSection[]): string {
  return normalizeThreadSections(sections)
    .slice(-6)
    .map((section) => {
      const role = section.role === "user" ? "User" : "Assistant";
      const body = truncateForPrompt(section.markdown || section.title, 900);
      return body ? `${role}: ${body}` : "";
    })
    .filter(Boolean)
    .join("\n---\n");
}

function truncateForPrompt(value: string, maxChars: number): string {
  const text = value.replace(/\s+/g, " ").trim();
  if (text.length <= maxChars) return text;
  return `${text.slice(0, maxChars).trim()}…`;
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
      <small>Lưu từ API storage theo tài khoản và lá số đang xem.</small>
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

function slugify(value: string): string {
  return value
    .toLocaleLowerCase("vi-VN")
    .normalize("NFD")
    .replace(/[̀-ͯ]/g, "")
    .replace(/đ/g, "d")
    .replace(/[^a-z0-9]+/g, "_")
    .replace(/^_+|_+$/g, "") || "pattern";
}

function isRecoverableChartError(message: string): boolean {
  return /chart not found|invalid byte sequence/i.test(message);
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
