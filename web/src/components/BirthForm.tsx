"use client";

import { useState } from "react";
import type { BirthInput } from "@/lib/types";

interface BirthFormProps {
  onSubmit: (input: BirthInput) => void;
  loading?: boolean;
}

export function BirthForm({ onSubmit, loading }: BirthFormProps) {
  const [calendar, setCalendar] = useState<"solar" | "lunar">("solar");
  const [date, setDate] = useState("2004-12-03");
  const [time, setTime] = useState("02:30");
  const [male, setMale] = useState(false);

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
