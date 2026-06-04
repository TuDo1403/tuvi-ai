"use client";

import type { StarDTO } from "@/lib/types";
import {
  BRIGHTNESS_LABEL,
  BRIGHTNESS_LUM,
  HOA_CLASS,
  SAT_SET,
  starColor,
} from "@/lib/elements";

interface StarProps {
  star: StarDTO;
  isFlow?: boolean; // true for L. / Đ. flowing stars
  onStarClick?: (name: string) => void;
}

export function Star({ star, isFlow = false, onStarClick }: StarProps) {
  // "major" is the API class for chính tinh; order < 100 is the secondary check
  const isMajor = star.class === "major";
  const isSat = SAT_SET.has(star.name);
  const color = starColor(star.name);
  const lum = star.brightness ? BRIGHTNESS_LUM[star.brightness] ?? "4px" : "4px";

  // Tứ Hóa transforms from StarDTO.transforms e.g. ["Lộc"] / ["Kỵ"]
  const natalHoa = star.transforms?.find((t) => HOA_CLASS[t]);
  // L.* (prefix "L.") transforms — annual hoa
  const flowPrefix = star.prefix ?? "";

  const tip = [
    isFlow ? "Lưu niên" : "",
    star.brightness ? BRIGHTNESS_LABEL[star.brightness] ?? "" : "",
    natalHoa ? `Hóa ${natalHoa}` : "",
  ]
    .filter(Boolean)
    .join(" · ");

  return (
    <div
      className={`star${isMajor ? " major" : ""}${isSat ? " bad" : ""}${isFlow ? " flow" : ""}`}
      style={{ "--el": color, "--lum": lum } as React.CSSProperties}
      data-star={star.name}
      data-tip={tip}
      onClick={(e) => {
        e.stopPropagation();
        onStarClick?.(star.name);
      }}
    >
      {flowPrefix && <span className="pfx">{flowPrefix}</span>}
      <span className="nm">{star.name}</span>
      {star.brightness && <span className="b">{star.brightness}</span>}
      {natalHoa && (
        <span
          className="hoa"
          style={{ color: `var(--${HOA_CLASS[natalHoa]})` }}
        >
          {natalHoa}
        </span>
      )}
    </div>
  );
}
