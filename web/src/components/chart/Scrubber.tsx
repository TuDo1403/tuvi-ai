"use client";

import { useCallback, useRef, useState, type CSSProperties } from "react";
import { t } from "@/i18n/t";

const Y0 = 2004, Y1 = 2074;
const DRAG_SENSITIVITY = 1.9;
const WHEEL_YEAR_THRESHOLD = 140;

// CAN + CHI arrays for year labels
const CAN = ["Giáp","Ất","Bính","Đinh","Mậu","Kỷ","Canh","Tân","Nhâm","Quý"];
const CHI = ["Tý","Sửu","Dần","Mão","Thìn","Tỵ","Ngọ","Mùi","Thân","Dậu","Tuất","Hợi"];

function canChi(year: number): string {
  return CAN[(year + 6) % 10] + " " + CHI[(year + 8) % 12];
}

function yp(year: number): string {
  return ((year - Y0) / (Y1 - Y0) * 100).toFixed(2) + "%";
}

interface ScrubberProps {
  year: number;
  month: number; // 0 = year view
  birthYear: number;
  onYearChange: (year: number) => void;
  onMonthChange: (month: number) => void;
}

export function Scrubber({ year, month, birthYear, onYearChange, onMonthChange }: ScrubberProps) {
  const [isDragging, setIsDragging] = useState(false);
  const draggingRef = useRef(false);
  const dragStartRef = useRef<{ x: number; y: number; year: number; width: number; height: number } | null>(null);
  const wheelAccumRef = useRef(0);
  const cc = canChi(year);
  const age = year - birthYear + 1;

  const yearFromPointer = useCallback((track: HTMLDivElement, clientX: number, clientY: number): number => {
    const rect = track.getBoundingClientRect();
    const isHorizontal = rect.width > rect.height;
    const rawFrac = isHorizontal
      ? (clientX - rect.left) / rect.width
      : (clientY - rect.top) / rect.height;
    const frac = Math.max(0, Math.min(1, rawFrac));
    return Math.max(Y0, Math.min(Y1, Math.round(Y0 + frac * (Y1 - Y0))));
  }, []);

  const updateYearFromPointer = useCallback(
    (track: HTMLDivElement, clientX: number, clientY: number) => {
      onYearChange(yearFromPointer(track, clientX, clientY));
    },
    [onYearChange, yearFromPointer],
  );

  const handlePointerDown = useCallback(
    (e: React.PointerEvent<HTMLDivElement>) => {
      e.preventDefault();
      draggingRef.current = true;
      const rect = e.currentTarget.getBoundingClientRect();
      dragStartRef.current = { x: e.clientX, y: e.clientY, year, width: rect.width, height: rect.height };
      setIsDragging(true);
      e.currentTarget.setPointerCapture(e.pointerId);
    },
    [year],
  );

  const handlePointerMove = useCallback(
    (e: React.PointerEvent<HTMLDivElement>) => {
      if (!draggingRef.current) return;
      e.preventDefault();
      const start = dragStartRef.current;
      if (!start) return;
      const isHorizontal = start.width > start.height;
      const delta = isHorizontal ? e.clientX - start.x : e.clientY - start.y;
      const size = Math.max(1, isHorizontal ? start.width : start.height);
      const pixelsPerYear = (size / (Y1 - Y0)) * DRAG_SENSITIVITY;
      const next = Math.max(Y0, Math.min(Y1, Math.round(start.year + delta / pixelsPerYear)));
      onYearChange(next);
    },
    [onYearChange],
  );

  const finishPointerDrag = useCallback((e: React.PointerEvent<HTMLDivElement>) => {
    if (!draggingRef.current) return;
    const start = dragStartRef.current;
    draggingRef.current = false;
    dragStartRef.current = null;
    setIsDragging(false);
    if (e.currentTarget.hasPointerCapture(e.pointerId)) e.currentTarget.releasePointerCapture(e.pointerId);
    if (start && Math.hypot(e.clientX - start.x, e.clientY - start.y) < 4) {
      updateYearFromPointer(e.currentTarget, e.clientX, e.clientY);
    }
  }, [updateYearFromPointer]);

  const handleWheel = useCallback(
    (e: React.WheelEvent<HTMLDivElement>) => {
      e.preventDefault();
      const delta = Math.abs(e.deltaY) >= Math.abs(e.deltaX) ? e.deltaY : e.deltaX;
      if (delta === 0) return;
      wheelAccumRef.current += delta;
      if (Math.abs(wheelAccumRef.current) < WHEEL_YEAR_THRESHOLD) return;
      const steps = Math.trunc(wheelAccumRef.current / WHEEL_YEAR_THRESHOLD);
      wheelAccumRef.current -= steps * WHEEL_YEAR_THRESHOLD;
      onYearChange(Math.max(Y0, Math.min(Y1, year + steps)));
    },
    [onYearChange, year],
  );

  const handleKeyDown = useCallback(
    (e: React.KeyboardEvent<HTMLDivElement>) => {
      if (e.key === "ArrowLeft" || e.key === "ArrowDown") {
        e.preventDefault();
        onYearChange(Math.max(Y0, year - 1));
      }
      if (e.key === "ArrowRight" || e.key === "ArrowUp") {
        e.preventDefault();
        onYearChange(Math.min(Y1, year + 1));
      }
      if (e.key === "Home") {
        e.preventDefault();
        onYearChange(Y0);
      }
      if (e.key === "End") {
        e.preventDefault();
        onYearChange(Y1);
      }
    },
    [onYearChange, year],
  );

  const ticks: React.ReactNode[] = [];
  for (let y = Y0; y <= Y1; y++) {
    const isDec = (y - Y0) % 10 === 0;
    ticks.push(
      <div
        key={y}
        className={`tick${isDec ? " decade" : ""}`}
        style={{ "--pos": yp(y) } as CSSProperties}
        onClick={(e) => { e.stopPropagation(); onYearChange(y); }}
        title={String(y)}
      >
        <i />
        {isDec && <span>{y}</span>}
      </div>,
    );
  }

  return (
    <div className="scrubber">
      <div className="scrub-head">
        <div className="lbl">{t("chart.scrubberLabel")}</div>
        <span className="now">
          Năm <b>{year}</b>
          <small>{cc} · {age} tuổi</small>
        </span>
        <span
          className="reset"
          onClick={() => { onYearChange(birthYear); onMonthChange(0); }}
          style={{ cursor: "pointer" }}
        >
          Bản mệnh
        </span>
      </div>

      {/* Year track */}
      <div
        className={`track${isDragging ? " dragging" : ""}`}
        role="slider"
        tabIndex={0}
        aria-label="Chọn năm xem vận hạn"
        aria-valuemin={Y0}
        aria-valuemax={Y1}
        aria-valuenow={year}
        onPointerDown={handlePointerDown}
        onPointerMove={handlePointerMove}
        onPointerUp={finishPointerDrag}
        onPointerCancel={finishPointerDrag}
        onWheel={handleWheel}
        onKeyDown={handleKeyDown}
      >
        <div className="rail-line" />
        {ticks}
        <div className="head-now" style={{ "--pos": yp(year) } as CSSProperties} />
      </div>

      {/* Month strip */}
      <div className="months">
        <div
          className={`m year${month === 0 ? " on" : ""}`}
          onClick={() => onMonthChange(0)}
        >
          Năm
        </div>
        {Array.from({ length: 12 }, (_, i) => i + 1).map((m) => (
          <div
            key={m}
            className={`m${month === m ? " on" : ""}`}
            onClick={() => onMonthChange(m)}
          >
            Th{m}
          </div>
        ))}
      </div>
    </div>
  );
}
