// Mirror of api/internal/board/board.go DTOs.

export interface GridCoord {
  row: number;
  col: number;
}

export interface StarDTO {
  id: string;
  star_id: number;
  name: string;
  prefix: string;
  element?: string;
  brightness: string; // "M"|"V"|"Đ"|"B"|"H"|""
  class: string;
  order: number;
  rule: string;
  transforms: string[];
  modifiers: string[];
}

export interface MarkerDTO {
  kind: string; // "Tuần" | "Triệt"
  prefix: string; // "" natal, "L." lưu (flowing)
  layer_id: number; // canon.SourceLayer — natal=0, annual=2
  rule: string;
}

export interface CycleDTO {
  kind: string; // "major"|"annual"|"minor"|"monthly"|"daily"
  label: string;
  layer_id: number;
  prefix: string;
  palace: string;
  palace_id: number;
  stem: string;
  branch: string;
  branch_id: number;
}

export interface CellDTO {
  branch: string;
  branch_id: number;
  stem: string;
  role: string;
  role_id: number;
  element: string; // cell element (not star)
  major_age: number;
  life_stage: string;
  is_body_seat: boolean;
  grid: GridCoord;
  stars: StarDTO[];
  markers: MarkerDTO[];
  cycles: CycleDTO[];
}

export interface PhiHoaDTO {
  from_branch_id: number;
  from_branch: string;
  from_role_id: number;
  from_role: string;
  from_stem: string;
  to_branch_id: number;
  to_branch: string;
  to_role_id: number;
  to_role: string;
  star_id: number;
  star: string;
  transform_id: number;
  transform: string;
  label: string;
}

export interface CenterDTO {
  build_hash: string;
  convention: string;
  bureau: string;
  polarity: string;
  direction: string;
  gender: string;
  lunar_day: number;
  lunar_month: number;
  leap_month: boolean;
  year_stem: string;
  year_branch: string;
  hour_branch: string;
}

export interface BoardDTO {
  center: CenterDTO;
  cells: CellDTO[]; // 12 elements
  phi_hoa?: PhiHoaDTO[];
}

export interface ChartResponse {
  id: string;
  board: BoardDTO;
}

// api/internal/board/graph.go DTOs
export interface GraphBranchRefDTO {
  id: number;
  name: string;
}
export interface GraphStarRefDTO {
  id: number;
  name: string;
}
export interface GraphPatternExplanationDTO {
  text: string;
  kind_id: number;
  kind: string;
  target_id: number;
  target: string;
  star_id?: number;
  star?: string;
  stars?: GraphStarRefDTO[];
  transform_id?: number;
  transform?: string;
  marker_id?: number;
  marker?: string;
  life_stage_id?: number;
  life_stage?: string;
  branches: GraphBranchRefDTO[];
  placements?: number[];
  matched: boolean;
}

export interface GraphNodeDTO {
  id: string;
  kind: string;
  label: string;
  branch_id?: number;
  branch?: string;
  role_id?: number;
  role?: string;
  star_id?: number;
  star?: string;
  layer_id?: number;
  layer?: string;
  prefix?: string;
  transform?: string;
	pattern_id?: string;
	pattern?: string;
	pattern_match_id?: string;
	pattern_relation_id?: number;
	pattern_relation?: string;
	pattern_focus_id?: number;
	pattern_focus?: string;
	pattern_focus_anchored?: boolean;
	pattern_narrative?: string;
	pattern_explanation?: GraphPatternExplanationDTO[];
}

export interface GraphEdgeDTO {
  from: string;
  to: string;
  kind_id: number;
  kind: string;
  label: string;
}

export interface GraphDTO {
  nodes: GraphNodeDTO[];
  edges: GraphEdgeDTO[];
}

export interface GraphResponse {
  id: string;
  graph: GraphDTO;
}

export interface PalaceResponse {
  id: string;
  palace: CellDTO;
}

export interface AnalysisSectionDTO {
  signature: string;
  chart_id: string;
  entity_addr: string;
  scope: string;
  time: {
    year?: number;
    month?: number;
    day?: number;
    hour?: number;
  };
  locale: string;
  model: string;
  title: string;
  markdown: string;
  refs?: Array<{ kind: string; id: string }>;
  trace?: unknown;
  status: "draft" | "final";
  created_at: string;
  updated_at: string;
}

export interface AnalysisResponse {
  id: string;
  sections: AnalysisSectionDTO[];
}

export type AnalysisRunStatus = "queued" | "running" | "done" | "error" | "cancelled" | "interrupted";

export interface AnalysisRunDTO {
  id: string;
  chart_id: string;
  entity_addr: string;
  scope: string;
  time: {
    year?: number;
    month?: number;
    day?: number;
    hour?: number;
  };
  question: string;
  topic: string;
  request_key: string;
  status: AnalysisRunStatus;
  error: string;
  final_signature: string;
  conversation_id: string;
  assistant_message_id: string;
  created_at: string;
  updated_at: string;
  completed_at?: string;
}

export interface AnalysisRunResponse {
  run: AnalysisRunDTO;
}

export interface AnalysisRunEventDTO {
  run_id: string;
  seq: number;
  event_type: AnalysisEvent["type"] | "usage" | string;
  payload: unknown;
  text: string;
  created_at: string;
}

export interface AnalysisRunEventsResponse {
  run: AnalysisRunDTO;
  events: AnalysisRunEventDTO[];
  next_seq: number;
  has_more: boolean;
}

export interface CreateAnalysisRunInput {
  scope: string;
  entity: string;
  question?: string;
  topic?: string;
  conversation_id?: string;
  assistant_message_id?: string;
  time?: {
    year?: number;
    month?: number;
    day?: number;
    hour?: number;
  };
}

export interface AnalysisConversationDTO {
  id: string;
  user_id: string;
  chart_id: string;
  entity_addr: string;
  target: string;
  title: string;
  subtitle: string;
  status: "active" | "archived";
  created_at: string;
  updated_at: string;
}

export interface AnalysisMessageDTO {
  id: string;
  conversation_id: string;
  run_id: string;
  role: "user" | "assistant";
  title: string;
  markdown: string;
  status: "pending" | "final" | "error";
  seq: number;
  created_at: string;
  updated_at: string;
}

export interface AnalysisConversationsResponse {
  conversations: AnalysisConversationDTO[];
}

export interface AnalysisConversationResponse {
  conversation: AnalysisConversationDTO;
  messages?: AnalysisMessageDTO[];
}

export interface AnalysisMessagesResponse {
  messages: AnalysisMessageDTO[];
}

export interface AnalysisMessageResponse {
  message: AnalysisMessageDTO;
}

export interface CreateAnalysisConversationInput {
  id?: string;
  entity_addr?: string;
  target?: string;
  title?: string;
  subtitle?: string;
  status?: "active" | "archived";
}

export interface CreateAnalysisMessageInput {
  id?: string;
  run_id?: string;
  role: "user" | "assistant";
  title?: string;
  markdown?: string;
  status?: "pending" | "final" | "error";
}

// SSE analysis event shape (api/internal/analysis/analysis.go)
export interface AnalysisEvent {
  seq?: number;
  type: "state" | "thinking" | "tool_call" | "tool_result" | "memory_update" | "validation" | "delta" | "section" | "done" | "error";
  text?: string;
  state?: {
    state: string;
    label: string;
  };
  memory_update?: {
    scope: string;
    entity_addr: string;
    status: string;
  };
  validation?: {
    status: "pass" | "fail";
    issues?: string[];
  };
  tool?: {
    name: string;
    state?: string;
    input?: unknown;
    output?: unknown;
  };
  section?: {
    title: string;
    markdown: string;
    refs?: string[];
    scope?: string;
  };
}

// Birth form input
export interface BirthInput {
  calendar: "solar" | "lunar";
  day: number;
  month: number;
  year: number;
  hour: number;
  minute: number;
  male: boolean;
  leap_month: boolean;
}
