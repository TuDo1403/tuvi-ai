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
  const [date, setDate] = useState(formatDefaultDate(DEFAULT_BIRTH));
  const [time, setTime] = useState(formatDefaultTime(DEFAULT_BIRTH));
  const [male, setMale] = useState(DEFAULT_BIRTH.male);

  const handleBuild = () => {
    if (!date) return;
    const [y, m, d] = date.split("-").map(Number);
    const [h, min] = time.split(":").map(Number);
    onSubmit({
      calendar,
      day: d,
      month: m,
      year: y,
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
      <div className="grid2">
        <div>
          <label>Ngày sinh</label>
          <input
            type="date"
            value={date}
            onChange={(e) => setDate(e.target.value)}
          />
        </div>
        <div>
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
        disabled={loading}
      >
        {loading ? "⟳ Đang an sao…" : "✦ Lập Lá Số"}
      </button>
    </form>
  );
}

function formatDefaultDate(input: BirthInput): string {
  return `${input.year}-${String(input.month).padStart(2, "0")}-${String(input.day).padStart(2, "0")}`;
}

function formatDefaultTime(input: BirthInput): string {
  return `${String(input.hour).padStart(2, "0")}:${String(input.minute).padStart(2, "0")}`;
}
