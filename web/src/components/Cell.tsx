"use client";

import type { CellDTO, StarDTO } from "@/lib/types";
import { isMaleficStar } from "@/lib/elements";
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
    else if (c.kind === "monthly") badges.push({ text: "Ng", cls: "cb ng" });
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
  onStarClick: (star: StarDTO, cell: CellDTO) => void;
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
    (s) => s.class !== "major" && !isMaleficStar(s.name),
  );
  const satStars = nonFlow.filter(
    (s) => s.class !== "major" && isMaleficStar(s.name),
  );

  // Flowing stars (prefix "L." or "Đ.")
  const flowStars = cell.stars.filter(
    (s) => s.prefix !== "",
  );

  const cycCls = cycleClasses(cell);
  const badges = cycleBadges(cell);
  const handleStarClick = (star: StarDTO) => onStarClick(star, cell);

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
      </div>

      {badges.length > 0 && (
        <div className="cycle-flags" aria-label="Active time layers">
          {badges.map((b, i) => (
            <span key={`${b.text}-${i}`} className={b.cls}>
              {b.text}
            </span>
          ))}
        </div>
      )}

      {/* Chính tinh — distinct larger section */}
      {chinhStars.length > 0 && (
        <div className="chinh">
          {chinhStars.map((s) => (
            <Star
              key={s.id || s.name}
              star={s}
              onStarClick={handleStarClick}
            />
          ))}
        </div>
      )}

      {flowStars.length > 0 && (
        <div className="flow-layer" aria-label="Projected stars">
          <span className="flow-label">Lưu</span>
          <div>
            {flowStars.map((s) => (
              <Star key={`flow-strip-${s.id || s.name}`} star={s} isFlow onStarClick={handleStarClick} />
            ))}
          </div>
        </div>
      )}

      {/* Phụ tinh in cát / sát columns */}
      <div className="cols">
        <div className="col good">
          {catStars.map((s) => (
            <Star key={s.id || s.name} star={s} onStarClick={handleStarClick} />
          ))}
        </div>
        <div className="col bad">
          {satStars.map((s) => (
            <Star key={s.id || s.name} star={s} onStarClick={handleStarClick} />
          ))}
        </div>
      </div>

      {/* Footer: Tràng Sinh. Cycle badges (ĐV/LN/TH) render once, top-right via
          .cycle-flags above — keeping them out of the footer avoids duplicates. */}
      <div className="cfoot">
        <span className="ls">{cell.life_stage}</span>
      </div>
    </div>
  );
}
