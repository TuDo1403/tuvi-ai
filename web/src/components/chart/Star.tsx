"use client";

import type { StarDTO } from "@/lib/types";
import {
  BRIGHTNESS_LUM,
  elementColor,
  isMaleficStar,
  transformClass,
  transformShortLabel,
} from "@/lib/elements";

interface StarProps {
  star: StarDTO;
  isFlow?: boolean; // true for L. / Đ. flowing stars
  onStarClick?: (star: StarDTO) => void;
}

export function Star({ star, isFlow = false, onStarClick }: StarProps) {
  // "major" is the API class for chính tinh; order < 100 is the secondary check
  const isMajor = star.class === "major";
  const isSat = isMaleficStar(star.name);
  const element = star.element || undefined;
  const color = elementColor(element) ?? "var(--star-neutral, #cfd3e6)";
  const lum = star.brightness ? BRIGHTNESS_LUM[star.brightness] ?? "1px" : "0px";
  const flowPrefix = star.prefix ?? "";
  const isProjected = isFlow || flowPrefix !== "";

  // Tứ Hóa transforms from StarDTO.transforms e.g. "Hóa Lộc" / "L. Hóa Kỵ".
  const transform = star.transforms?.find((t) => transformClass(t));
  const transformKey = transform ? transformShortLabel(transform) : "";

  return (
    <div
      className={`star${isMajor && !isProjected ? " major" : ""}${isSat ? " bad" : ""}${isProjected ? " flow" : ""}`}
      style={{ "--el": color, "--lum": lum } as React.CSSProperties}
      data-star={star.name}
      onClick={(e) => {
        e.stopPropagation();
        onStarClick?.(star);
      }}
    >
      {flowPrefix && <span className="pfx">{flowPrefix}</span>}
      <span className="nm" style={{ color }}>{star.name}</span>
      {star.brightness && <span className="b">({star.brightness})</span>}
      {transform && (
        <span
          className="hoa"
          style={{ color: `var(--${transformClass(transform)})` }}
        >
          {transformKey}
        </span>
      )}
    </div>
  );
}
