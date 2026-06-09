"use client";

import { memo } from "react";
import type { CellDTO, StarDTO } from "@/lib/types";
import { elementColor, isMaleficStar } from "@/lib/elements";
import { Star } from "./Star";

const BRANCHES = ["Tý", "Sửu", "Dần", "Mão", "Thìn", "Tỵ", "Ngọ", "Mùi", "Thân", "Dậu", "Tuất", "Hợi"];

// Determine which cycles are active in this cell
function cycleClasses(cell: CellDTO): string {
  const kinds = new Set(cell.cycles.map((c) => c.kind));
  const classes: string[] = [];
  if (kinds.has("major")) classes.push("major-cyc");
  if (kinds.has("annual")) classes.push("ln-cyc");
  if (kinds.has("minor")) classes.push("th-cyc");
  if (kinds.has("monthly")) classes.push("month-cyc");
  return classes.join(" ");
}

function cycleBadges(cell: CellDTO): { text: string; cls: string }[] {
  const badges: { text: string; cls: string }[] = [];
  for (const c of cell.cycles) {
    if (c.kind === "annual") badges.push({ text: "LN", cls: "cb ln" });
    else if (c.kind === "minor") badges.push({ text: "TH", cls: "cb th" });
    else if (c.kind === "daily") badges.push({ text: "NH", cls: "cb nh" });
  }
  return badges;
}

function stemInitial(stem: string): string {
  return stem.trim().charAt(0);
}

function branchMonthLabel(branchId: number): string {
  const month = branchId === 0 ? 12 : branchId;
  return `T.${month}`;
}

function timelineMonthLabel(
  branchId: number,
  viewMonth: number,
  monthlyPalaceBranchId: number | null,
): string {
  if (viewMonth <= 0 || monthlyPalaceBranchId === null) {
    return branchMonthLabel(branchId);
  }
  const offset = (branchId - monthlyPalaceBranchId + BRANCHES.length) % BRANCHES.length;
  const month = ((viewMonth + offset - 1) % 12) + 1;
  return `T.${month}`;
}

function oppositeBranch(branchId: number): string {
  return BRANCHES[(branchId + 6) % BRANCHES.length] ?? "";
}

function starKey(star: StarDTO, scope: string, index: number): string {
  return [
    scope,
    star.id,
    star.star_id,
    star.prefix || "natal",
    star.name,
    star.rule,
    star.order,
    star.brightness || "plain",
    star.transforms.join(",") || "no-transform",
    index,
  ].join("|");
}

interface CellProps {
  cell: CellDTO;
  isMenhPalace: boolean;
  isLit: boolean;
  isDim: boolean;
  viewMonth: number;
  monthlyPalaceBranchId: number | null;
  onHover: (branchId: number | null) => void;
  onClick: (roleId: number) => void;
  onStarClick: (star: StarDTO, cell: CellDTO) => void;
}

// Default shallow comparison is correct here: all primitive props are compared
// by value, and object props (cell, onHover, onClick, onStarClick) are stable
// references — cell comes from board.cells (same reference unless board
// changes), and the handlers are useCallback-stabilized in ChartPane.
export const Cell = memo(function Cell({
  cell,
  isMenhPalace,
  isLit,
  isDim,
  viewMonth,
  monthlyPalaceBranchId,
  onHover,
  onClick,
  onStarClick,
}: CellProps) {
  // Chính tinh stay prominent only for natal major stars. Projected L./Đ.
  // stars live inside the minor-star columns so their prefix and element color
  // travel with the star row instead of sitting in a separate strip.
  const chinhStars = cell.stars.filter((s) => s.class === "major" && !s.prefix);
  const minorStars = cell.stars.filter((s) => s.class !== "major" || s.prefix);
  const catStars = minorStars.filter((s) => !isMaleficStar(s.name));
  const satStars = minorStars.filter((s) => isMaleficStar(s.name));
  const monthlyCycle = cell.cycles.find((c) => c.kind === "monthly");
  const monthText = timelineMonthLabel(cell.branch_id, viewMonth, monthlyPalaceBranchId);
  const hasMonthlyCycle = monthlyCycle !== undefined;
  const palaceCanChi = `${stemInitial(cell.stem)}.${cell.branch}`;
  const oppositeBranchText = oppositeBranch(cell.branch_id);
  const badges = cycleBadges(cell);
  const topBadges = badges.filter((b) => b.text !== "NH");
  const bottomBadges = badges.filter((b) => b.text === "NH");
  const palaceElementColor = elementColor(cell.element) ?? "var(--star-neutral, #cfd3e6)";

  const cycCls = cycleClasses(cell);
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
      style={{ "--palace-el": palaceElementColor } as React.CSSProperties}
      onMouseEnter={() => onHover(cell.branch_id)}
      onMouseLeave={() => onHover(null)}
      onClick={() => onClick(cell.role_id)}
    >
      <div className="chead">
        <span className="corner canchi-year">{palaceCanChi}</span>
        <span className="role">{cell.role}</span>
        <span className="corner dv">{cell.major_age}</span>
      </div>

      {topBadges.length > 0 && (
        <div className="cycle-flags" aria-label="Active time layers">
          {topBadges.map((b, i) => (
            <span key={`${b.text}-${i}`} className={b.cls}>
              {b.text}
            </span>
          ))}
        </div>
      )}

      {/* Chính tinh keeps fixed space; Vô Chính Diệu palaces intentionally leave it blank. */}
      <div className="chinh">
        {chinhStars.map((s, index) => (
          <Star
            key={starKey(s, "chinh", index)}
            star={s}
            onStarClick={handleStarClick}
          />
        ))}
      </div>

      {/* Phụ tinh in cát / sát columns */}
      <div className="cols">
        <div className="col good">
          {catStars.map((s, index) => (
            <Star key={starKey(s, "cat", index)} star={s} onStarClick={handleStarClick} />
          ))}
        </div>
        <div className="col bad">
          {satStars.map((s, index) => (
            <Star key={starKey(s, "sat", index)} star={s} onStarClick={handleStarClick} />
          ))}
        </div>
      </div>

      <div className="cfoot">
        <span className="branch">{oppositeBranchText}</span>
        <span className="ls">{cell.life_stage}</span>
        <span
          className={`month-cycle${hasMonthlyCycle ? " active" : ""}`}
          data-month-active={hasMonthlyCycle ? "true" : undefined}
          title={monthlyCycle ? `${monthlyCycle.label}: ${monthlyCycle.palace}` : undefined}
        >
          {monthText}
          {bottomBadges.map((b, i) => (
            <span key={`${b.text}-${i}`} className={b.cls}>
              {b.text}
            </span>
          ))}
        </span>
      </div>
    </div>
  );
});
