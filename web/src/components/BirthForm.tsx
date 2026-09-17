"use client";

import { useState } from "react";
import type { BirthInput } from "@/lib/types";
import { DEFAULT_BIRTH } from "@/lib/hooks";
import { t } from "@/i18n/t";

interface BirthFormProps {
  onSubmit: (input: BirthInput) => void;
  loading?: boolean;
}

export function BirthForm({ onSubmit, loading }: BirthFormProps) {
  const [calendar, setCalendar] = useState<"solar" | "lunar">(DEFAULT_BIRTH.calendar);
  const [day, setDay] = useState(pad2(DEFAULT_BIRTH.day));
  const [month, setMonth] = useState(pad2(DEFAULT_BIRTH.month));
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
      <h3>{t("birthForm.heading")}</h3>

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
        <div className="date-field">
          <label>{t("birthForm.dayLabel")} <span>DD</span></label>
          <input
            aria-label="Ngày sinh DD"
            type="text"
            inputMode="numeric"
            pattern="[0-9]*"
            maxLength={2}
            placeholder="14"
            value={day}
            onBlur={() => setDay((value) => padDatePart(value, 31))}
            onChange={(e) => setDay(digitsOnly(e.target.value).slice(0, 2))}
          />
        </div>
        <span className="date-sep" aria-hidden="true">/</span>
        <div className="date-field">
          <label>{t("birthForm.monthLabel")} <span>MM</span></label>
          <input
            aria-label="Tháng sinh MM"
            type="text"
            inputMode="numeric"
            pattern="[0-9]*"
            maxLength={2}
            placeholder="03"
            value={month}
            onBlur={() => setMonth((value) => padDatePart(value, 12))}
            onChange={(e) => setMonth(digitsOnly(e.target.value).slice(0, 2))}
          />
        </div>
        <span className="date-sep" aria-hidden="true">/</span>
        <div className="date-field date-year-field">
          <label>{t("birthForm.yearLabel")} <span>YYYY</span></label>
          <input
            aria-label="Năm sinh YYYY"
            type="text"
            inputMode="numeric"
            pattern="[0-9]*"
            maxLength={4}
            placeholder="2000"
            value={year}
            onChange={(e) => setYear(digitsOnly(e.target.value).slice(0, 4))}
          />
        </div>
      </div>
      <div className="date-order-note">{t("birthForm.dateOrderNote")}</div>

      <div className="grid2">
        <div className="full-row">
          <label>{t("birthForm.timeLabel")}</label>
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

function digitsOnly(value: string): string {
  return value.replace(/\D/g, "");
}

function pad2(value: number): string {
  return String(value).padStart(2, "0");
}

function padDatePart(value: string, max: number): string {
  const numeric = Number(value);
  if (!Number.isInteger(numeric) || numeric < 1 || numeric > max) return value;
  return pad2(numeric);
}
