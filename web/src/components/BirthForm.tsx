"use client";

import { useState } from "react";
import type { BirthInput } from "@/lib/types";
import { DEFAULT_BIRTH } from "@/lib/hooks";

interface BirthFormProps {
  onSubmit: (input: BirthInput) => void;
  loading?: boolean;
}

export function BirthForm({ onSubmit, loading }: BirthFormProps) {
  const [calendar, setCalendar] = useState<"solar" | "lunar">(DEFAULT_BIRTH.calendar);
  const [day, setDay] = useState(String(DEFAULT_BIRTH.day));
  const [month, setMonth] = useState(String(DEFAULT_BIRTH.month));
  const [year, setYear] = useState(String(DEFAULT_BIRTH.year));
  const [time, setTime] = useState(formatDefaultTime(DEFAULT_BIRTH));
  const [male, setMale] = useState(DEFAULT_BIRTH.male);
  const dayNumber = Number(day);
  const monthNumber = Number(month);
  const yearNumber = Number(year);
  const dateValid = Number.isInteger(dayNumber)
    && Number.isInteger(monthNumber)
    && Number.isInteger(yearNumber)
    && dayNumber >= 1
    && dayNumber <= 31
    && monthNumber >= 1
    && monthNumber <= 12
    && yearNumber >= 1800
    && yearNumber <= 2200;

  const handleBuild = () => {
    if (!dateValid) return;
    const [h, min] = time.split(":").map(Number);
    onSubmit({
      calendar,
      day: dayNumber,
      month: monthNumber,
      year: yearNumber,
      hour: h ?? 0,
      minute: min ?? 0,
      male,
      leap_month: false,
    });
  };

  return (
    <form className="form" onSubmit={(e) => e.preventDefault()}>
      <h3>Lập lá số</h3>

      {/* Calendar toggle */}
      <div className="seg" style={{ marginTop: 0 }}>
        <button
          type="button"
          className={calendar === "solar" ? "on" : ""}
          onClick={() => setCalendar("solar")}
        >
          Dương lịch
        </button>
        <button
          type="button"
          className={calendar === "lunar" ? "on" : ""}
          onClick={() => setCalendar("lunar")}
        >
          Âm lịch
        </button>
      </div>

      {/* Date + time */}
      <div className="date-parts" aria-label="Ngày sinh theo thứ tự ngày tháng năm">
        <div>
          <label>Ngày <span>DD</span></label>
          <input
            type="number"
            min={1}
            max={31}
            inputMode="numeric"
            placeholder="14"
            value={day}
            onChange={(e) => setDay(e.target.value)}
          />
        </div>
        <div>
          <label>Tháng <span>MM</span></label>
          <input
            type="number"
            min={1}
            max={12}
            inputMode="numeric"
            placeholder="03"
            value={month}
            onChange={(e) => setMonth(e.target.value)}
          />
        </div>
        <div>
          <label>Năm <span>YYYY</span></label>
          <input
            type="number"
            min={1800}
            max={2200}
            inputMode="numeric"
            placeholder="2000"
            value={year}
            onChange={(e) => setYear(e.target.value)}
          />
        </div>
      </div>
      <div className="date-order-note">
        Thứ tự nhập: <b>Ngày / Tháng / Năm</b>. Ví dụ <b>14/03/2000</b> là ngày 14, tháng 03.
      </div>

      <div className="grid2">
        <div className="full-row">
          <label>Giờ sinh</label>
          <input
            type="time"
            value={time}
            onChange={(e) => setTime(e.target.value)}
          />
        </div>
      </div>

      {/* Gender toggle */}
      <div className="seg">
        <button
          type="button"
          className={male ? "on" : ""}
          onClick={() => setMale(true)}
        >
          Nam mệnh
        </button>
        <button
          type="button"
          className={!male ? "on" : ""}
          onClick={() => setMale(false)}
        >
          Nữ mệnh
        </button>
      </div>

      <button
        type="button"
        className="build"
        onClick={handleBuild}
        disabled={loading || !dateValid}
      >
        {loading ? "⟳ Đang an sao…" : dateValid ? "✦ Lập Lá Số" : "Nhập đúng Ngày / Tháng / Năm"}
      </button>
    </form>
  );
}

function formatDefaultTime(input: BirthInput): string {
  return `${String(input.hour).padStart(2, "0")}:${String(input.minute).padStart(2, "0")}`;
}
