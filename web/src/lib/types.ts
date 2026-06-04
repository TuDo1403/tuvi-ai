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
  brightness: string; // "M"|"V"|"Đ"|"B"|"H"|""
  class: string;
  order: number;
  rule: string;
  transforms: string[];
  modifiers: string[];
  // TODO(api): StarDTO should expose element (ngũ hành).
  // We derive it client-side from STAR_ELEMENT map below.
}

export interface MarkerDTO {
  kind: string; // "Tuần" | "Triệt"
  rule: string;
}

export interface CycleDTO {
  kind: string; // "major"|"annual"|"minor"|"monthly"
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

// SSE analysis event shape (api/internal/analysis/analysis.go)
export interface AnalysisEvent {
  type: "thinking" | "tool_call" | "tool_result" | "delta" | "section" | "done" | "error";
  text?: string;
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
