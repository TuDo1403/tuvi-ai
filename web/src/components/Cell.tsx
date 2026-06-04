"use client";

import type { CellDTO } from "@/lib/types";
import { SAT_SET } from "@/lib/elements";
import { Star } from "./Star";

// Determine which cycles are active in this cell
function cycleClasses(cell: CellDTO): string {
  const kinds = new Set(cell.cycles.map((c) => c.kind));
  const classes: string[] = [];
  if (kinds.has("major")) classes.push("major-cyc");
  if (kinds.has("annual")) classes.push("ln-cyc");
  if (kinds.has("minor")) classes.push("th-cyc");
  return classes.join(" ");
}

function cycleBadges(cell: CellDTO): { text: string; cls: string }[] {
  const badges: { text: string; cls: string }[] = [];
  for (const c of cell.cycles) {
    if (c.kind === "major") badges.push({ text: "ĐV", cls: "cb dv" });
    else if (c.kind === "annual") badges.push({ text: "LN", cls: "cb ln" });
    else if (c.kind === "minor") badges.push({ text: "TH", cls: "cb th" });
  }
  return badges;
}

interface CellProps {
  cell: CellDTO;
  isMenhPalace: boolean;
  isLit: boolean;
  isDim: boolean;
  onHover: (branchId: number | null) => void;
  onClick: (roleId: number) => void;
  onStarClick: (name: string) => void;
}

export function Cell({
  cell,
  isMenhPalace,
  isLit,
  isDim,
  onHover,
  onClick,
  onStarClick,
}: CellProps) {
  // Split stars into chính tinh (class="major") vs phụ tinh cát/sát.
  // Flowing stars (prefix "L."/"Đ.") are handled separately below.
  const nonFlow = cell.stars.filter((s) => s.prefix !== "L." && s.prefix !== "Đ.");
  const chinhStars = nonFlow.filter((s) => s.class === "major");
  const catStars = nonFlow.filter(
    (s) => s.class !== "major" && !SAT_SET.has(s.name),
  );
  const satStars = nonFlow.filter(
    (s) => s.class !== "major" && SAT_SET.has(s.name),
  );

  // Flowing stars (prefix "L." or "Đ.")
  const flowStars = cell.stars.filter(
    (s) => s.prefix === "L." || s.prefix === "Đ.",
  );

  // Split flow stars into cát/sát for column placement
  const flowCat = flowStars.filter((s) => !SAT_SET.has(s.name));
  const flowSat = flowStars.filter((s) => SAT_SET.has(s.name));

  const cycCls = cycleClasses(cell);
  const badges = cycleBadges(cell);
  const hasMarker = cell.markers.length > 0;

  let cls = "cell";
  if (isMenhPalace) cls += " menh";
  if (isLit) cls += " lit";
  if (isDim) cls += " dim";
  if (cycCls) cls += " " + cycCls;

  return (
    <div
      className={cls}
      data-br={cell.branch}
      data-role={cell.role_id}
      onMouseEnter={() => onHover(cell.branch_id)}
      onMouseLeave={() => onHover(null)}
      onClick={() => onClick(cell.role_id)}
    >
      <div className="chead">
        <span className="role">{cell.role}</span>
        <span className="branch">{cell.branch}</span>
      </div>
      <div className="csub">
        {cell.stem} · {cell.element} ·{" "}
        <span className="age">đv {cell.major_age}</span>
        {cell.is_body_seat && " · Thân"}
        {hasMarker && (
          <>
            {" "}
            {cell.markers.map((m, i) => (
              <span key={i} className={`mk-inline ${m.kind === "Tuần" ? "tuan" : ""}`}>
                {m.kind}
              </span>
            ))}
          </>
        )}
      </div>

      {/* Chính tinh — distinct larger section */}
      {chinhStars.length > 0 && (
        <div className="chinh">
          {chinhStars.map((s) => (
            <Star
              key={s.id || s.name}
              star={s}
              onStarClick={onStarClick}
            />
          ))}
        </div>
      )}

      {/* Phụ tinh in cát / sát columns */}
      <div className="cols">
        <div className="col good">
          {catStars.map((s) => (
            <Star key={s.id || s.name} star={s} onStarClick={onStarClick} />
          ))}
          {flowCat.map((s) => (
            <Star key={`flow-${s.id || s.name}`} star={s} isFlow onStarClick={onStarClick} />
          ))}
        </div>
        <div className="col bad">
          {satStars.map((s) => (
            <Star key={s.id || s.name} star={s} onStarClick={onStarClick} />
          ))}
          {flowSat.map((s) => (
            <Star key={`flow-${s.id || s.name}`} star={s} isFlow onStarClick={onStarClick} />
          ))}
        </div>
      </div>

      {/* Footer: Tràng Sinh + cycle badges */}
      <div className="cfoot">
        <span className="ls">{cell.life_stage}</span>
        <span className="cyc">
          {badges.map((b, i) => (
            <span key={i} className={b.cls}>
              {b.text}
            </span>
          ))}
        </span>
      </div>
    </div>
  );
}
