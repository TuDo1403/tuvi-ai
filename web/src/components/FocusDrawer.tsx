"use client";

import { useCallback, useDeferredValue, useEffect, useMemo, useRef, useState, type FormEvent, type ReactNode, type RefObject } from "react";
import ReactMarkdown from "react-markdown";
import remarkGfm from "remark-gfm";
import { createAnalysisConversation, createAnalysisMessage, createAnalysisRun, getAnalysisConversations, getAnalysisMessages, getAnalysisRunEvents } from "@/lib/api";
import { useGraph } from "@/lib/hooks";
import { elementColor, transformClass, transformShortLabel } from "@/lib/elements";
import { normalizeStreamedMarkdown } from "@/lib/markdown";
import { progressMemoryLabel, progressStateLabel, progressToolLabel, progressValidationLabel } from "@/lib/progress";
import type { AnalysisConversationDTO, AnalysisMessageDTO, AnalysisRunEventDTO, AnalysisRunStatus, AnalysisSectionDTO, BoardDTO, CellDTO, CreateAnalysisRunInput, GraphNodeDTO, PhiHoaDTO, StarDTO } from "@/lib/types";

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
  role?: "assistant" | "user";
  messageId?: string;
  status?: "pending" | "final" | "error";
}

interface ArticleHeading {
  id: string;
  level: 1 | 2 | 3;
  text: string;
  group: string;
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
const STREAM_REVEAL_BASE_CPS = 520;
const STREAM_REVEAL_FAST_CPS = 1100;
const STREAM_REVEAL_CATCHUP_CPS = 2200;
const STREAM_MARKDOWN_RENDER_MS = 72;
const INTERRUPTED_STEP = "Phiên luận giải bị ngắt do refresh. Nếu hệ thống đã kịp lưu kết quả, tab này sẽ tự đồng bộ từ lịch sử.";
const RECONNECT_STEP = "Đang nối lại phiên luận giải đã lưu sau refresh.";

interface AccumulatedStreamText {
  text: string;
  seq: number;
}

interface LiveStreamView {
  push: (text: string) => void;
}

function formatLiveStreamText(text: string): string {
  return text
    .replace(/\r\n/g, "\n")
    .replace(/([.!?])(?=\p{Lu})/gu, "$1\n")
    .replace(/([.!?])(?=[A-ZÀ-Ỵ])/g, "$1\n")
    .replace(/[ \t]+\n/g, "\n")
    .replace(/\n{3,}/g, "\n\n");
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
        const normalized = { ...thread, sections: normalizeThreadSections(thread.sections) };
        if ((normalized.status === "running" || normalized.status === "interrupted") && normalized.runId) {
          return reconnectingThread(threadForStorage(normalized));
        }
        if (normalized.status === "running") return interruptedThread(threadForStorage(normalized));
        return normalized;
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
    const threads = payload.threads.slice(0, MAX_STORED_AGENT_THREADS).map(threadForStorage);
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

function threadForStorage(thread: AgentThread): AgentThread {
  if (thread.status !== "running" && thread.status !== "interrupted") return thread;
  return {
    ...thread,
    lastSeq: 0,
    progressSteps: [],
    memoryProgress: { reused: 0, updated: 0, error: 0 },
    sections: thread.sections.map((section) => (
      section.role === "assistant"
        ? { ...section, markdown: "" }
        : section
    )),
  };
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

export function FocusDrawer({ cell, board, selectedStar, chartId, viewYear, viewMonth, onRefClick, onRecoverChart }: FocusDrawerProps) {
  const [threads, setThreads] = useState<AgentThread[]>([]);
  const [activeThreadID, setActiveThreadID] = useState<string | null>(null);
  const [activeTab, setActiveTab] = useState<WorkspaceTab>("current");
  const [workspaceOpen, setWorkspaceOpen] = useState(false);
  const [historySections, setHistorySections] = useState<AnalysisSectionDTO[]>([]);
  const [historyLoading, setHistoryLoading] = useState(false);
  const [historyError, setHistoryError] = useState<string | null>(null);
  const [streamThreadID, setStreamThreadID] = useState<string | null>(null);
  const [askFocusToken, setAskFocusToken] = useState(0);
  const pollTimerRef = useRef<number | null>(null);
  const pollTokenRef = useRef(0);
  const streamThreadRef = useRef<string | null>(null);
  const threadSeqRef = useRef(0);
  const [askInput, setAskInput] = useState("");
  const bodyRef = useRef<HTMLDivElement>(null);
  const articleRef = useRef<HTMLDivElement>(null);
  const autoFollowArticleRef = useRef(true);
  const workspaceHydratedRef = useRef<string | null>(null);
  const conversationHydratedRef = useRef<string | null>(null);
  const streamTextRef = useRef<Map<string, AccumulatedStreamText>>(new Map());
  const liveStreamViewsRef = useRef<Map<string, LiveStreamView>>(new Map());
  const threadDraftsRef = useRef<Map<string, AgentThread>>(new Map());

  // Restore analysis workspace only when the chart changes. Navigating
  // palaces/stars should not wipe the current agent conversation.
  useEffect(() => {
    pollTokenRef.current += 1;
    if (pollTimerRef.current !== null) {
      window.clearTimeout(pollTimerRef.current);
      pollTimerRef.current = null;
    }
    streamTextRef.current.clear();
    liveStreamViewsRef.current.clear();
    workspaceHydratedRef.current = null;
    conversationHydratedRef.current = null;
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
        activeThreadID: activeThreadID && threads.some((thread) => thread.id === activeThreadID) ? activeThreadID : threads[0]?.id ?? null,
        activeTab,
        workspaceOpen,
        askInput,
        threads,
      });
    }, 0);
    return () => clearTimeout(id);
  }, [chartId, threads, activeThreadID, activeTab, workspaceOpen, askInput]);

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

  const activeCell = selectedStar?.cell ?? cell;
  const effectiveActiveThreadID = activeThreadID && threads.some((thread) => thread.id === activeThreadID)
    ? activeThreadID
    : threads[0]?.id ?? null;
  const activeThread = threads.find((thread) => thread.id === effectiveActiveThreadID) ?? null;
  const isAnalyzing = threads.some((thread) => thread.status === "running");
  const agentBusy = isAnalyzing || streamThreadID !== null;
  const hasPersistedChartSummary = chartId === "sample" || (!!chartId && historySections.some(isPersistedChartSummary));
  const summaryGateMessage = historyLoading
    ? "Đang kiểm tra tổng luận đã lưu…"
    : "Cần chạy và lưu “Luận giải toàn lá số” trước.";
  const detailAnalysisDisabled = agentBusy || !hasPersistedChartSummary;
  const detailAnalysisDisabledReason = agentBusy ? "Phiên luận giải đang chạy" : summaryGateMessage;
  const askDisabled = agentBusy || !hasPersistedChartSummary;
  const openAskComposer = useCallback(() => {
    setWorkspaceOpen(true);
    setActiveTab("current");
    setAskFocusToken((token) => token + 1);
  }, []);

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
      if (isRecoverableChartError(message) && onRecoverChart) {
        try {
          const recoveredID = await onRecoverChart();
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

  const hydrateCompletedThreadFromConversation = useCallback(async (threadID: string) => {
    const thread = threads.find((item) => item.id === threadID);
    if (!thread?.conversationID) return;
    const messages = await getAnalysisMessages(thread.conversationID, MAX_HYDRATED_MESSAGES);
    const sections = messages.messages
      .map((message) => sectionFromMessage(message, thread.title))
      .filter((section): section is AnalysisSection => section !== null);
    const finalSections = normalizeThreadSections(sections);
    if (finalSections.length === 0) return;
    updateThread(threadID, (item) => ({
      ...item,
      status: statusFromMessages(messages.messages),
      sections: finalSections,
    }));
  }, [threads, updateThread]);

  const recordRunSeq = useCallback((threadID: string, seq: number) => {
    if (seq <= 0) return;
    updateThread(threadID, (thread) => ({
      ...thread,
      lastSeq: Math.max(thread.lastSeq ?? 0, seq),
    }));
  }, [updateThread]);

  const consumeStreamText = useCallback((threadID: string): AccumulatedStreamText => {
    const entry = streamTextRef.current.get(threadID) ?? { text: "", seq: 0 };
    streamTextRef.current.delete(threadID);
    return entry;
  }, []);

  const clearLiveRun = useCallback((threadID: string) => {
    pollTokenRef.current += 1;
    if (pollTimerRef.current !== null) {
      window.clearTimeout(pollTimerRef.current);
      pollTimerRef.current = null;
    }
    if (streamThreadRef.current === threadID) streamThreadRef.current = null;
    setStreamThreadID((current) => (current === threadID ? null : current));
  }, []);

  const applyRunStatus = useCallback((threadID: string, runID: string, status: AnalysisRunStatus, error?: string) => {
    if (status === "queued" || status === "running") return;
    const accumulated = consumeStreamText(threadID);
    clearLiveRun(threadID);
    if (status === "done") {
      updateThread(threadID, (thread) => {
        const sections = accumulated.text
          ? mergeStreamMarkdownIntoSections(thread, accumulated.text)
          : thread.sections;
        return {
          ...thread,
          lastSeq: Math.max(thread.lastSeq ?? 0, accumulated.seq),
          status: "done",
          sections: markLastAssistantStatus(sections, "final"),
        };
      });
      if (!accumulated.text) void hydrateCompletedThreadFromConversation(threadID);
      void refreshHistory();
      return;
    }
    const message = error?.trim() || `Phiên luận giải đã dừng: ${status}`;
    appendProgress(threadID, message);
    updateThread(threadID, (thread) => ({
      ...thread,
      status: status === "interrupted" ? "interrupted" : "error",
      progressOpen: true,
      runId: runID,
    }));
  }, [appendProgress, clearLiveRun, consumeStreamText, hydrateCompletedThreadFromConversation, refreshHistory, updateThread]);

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

  const registerLiveStreamView = useCallback((threadID: string, view: LiveStreamView | null) => {
    if (!view) {
      liveStreamViewsRef.current.delete(threadID);
      return;
    }
    liveStreamViewsRef.current.set(threadID, view);
    const existing = streamTextRef.current.get(threadID);
    if (existing?.text) view.push(existing.text);
  }, []);

  const queueStreamDelta = useCallback((threadID: string, text: string, seq: number) => {
    if (!text && seq <= 0) return;
    const entry = streamTextRef.current.get(threadID) ?? { text: "", seq: 0 };
    entry.text += text;
    entry.seq = Math.max(entry.seq, seq);
    streamTextRef.current.set(threadID, entry);
    if (text) {
      liveStreamViewsRef.current.get(threadID)?.push(text);
      scrollArticleToBottom();
    }
  }, [scrollArticleToBottom]);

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
      appendProgress(threadID, "Đang suy luận…");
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
      const accumulated = consumeStreamText(threadID);
      const data = payload as unknown as AnalysisSection;
      updateThread(threadID, (thread) => {
        const sections = normalizeThreadSections(thread.sections);
        const last = sections[sections.length - 1];
        const markdown = data.markdown || normalizeStreamedMarkdown(accumulated.text);
        const incoming = assistantSection(data.title, markdown);
        const lastSeq = Math.max(thread.lastSeq ?? 0, accumulated.seq);
        if (last?.role === "assistant" && !last.markdown.trim()) {
          return { ...thread, lastSeq, sections: [...sections.slice(0, -1), incoming] };
        }
        return { ...thread, lastSeq, sections: [...sections, incoming] };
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
      const accumulated = consumeStreamText(threadID);
      updateThread(threadID, (thread) => {
        const sections = accumulated.text
          ? mergeStreamMarkdownIntoSections(thread, accumulated.text)
          : thread.sections;
        return {
          ...thread,
          lastSeq: Math.max(thread.lastSeq ?? 0, accumulated.seq),
          status: "done",
          sections: markLastAssistantStatus(sections, "final"),
        };
      });
      clearLiveRun(threadID);
      if (!accumulated.text) void hydrateCompletedThreadFromConversation(threadID);
      void refreshHistory();
      return;
    }
    case "error": {
      consumeStreamText(threadID);
      const message = typeof payload.error === "string"
        ? payload.error
        : event.text || (typeof payload.text === "string" ? payload.text : "Analysis run error");
      appendProgress(threadID, message);
      updateThread(threadID, (thread) => ({ ...thread, status: "error", sections: markLastAssistantStatus(thread.sections, "error") }));
      clearLiveRun(threadID);
      if (isRecoverableChartError(message) && onRecoverChart) {
        void onRecoverChart()
          .then(() => appendProgress(threadID, "Đã khôi phục lá số. Bấm lại nút luận giải để chạy lại agent."))
          .catch(() => appendProgress(threadID, "Không khôi phục được lá số. Kiểm tra API hoặc refresh trang."));
      }
      return;
    }
    default:
      return;
    }
  }, [appendProgress, clearLiveRun, consumeStreamText, hydrateCompletedThreadFromConversation, onRecoverChart, queueStreamDelta, recordRunSeq, refreshHistory, scrollArticleToBottom, updateThread]);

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
    appendProgress(threadID, "Đang tạo phiên luận giải…");
    void ensureDurableRunInput(threadID, input)
      .then((durableInput) => createAnalysisRun(chartId, durableInput))
      .then((res) => {
        if (streamThreadRef.current !== threadID) return;
        appendProgress(threadID, res.run.status === "done" ? "Đang phát lại kết quả đã lưu…" : "Đã tạo phiên luận giải; đang tải tiến trình…");
        updateThread(threadID, (thread) => ({
          ...attachAssistantMessage(thread, res.run.assistant_message_id),
          conversationID: res.run.conversation_id || thread.conversationID,
        }));
        openRunPollForThread(threadID, res.run.id, 0);
      })
      .catch((err) => {
        if (streamThreadRef.current !== threadID) return;
        clearLiveRun(threadID);
        const message = err instanceof Error ? err.message : "Không tạo được phiên luận giải.";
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
    const isPalace = target === "palace";
    const title = isPalace && activeCell ? `Luận giải cung ${activeCell.role}` : "Luận giải toàn lá số";
    const entity = isPalace && activeCell ? `palace:${roleSlug(activeCell.role_id)}` : "chart";
    const question = isPalace && activeCell
      ? `Luận giải cung ${activeCell.role}.`
      : "Luận giải toàn lá số.";
    const subtitle = isPalace && activeCell ? `${activeCell.role} · Nguyên cục` : "Toàn lá số · Nguyên cục";

    if (isPalace && !hasPersistedChartSummary) {
      createThread({
        title,
        subtitle,
        target,
        focusCell: activeCell ?? null,
        sections: [assistantSection(title, `*${summaryGateMessage}*`)],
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
          sections: [assistantSection(
            title,
            isPalace
            ? `**${activeCell?.stars.filter((s) => s.class === "major" || s.order < 100).map((s) => s.name).join(", ") || "Vô chính diệu"}** tọa cung ${activeCell?.role}. Đây là chế độ xem mẫu — kết nối API để xem luận giải đầy đủ.`
            : "Đây là chế độ xem mẫu — kết nối API để xem luận giải toàn lá số trực tiếp.",
          )],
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
    startDurableAnalysis(threadID, {
      scope: "reading",
      entity,
      question,
    });
  }, [isAnalyzing, activeCell, hasPersistedChartSummary, chartId, createThread, updateThread, summaryGateMessage, startDurableAnalysis]);

  const startPatternAnalysis = useCallback((pattern: GraphNodeDTO) => {
    if (isAnalyzing || streamThreadRef.current) return;
    const title = `Luận giải cách cục ${pattern.pattern ?? pattern.label}`;
    const focusCell = activeCell ?? cellForPatternFocus(board, pattern);
    const focus = focusCell ? ` trong cung ${focusCell.role}` : "";
    const subtitle = analysisSubtitle(focusCell ? focusCell.role : "Cách cục");
    const question = `Luận giải cách cục ${pattern.pattern ?? pattern.label}${focus}. Hãy truy vấn lại core engine để xác định điều kiện lập cách/phá cách, cung trọng tâm, sao/cung liên quan, Tứ Hóa nếu có, rồi kết luận thực tế.`;

    if (!hasPersistedChartSummary) {
      createThread({
        title,
        subtitle,
        target: "pattern",
        pattern,
        focusCell: focusCell ?? null,
        sections: [assistantSection(title, `*${summaryGateMessage}*`)],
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
        sections: [assistantSection(title, "*(Luận giải cách cục cần API đang chạy.)*")],
        status: "done",
        source: "live",
        entityAddr: `pattern:${patternEntityID(pattern)}`,
      });
      return;
    }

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
      question,
    });
  }, [isAnalyzing, activeCell, board, hasPersistedChartSummary, chartId, createThread, summaryGateMessage, startDurableAnalysis]);

  const startPhiHoaAnalysis = useCallback((flights: PhiHoaDTO[], sourceCell: CellDTO) => {
    if (isAnalyzing || streamThreadRef.current || flights.length === 0) return;
    const entity = `phi_hoa:${roleSlug(sourceCell.role_id)}`;
    const title = `Luận giải Phi Hóa cung ${sourceCell.role}`;
    const subtitle = `${flights.length} tuyến · Nguyên cục`;
    const focusCell = sourceCell;
    const question = `Luận giải nhóm Phi Hóa nguyên cục xuất phát từ cung ${sourceCell.role}. Hãy truy vấn lại core engine để lấy đầy đủ tuyến Phi Hóa từ can cung này, cung nhập, sao nhận hóa, tam phương tứ chính, cách cục nguyên cục liên quan, rồi đánh giá điểm mạnh/yếu và khuyến nghị thực tế. Không luận Đại vận, Tiểu hạn, Lưu niên hoặc lưu tinh nếu câu hỏi không nêu thời gian.`;

    if (!hasPersistedChartSummary) {
      createThread({
        title,
        subtitle,
        target: "phi_hoa",
        focusCell,
        sections: [assistantSection(title, `*${summaryGateMessage}*`)],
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
        sections: [assistantSection(title, "*(Luận giải Phi Hóa cần API đang chạy.)*")],
        status: "done",
        source: "live",
        entityAddr: entity,
      });
      return;
    }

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
    });
  }, [isAnalyzing, hasPersistedChartSummary, chartId, createThread, summaryGateMessage, startDurableAnalysis]);

  const handleAsk = useCallback(() => {
    if (isAnalyzing || streamThreadRef.current || !hasPersistedChartSummary) return;
    const question = askInput.trim();
    if (!question) return;
    setActiveTab("current");
    const target: AnalysisTarget = activeThread?.target ?? "chart";
    const entity = activeThread?.entityAddr ?? "chart";
    const focusCell = (target === "palace" || target === "phi_hoa" || target === "pattern") ? activeThread?.focusCell ?? null : null;
    const subtitle = analysisSubtitle(focusCell ? focusCell.role : "Toàn lá số");
    const continueThreadID = activeThread?.id ?? null;
    if (!chartId || chartId === "sample") {
      if (continueThreadID) {
        appendFollowUpTurn(continueThreadID, question, "*(Chức năng hỏi đáp cần API đang chạy.)*", "done");
      } else {
        createThread({
          title: question,
          subtitle,
          target,
          focusCell,
          sections: [userSection(question), assistantSection(question, "*(Chức năng hỏi đáp cần API đang chạy.)*")],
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

    startDurableAnalysis(threadID, {
      scope: "reading",
      entity,
      question: runQuestion,
    });
  }, [isAnalyzing, hasPersistedChartSummary, askInput, chartId, activeThread, createThread, appendFollowUpTurn, startDurableAnalysis]);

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
    setWorkspaceOpen(true);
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
    : activeThread?.focusCell ?? activeCell;
  const agentWorkspace = workspaceOpen && (
    <AgentWorkspace
      activeTab={activeTab}
      activeThread={activeThread}
      activeThreadID={effectiveActiveThreadID}
      articleRef={articleRef}
      askDisabled={askDisabled}
      askFocusToken={askFocusToken}
      askInput={askInput}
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
      onRegisterLiveStreamView={registerLiveStreamView}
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
  );
  const mainAskButton = !workspaceOpen && <MainAskButton busy={agentBusy} count={threads.length} onOpen={openAskComposer} />;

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
                Mở Workspace luận giải{historySections.length > 0 ? ` · ${historySections.length}` : ""}
              </button>
            </div>
            <div className="inspector-empty">
              <span>Inspector</span>
              <p>Chọn một cung hoặc một sao trên lá số để xem pattern, Phi Hóa và ngữ cảnh. Luận giải agent sẽ mở trong lớp riêng.</p>
            </div>
          </div>
        </aside>
        {mainAskButton}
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
                {agentBusy ? "Đang luận giải…" : hasPersistedChartSummary ? "✦ Luận giải cung đang chọn" : "Cần tổng luận đã lưu"}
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
      {mainAskButton}
      {agentWorkspace}
    </>
  );
}

function MainAskButton({ busy, count, onOpen }: {
  busy: boolean;
  count: number;
  onOpen: () => void;
}) {
  return (
    <button className="main-agent-ask" type="button" onClick={onOpen} aria-label="Hỏi tiếp trong workspace">
      <span className={`main-agent-ask-dot${busy ? " on" : ""}`}>?</span>
      <span className="main-agent-ask-copy">Hỏi tiếp</span>
      {count > 0 && <span className="main-agent-ask-count">{count}</span>}
    </button>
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
  onRegisterLiveStreamView,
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
  onRegisterLiveStreamView: (threadID: string, view: LiveStreamView | null) => void;
  onSelectThread: (threadID: string) => void;
  onTabChange: (tab: WorkspaceTab) => void;
  onToggleProgress: (threadID: string) => void;
  onUpdateAskInput: (value: string) => void;
  targetCell: CellDTO | null;
  threads: AgentThread[];
}) {
  const askInputRef = useRef<HTMLInputElement>(null);
  const [liveHeadingsByThread, setLiveHeadingsByThread] = useState<Record<string, ArticleHeading[]>>({});
  const running = activeThread?.status === "running";
  const title = activeThread?.title ?? "Workspace luận giải";
  const subtitle = activeThread?.subtitle ?? (targetCell ? `${targetCell.role} · Nguyên cục` : "Toàn lá số · Nguyên cục");
  const articleHeadings = activeTab === "current" && activeThread
    ? [...extractArticleHeadings(activeThread), ...(liveHeadingsByThread[activeThread.id] ?? [])]
    : [];

  const updateLiveHeadings = useCallback((threadID: string, headings: ArticleHeading[]) => {
    setLiveHeadingsByThread((current) => {
      const currentHeadings = current[threadID] ?? [];
      if (articleHeadingSignature(currentHeadings) === articleHeadingSignature(headings)) return current;
      if (headings.length === 0) {
        const rest = { ...current };
        delete rest[threadID];
        return rest;
      }
      return { ...current, [threadID]: headings };
    });
  }, []);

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
    <div className="agent-layer" role="dialog" aria-modal="true" aria-label="Workspace luận giải">
      <button className="agent-backdrop" type="button" aria-label="Đóng workspace luận giải" onClick={onClose} />
      <section className="agent-window">
        <header className="agent-window-head">
          <div>
            <span>Workspace luận giải</span>
            <h2>{title}</h2>
            <small>{subtitle}</small>
          </div>
          <div className="agent-window-actions">
            <button className={activeTab === "current" ? "on" : ""} type="button" onClick={() => onTabChange("current")}>Đang mở</button>
            <button className={activeTab === "history" ? "on" : ""} type="button" onClick={() => onTabChange("history")}>Lịch sử {historySections.length > 0 ? historySections.length : ""}</button>
            <button type="button" onClick={onClose}>Đóng</button>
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
                    <AgentMarkdown
                      key={i}
                      section={section}
                      sectionIndex={i}
                      running={running}
                      threadID={activeThread.id}
                      onRefClick={onRefClick}
                      onLiveHeadingsChange={updateLiveHeadings}
                      onRegisterLiveStreamView={onRegisterLiveStreamView}
                    />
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
    </div>
  );
}

function ArticleSectionNav({ headings, onSelect }: {
  headings: ArticleHeading[];
  onSelect: (id: string) => void;
}) {
  const groups = groupArticleHeadings(headings);
  return (
    <aside className="agent-workspace-side" aria-label="Mục lục bài luận">
      <div className="agent-side-block">
        <div className="agent-side-title">
          <span>Mục lục</span>
          <b>{headings.length}</b>
        </div>
        <nav className="agent-section-nav">
          {groups.map((group) => (
            <div key={group.name} className="agent-section-group">
              <div className="agent-section-group-title">{group.name}</div>
              <div className="agent-section-group-links">
                {group.headings.map((heading) => (
                  <button
                    key={heading.id}
                    className={`agent-section-link level-${heading.level}`}
                    type="button"
                    onClick={() => onSelect(heading.id)}
                  >
                    {heading.text}
                  </button>
                ))}
              </div>
            </div>
          ))}
        </nav>
      </div>
    </aside>
  );
}

function AgentMarkdown({ section, sectionIndex, running, threadID, onRefClick, onLiveHeadingsChange, onRegisterLiveStreamView }: {
  section: AnalysisSection;
  sectionIndex: number;
  running: boolean;
  threadID: string;
  onRefClick?: (roleName: string) => void;
  onLiveHeadingsChange: (threadID: string, headings: ArticleHeading[]) => void;
  onRegisterLiveStreamView: (threadID: string, view: LiveStreamView | null) => void;
}) {
  const role = section.role === "user" ? "user" : "assistant";
  const markdown = section.markdown || (running ? "_Đang nhận dữ liệu từ agent…_" : section.title);
  const liveAssistant = running && role === "assistant" && section.status === "pending";
  const headingPrefix = role === "assistant" ? articleHeadingPrefix(sectionIndex) : undefined;
  return (
    <section className={`agent-message ${role}`}>
      <div className="agent-message-label">{role === "user" ? "Bạn" : "Agent"}</div>
      <div className="agent-message-body">
        {liveAssistant
          ? (
            <SmoothStreamText
              threadID={threadID}
              headingPrefix={headingPrefix}
              onRefClick={onRefClick}
              onLiveHeadingsChange={onLiveHeadingsChange}
              onRegister={onRegisterLiveStreamView}
            />
          )
          : (
            <MarkdownView
              markdown={markdown}
              headingPrefix={headingPrefix}
              onRefClick={onRefClick}
            />
          )}
      </div>
    </section>
  );
}

function SmoothStreamText({ threadID, headingPrefix, onRefClick, onLiveHeadingsChange, onRegister }: {
  threadID: string;
  headingPrefix?: string;
  onRefClick?: (roleName: string) => void;
  onLiveHeadingsChange: (threadID: string, headings: ArticleHeading[]) => void;
  onRegister: (threadID: string, view: LiveStreamView | null) => void;
}) {
  const [visibleMarkdown, setVisibleMarkdown] = useState("");
  const pendingRef = useRef("");
  const visibleRef = useRef(0);
  const frameRef = useRef<number | null>(null);
  const lastFrameRef = useRef(0);
  const lastRenderRef = useRef(0);
  const renderedRef = useRef("");
  const headingSignatureRef = useRef("");

  useEffect(() => {
    const publish = (text: string) => {
      const formatted = formatLiveStreamText(text);
      if (formatted === renderedRef.current) return;
      renderedRef.current = formatted;
      setVisibleMarkdown(formatted);
      if (headingPrefix) {
        const headings = extractMarkdownHeadings(formatted, headingPrefix, "Đang trả lời");
        const signature = articleHeadingSignature(headings);
        if (signature !== headingSignatureRef.current) {
          headingSignatureRef.current = signature;
          onLiveHeadingsChange(threadID, headings);
        }
      }
    };
    const reveal = (time: number) => {
      const text = pendingRef.current;
      const deltaMs = lastFrameRef.current ? Math.min(64, time - lastFrameRef.current) : 16;
      lastFrameRef.current = time;
      const backlog = text.length - visibleRef.current;
      const cps = backlog > 2400
        ? STREAM_REVEAL_CATCHUP_CPS
        : backlog > 700
          ? STREAM_REVEAL_FAST_CPS
          : STREAM_REVEAL_BASE_CPS;
      const count = Math.max(1, Math.floor((cps * deltaMs) / 1000));
      visibleRef.current = Math.min(text.length, visibleRef.current + count);
      const complete = visibleRef.current >= text.length;
      if (complete || time - lastRenderRef.current >= STREAM_MARKDOWN_RENDER_MS) {
        lastRenderRef.current = time;
        publish(text.slice(0, visibleRef.current));
      }
      if (visibleRef.current < text.length) {
        frameRef.current = requestAnimationFrame(reveal);
      } else {
        frameRef.current = null;
        lastFrameRef.current = 0;
      }
    };
    const schedule = () => {
      if (frameRef.current !== null) return;
      frameRef.current = requestAnimationFrame(reveal);
    };
    const view: LiveStreamView = {
      push: (text: string) => {
        if (!text) return;
        pendingRef.current += text;
        schedule();
      },
    };
    setVisibleMarkdown("");
    headingSignatureRef.current = "";
    onLiveHeadingsChange(threadID, []);
    onRegister(threadID, view);
    return () => {
      if (frameRef.current !== null) cancelAnimationFrame(frameRef.current);
      onLiveHeadingsChange(threadID, []);
      onRegister(threadID, null);
    };
  }, [headingPrefix, onLiveHeadingsChange, onRegister, threadID]);

  return (
    <div className="agent-stream" data-has-text={visibleMarkdown ? "true" : "false"} aria-live="polite">
      <div className="agent-stream-status">
        <span className="agent-stream-orbit" aria-hidden="true">
          <i />
          <i />
          <i />
        </span>
        <span>
          <b>Đang nhận luận giải</b>
          <small>Nội dung thật sẽ hiện dần khi agent gửi về.</small>
        </span>
      </div>
      <div className="agent-stream-markdown">
        {visibleMarkdown && <MarkdownView markdown={visibleMarkdown} headingPrefix={headingPrefix} onRefClick={onRefClick} />}
      </div>
    </div>
  );
}

function MarkdownView({ markdown, headingPrefix, onRefClick }: {
  markdown: string;
  headingPrefix?: string;
  onRefClick?: (roleName: string) => void;
}) {
  const deferredMarkdown = useDeferredValue(markdown);
  const normalizedMarkdown = useMemo(() => normalizeStreamedMarkdown(deferredMarkdown), [deferredMarkdown]);
  const headingIDsByLine = useMemo(
    () => (headingPrefix ? markdownHeadingIDsByLine(normalizedMarkdown, headingPrefix) : null),
    [headingPrefix, normalizedMarkdown],
  );
  const renderHeading = (level: ArticleHeading["level"], children: ReactNode, id?: string) => {
    const Tag = `h${level}` as "h1" | "h2" | "h3";
    return <Tag id={id} data-heading-id={id}>{children}</Tag>;
  };
  const renderParagraph = (children: ReactNode, id?: string) => (
    <p id={id} data-heading-id={id}>{children}</p>
  );

  return (
    <ReactMarkdown
      remarkPlugins={[remarkGfm]}
      components={{
        h1: ({ node, children }) => renderHeading(1, children, headingIDForNode(headingIDsByLine, node)),
        h2: ({ node, children }) => renderHeading(2, children, headingIDForNode(headingIDsByLine, node)),
        h3: ({ node, children }) => renderHeading(3, children, headingIDForNode(headingIDsByLine, node)),
        p: ({ node, children }) => renderParagraph(children, headingIDForNode(headingIDsByLine, node)),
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
    if (!parseMarkdownHeadingLine(line)) return;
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
    headings.push(...extractMarkdownHeadings(section.markdown, articleHeadingPrefix(sectionIndex), sectionNavGroupLabel(section, sectionIndex)));
  });
  return headings;
}

function extractMarkdownHeadings(markdown: string, prefix: string, group: string): ArticleHeading[] {
  const headings: ArticleHeading[] = [];
  let headingIndex = 0;
  for (const line of markdown.split(/\r?\n/)) {
    const parsed = parseMarkdownHeadingLine(line);
    if (!parsed) continue;
    const id = articleHeadingID(prefix, headingIndex);
    headingIndex += 1;
    const text = stripInlineMarkdown(parsed.text);
    if (!text) continue;
    headings.push({
      id,
      level: parsed.level,
      text,
      group,
    });
  }
  return headings;
}

function parseMarkdownHeadingLine(line: string): Pick<ArticleHeading, "level" | "text"> | null {
  const trimmed = line.trim();
  const hash = /^(#{1,3})\s+(.+?)\s*#*\s*$/.exec(trimmed);
  if (hash) return { level: hash[1].length as ArticleHeading["level"], text: hash[2] };

  const bold = /^(?:\*\*|__)([^*_#\n][^*_#\n]{1,96}?)(?:\*\*|__)\s*:?\s*$/.exec(trimmed);
  if (bold) return { level: 2, text: bold[1] };

  return null;
}

function articleHeadingSignature(headings: ArticleHeading[]): string {
  return headings.map((heading) => `${heading.id}\x1f${heading.level}\x1f${heading.text}\x1f${heading.group}`).join("\x1e");
}

function groupArticleHeadings(headings: ArticleHeading[]): Array<{ name: string; headings: ArticleHeading[] }> {
  const groups: Array<{ name: string; headings: ArticleHeading[] }> = [];
  for (const heading of headings) {
    const last = groups[groups.length - 1];
    if (last && last.name === heading.group) {
      last.headings.push(heading);
    } else {
      groups.push({ name: heading.group, headings: [heading] });
    }
  }
  return groups;
}

function sectionNavGroupLabel(section: AnalysisSection, sectionIndex: number): string {
  const title = stripInlineMarkdown(section.title).trim();
  if (title && title !== "Bạn hỏi" && title !== "Đang trả lời") return title;
  return `Câu trả lời ${sectionIndex + 1}`;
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

function mergeStreamMarkdownIntoSections(thread: AgentThread, text: string): AnalysisSection[] {
  const markdown = normalizeStreamedMarkdown(text);
  if (!markdown) return normalizeThreadSections(thread.sections);
  const sections = normalizeThreadSections(thread.sections.length === 0 ? [assistantSection(thread.title)] : thread.sections);
  const last = sections[sections.length - 1];
  if (last.role === "user") return [...sections, assistantSection(thread.title, markdown)];
  return [...sections.slice(0, -1), { ...last, markdown, role: "assistant" as const }];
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
      return { title: "Đang phân tích", detail: "Đang nhận dữ liệu luận giải…" };
    case "error":
      return { title: "Luận giải gặp lỗi", detail: "Phiên này đã dừng." };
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
      {sections.map((section) => (
        <HistoryCard key={historyThreadID(section)} section={section} onOpenSection={onOpenSection} />
      ))}
    </section>
  );
}

function HistoryCard({ section, onOpenSection }: {
  section: AnalysisSectionDTO;
  onOpenSection: (section: AnalysisSectionDTO) => void;
}) {
  const [open, setOpen] = useState(false);
  return (
    <details className="history-card" open={open} onToggle={(event) => setOpen(event.currentTarget.open)}>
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
      {open && (
        <div className="history-body">
          <button className="history-open" type="button" onClick={() => onOpenSection(section)}>
            Mở thành tab agent
          </button>
          <MarkdownView markdown={section.markdown} />
        </div>
      )}
    </details>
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
          {majorStars.map((s) => (
            <span key={s.id} style={{ color: elementColor(s.element) }}>
              {s.name}{s.brightness && <small>{s.brightness}</small>}
            </span>
          ))}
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
		if (edge.kind === "supports_pattern" && placementIDs.has(edge.to)) patternIDs.add(edge.from);
	}
	return nodes
		.filter((node) => node.kind === "pattern" && patternIDs.has(node.id) && patternInFocusContext(node, cell.branch_id))
		.slice(0, 8);
}

function patternMatchesForCell(nodes: GraphNodeDTO[], edges: { from: string; to: string; kind: string }[], cell: CellDTO): GraphNodeDTO[] {
	const palaceIDs = new Set(nodes
		.filter((node) => node.kind === "palace" && node.branch_id === cell.branch_id)
		.map((node) => node.id));
	const patternIDs = new Set<string>();
	for (const edge of edges) {
		if (edge.kind === "forms_pattern" && palaceIDs.has(edge.to)) patternIDs.add(edge.from);
	}
	return nodes
		.filter((node) => node.kind === "pattern" && patternIDs.has(node.id) && patternInFocusContext(node, cell.branch_id))
		.slice(0, 12);
}

function patternInFocusContext(pattern: GraphNodeDTO, branchID: number): boolean {
	if (!pattern.pattern_focus_anchored) {
		return true;
	}
	return pattern.pattern_focus_id === branchID;
}

function patternEntityID(pattern: GraphNodeDTO): string {
  return slugify(pattern.pattern_id ?? pattern.pattern ?? pattern.label ?? pattern.id);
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

function isRecoverableChartError(message: string): boolean {
  return /chart not found|invalid byte sequence/i.test(message);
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

function analysisSubtitle(base: string, year?: number, month?: number): string {
  if (!year) return `${base} · Nguyên cục`;
  return `${base} · ${month ? `tháng ${month}/` : ""}${year}`;
}
