"use client";

import { useCallback } from "react";

const Y0 = 2004, Y1 = 2074;

// CAN + CHI arrays for year labels
const CAN = ["Giáp","Ất","Bính","Đinh","Mậu","Kỷ","Canh","Tân","Nhâm","Quý"];
const CHI = ["Tý","Sửu","Dần","Mão","Thìn","Tỵ","Ngọ","Mùi","Thân","Dậu","Tuất","Hợi"];

function canChi(year: number): string {
  return CAN[(year + 6) % 10] + " " + CHI[(year + 8) % 12];
}

function yx(year: number): string {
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
  const cc = canChi(year);
  const age = year - birthYear + 1;

  const handleTrackClick = useCallback(
    (e: React.MouseEvent<HTMLDivElement>) => {
      const rect = (e.currentTarget as HTMLDivElement).getBoundingClientRect();
      const frac = (e.clientX - rect.left) / rect.width;
      const y = Math.round(Y0 + frac * (Y1 - Y0));
      onYearChange(Math.max(Y0, Math.min(Y1, y)));
    },
    [onYearChange],
  );

  const ticks: React.ReactNode[] = [];
  for (let y = Y0; y <= Y1; y++) {
    const isDec = (y - Y0) % 10 === 0;
    ticks.push(
      <div
        key={y}
        className={`tick${isDec ? " decade" : ""}`}
        style={{ left: yx(y) }}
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
        <div className="lbl">Đại vận · Lưu niên · Lưu nguyệt</div>
        <div>
          <span className="now">
            Năm <b>{year}</b> · <span>{cc}</span> · <span>{age} tuổi</span>
          </span>
          <span
            className="reset"
            onClick={() => { onYearChange(birthYear); onMonthChange(0); }}
            style={{ cursor: "pointer" }}
          >
            ⌂ Bản mệnh
          </span>
        </div>
      </div>

      {/* Year track */}
      <div className="track" onClick={handleTrackClick}>
        <div className="rail-line" />
        {ticks}
        <div className="head-now" style={{ left: yx(year) }} />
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
