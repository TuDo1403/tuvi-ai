"use client";

import { useGraph } from "@/lib/hooks";
import { elementColor, transformClass, transformShortLabel } from "@/lib/elements";
import { t } from "@/i18n/t";
import type { BoardDTO, CellDTO, GraphNodeDTO, PhiHoaDTO, StarDTO } from "@/lib/types";
import type { SelectedStarContext } from "@/components/chart/types";

interface EntityInspectorProps {
  cell: CellDTO | null;
  selectedStar: SelectedStarContext | null;
  board: BoardDTO | null;
  chartId: string | null;
  viewYear: number;
  viewMonth: number;
  onAsk: (entityAddr: string) => void;
  onClose: () => void;
}

// Presentational inspector for the selected palace/star. The primary action and
// the pattern/Phi-Hóa actions all bridge to the chat via `onAsk(entityAddr)`;
// `entityAddr` uses the same `palace:` / `pattern:` / `phi_hoa:` format the chat
// surface (ChatSurface) consumes, so a deep-linked thread targets the same
// entity. Ported from the deleted FocusDrawer inspector half.
export function EntityInspector({ cell, selectedStar, board, chartId, viewYear, viewMonth, onAsk }: EntityInspectorProps) {
  const activeCell = selectedStar?.cell ?? cell;

  if (!activeCell) {
    return (
      <aside className="aside inspector">
        <div className="ahead">
          <div className="k">{t("inspector.emptyTitle")}</div>
        </div>
        <div className="body">
          <div className="inspector-empty">
            <span>{t("inspector.emptyTitle")}</span>
            <p>{t("inspector.emptyBody")}</p>
          </div>
        </div>
      </aside>
    );
  }

  const majorStars = activeCell.stars.filter((s) => s.class === "major" || s.order < 100);
  const allHoaStars = activeCell.stars.filter((s) => s.transforms?.length);
  const palaceEntity = `palace:${roleSlug(activeCell.role_id)}`;

  return (
    <aside className="aside inspector">
      <div className="ahead">
        <div className="k">
          {selectedStar ? t("inspector.starHeader") : `${t("inspector.palaceHeaderPrefix")} · ${activeCell.role.toUpperCase()}`}
        </div>
        <div className="r">
          {selectedStar ? selectedStar.star.name : activeCell.role}{" "}
          <small>
            — {activeCell.role} · {activeCell.branch} · {activeCell.stem} {activeCell.element}
          </small>
        </div>
      </div>

      <div className="body">
        <div id="palace-mode">
          <div className="quick-actions analysis-actions">
            <button className="analyze analyze-primary" type="button" onClick={() => onAsk(palaceEntity)}>
              ✦ {t("inspector.askPalace")}
            </button>
          </div>

          {selectedStar && (
            <StarPatternDag
              cell={selectedStar.cell}
              star={selectedStar.star}
              chartId={chartId}
              viewYear={viewYear}
              viewMonth={viewMonth}
              onAskPattern={onAsk}
            />
          )}
          {!selectedStar && (
            <PalacePatternPanel
              board={board}
              cell={activeCell}
              chartId={chartId}
              viewYear={viewYear}
              viewMonth={viewMonth}
              onAskPattern={onAsk}
              onAskPhiHoa={() => onAsk(`phi_hoa:${roleSlug(activeCell.role_id)}`)}
            />
          )}

          <div className="tier1">
            <b>{majorStars.map((s) => s.name).join(", ") || t("inspector.noMajorStar")}</b>{" "}
            tọa cung {activeCell.role}. {t("inspector.majorAge", { age: activeCell.major_age })} · {t("inspector.lifeStage", { stage: activeCell.life_stage })}.
          </div>

          <div className="chips">
            {allHoaStars.map((s) =>
              s.transforms.map((tf) => (
                <span
                  key={`${s.name}-${tf}`}
                  className={`chip${transformClass(tf) ? " hoa-" + transformClass(tf) : ""}`}
                >
                  {s.name} ·{transformShortLabel(tf)}
                </span>
              )),
            )}
          </div>
        </div>
      </div>
    </aside>
  );
}

function StarPatternDag({ cell, star, chartId, viewYear, viewMonth, onAskPattern }: {
  cell: CellDTO;
  star: StarDTO;
  chartId: string | null;
  viewYear: number;
  viewMonth: number;
  onAskPattern: (entityAddr: string) => void;
}) {
  const { data, isLoading } = useGraph(chartId, viewYear, viewMonth > 0 ? viewMonth : undefined);
  const patterns = patternMatchesForStar(data?.graph.nodes ?? [], data?.graph.edges ?? [], star, cell);
  const hoa = star.transforms?.map(transformShortLabel).filter(Boolean) ?? [];

  return (
    <section className="star-detail">
      <div className="star-detail-card">
        <div>
          <div className="sd-k">{t("inspector.selectedStar")}</div>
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
        title={t("inspector.patternDag")}
        isLoading={isLoading}
        patterns={patterns}
        empty={t("inspector.patternStarEmpty")}
        onAskPattern={onAskPattern}
      />
    </section>
  );
}

function PalacePatternPanel({ board, cell, chartId, viewYear, viewMonth, onAskPattern, onAskPhiHoa }: {
  board: BoardDTO | null;
  cell: CellDTO;
  chartId: string | null;
  viewYear: number;
  viewMonth: number;
  onAskPattern: (entityAddr: string) => void;
  onAskPhiHoa: () => void;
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
            <div className="sd-k">{t("inspector.selectedPalace")}</div>
            <div className="pl-role">{cell.role}</div>
          </div>
          <div className="pl-branch">{cell.branch}</div>
        </div>
        <div className="pl-meta">
          {cell.stem} {cell.element} · {cell.life_stage} · ĐV {cell.major_age}
          {cell.is_body_seat && <> · {t("inspector.bodySeat")}</>}
        </div>
        <div className="pl-stars">
          {majorStars.map((s) => (
            <span key={s.id} style={{ color: elementColor(s.element) }}>
              {s.name}{s.brightness && <small>{s.brightness}</small>}
            </span>
          ))}
          {majorStars.length === 0 && <span>{t("inspector.noMajorStar")}</span>}
        </div>
        {(flowStars.length > 0 || markerText || cycleText) && (
          <div className="pl-tags">
            {cycleText && <span>{cycleText}</span>}
            {markerText && <span>{markerText}</span>}
            {flowStars.slice(0, 4).map((s) => <span key={s.id}>{s.prefix}{s.name}</span>)}
          </div>
        )}
        <div className="pl-foot">{t("inspector.bodyContext", { role: than ?? "—" })}</div>
      </div>

      <PhiHoaList flights={phiHoa} onAskPhiHoa={onAskPhiHoa} />

      <PatternList
        title={t("inspector.childPatterns")}
        isLoading={isLoading}
        patterns={patterns}
        empty={t("inspector.patternCellEmpty")}
        onAskPattern={onAskPattern}
      />
    </section>
  );
}

function PhiHoaList({ flights, onAskPhiHoa }: {
  flights: PhiHoaDTO[];
  onAskPhiHoa: () => void;
}) {
  return (
    <div className="phi-list">
      <div className="pattern-head phi-head">
        <span>{t("inspector.phiHoaTitle")}</span>
        <div className="phi-head-actions">
          <b>{flights.length}</b>
          {flights.length > 0 && (
            <button className="phi-agent" type="button" onClick={onAskPhiHoa}>
              {t("inspector.askPhiHoa")}
            </button>
          )}
        </div>
      </div>
      {flights.length === 0 && <div className="empty-pattern">{t("inspector.phiHoaEmpty")}</div>}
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

function PatternList({ title, isLoading, patterns, empty, onAskPattern }: {
  title: string;
  isLoading: boolean;
  patterns: GraphNodeDTO[];
  empty: string;
  onAskPattern: (entityAddr: string) => void;
}) {
  return (
    <div className="pattern-list">
      <div className="pattern-head">
        <span>{title}</span>
        <b>{isLoading ? "…" : patterns.length}</b>
      </div>
      {isLoading && <div className="empty-pattern">{t("inspector.patternsLoading")}</div>}
      {!isLoading && patterns.length === 0 && <div className="empty-pattern">{empty}</div>}
      {patterns.map((p) => (
        <details key={p.id} className="pattern-card" open={patterns.length <= 4}>
          <summary>
            <span>{p.pattern ?? p.label}</span>
            <small>{p.pattern_relation ?? t("inspector.patternForm")}{p.pattern_focus ? ` · ${p.pattern_focus}` : ""}</small>
          </summary>
          <div className="pattern-evidence">
            <PatternMiniDag pattern={p} />
            {p.pattern_narrative && <p>{p.pattern_narrative}</p>}
            {p.pattern_explanation?.slice(0, 4).map((e, i) => <p key={i}>{e.text}</p>)}
            <button className="pattern-agent" type="button" onClick={() => onAskPattern(`pattern:${patternEntityID(p)}`)}>
              {t("inspector.askPattern")}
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
  if (!pattern.pattern_focus_anchored) return true;
  return pattern.pattern_focus_id === branchID;
}

function patternEntityID(pattern: GraphNodeDTO): string {
  return slugify(pattern.pattern_id ?? pattern.pattern ?? pattern.label ?? pattern.id);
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

// Mirror of FocusDrawer's roleSlug — must stay identical so the `palace:` /
// `phi_hoa:` entity addresses match what ChatSurface (cellForEntity) resolves.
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
