"use client";

import type { BoardDTO } from "@/lib/types";
import { BirthForm } from "./BirthForm";
import type { BirthInput } from "@/lib/types";
import type { AppearanceMode } from "@/store/chart";

interface RailProps {
  board: BoardDTO | null;
  viewMode: "board" | "graph";
  appearanceMode: AppearanceMode;
  onBirthSubmit: (input: BirthInput) => void;
  onViewModeChange: (mode: "board" | "graph") => void;
  onAppearanceModeChange: (mode: AppearanceMode) => void;
  loading?: boolean;
  isOffline?: boolean;
}

export function Rail({
  board,
  viewMode,
  appearanceMode,
  onBirthSubmit,
  onViewModeChange,
  onAppearanceModeChange,
  loading,
  isOffline,
}: RailProps) {
  const center = board?.center;
  // Mệnh palace
  const menhCell = board?.cells.find((c) => c.role_id === 0);
  // Thân palace (is_body_seat)
  const thanCell = board?.cells.find((c) => c.is_body_seat);

  return (
    <aside className="rail">
      {/* Brand */}
      <div className="brandmark">
        <svg className="seal" viewBox="0 0 40 40" fill="none" aria-hidden="true">
          <circle cx="20" cy="20" r="18" stroke="#d8b566" strokeWidth="1" />
          <circle cx="20" cy="20" r="13" stroke="#8b5cf6" strokeWidth=".6" opacity=".7" />
          <circle cx="20" cy="9" r="2.4" fill="#d8b566" />
          <path d="M20 11v9l7 4" stroke="#d8b566" strokeWidth="1" />
          <g stroke="#8b5cf6" strokeWidth=".5" opacity=".6">
            <path d="M20 2v4M20 34v4M2 20h4M34 20h4" />
          </g>
        </svg>
        <div className="brand">
          Tử Vi
          <small>lá số · luận giải</small>
        </div>
      </div>

      {/* Offline notice */}
      {isOffline && (
        <div
          style={{
            background: "rgba(251,111,136,.12)",
            border: "1px solid rgba(251,111,136,.3)",
            borderRadius: 8,
            padding: "8px 12px",
            fontSize: 11,
            color: "var(--ky)",
            marginTop: 12,
          }}
        >
          API offline — đang xem lá số mẫu
        </div>
      )}

      {/* Birth form */}
      <BirthForm onSubmit={onBirthSubmit} loading={loading} />

      {/* Chart summary */}
      {center && (
        <>
          <h2>Lá Số Tử Vi</h2>
          <div className="who">
            {center.year_stem}{center.year_branch} · {center.gender === "Nữ" ? "Nữ" : "Nam"} mệnh ·{" "}
            {center.polarity} {center.gender === "Nữ" ? "Nữ" : "Nam"}
          </div>
          <dl className="meta">
            <dt>Âm lịch</dt>
            <dd>
              {center.lunar_day}/{center.lunar_month}
              {center.leap_month ? " (nhuận)" : ""}
            </dd>
            <dt>Giờ sinh</dt>
            <dd className="vi">Giờ {center.hour_branch}</dd>
            <dt>Cục</dt>
            <dd className="vi">{center.bureau}</dd>
            <dt>Mệnh · Thân</dt>
            <dd className="vi">
              {menhCell?.branch ?? "—"} · {thanCell?.role ?? "—"}
            </dd>
            <dt>Build</dt>
            <dd>{center.build_hash.slice(0, 12)}</dd>
          </dl>

          <div className="divider" />
          <div className="legend">
            <div>
              <span className="col" style={{ background: "var(--good)" }} />
              Cát tinh (cột trái)&nbsp;&nbsp;
              <span className="col" style={{ background: "var(--bad)" }} />
              Sát tinh (cột phải)
            </div>
            <div style={{ marginTop: 6 }}>
              <span className="dot" style={{ background: "var(--loc)" }} />Lộc{" "}
              <span className="dot" style={{ background: "var(--quyen)" }} />Quyền{" "}
              <span className="dot" style={{ background: "var(--khoa)" }} />Khoa{" "}
              <span className="dot" style={{ background: "var(--ky)" }} />Kỵ
            </div>
            <div style={{ marginTop: 6 }}>
              <span className="dot" style={{ background: "var(--kim)" }} />Kim{" "}
              <span className="dot" style={{ background: "var(--moc)" }} />Mộc{" "}
              <span className="dot" style={{ background: "var(--thuy)" }} />Thủy{" "}
              <span className="dot" style={{ background: "var(--hoa)" }} />Hỏa{" "}
              <span className="dot" style={{ background: "var(--tho)" }} />Thổ
            </div>
            <div style={{ marginTop: 6, color: "var(--faint)" }}>
              Sáng:{" "}
              <b style={{ color: "var(--paper)" }}>M</b>·
              <b style={{ color: "var(--paper)" }}>V</b>·
              <b style={{ color: "var(--paper)" }}>Đ</b>·
              <b style={{ color: "var(--paper)" }}>B</b>·
              <b style={{ color: "var(--paper)" }}>H</b>
              &nbsp;·&nbsp;
              <i style={{ color: "var(--amethyst-2)" }}>L.</i> lưu niên
            </div>
          </div>
        </>
      )}

      <div className="divider" />

      {/* Appearance toggle */}
      <div className="appearance-tabs" aria-label="Appearance mode">
        <button
          type="button"
          className={appearanceMode === "modern" ? "on" : ""}
          onClick={() => onAppearanceModeChange("modern")}
        >
          Modern
        </button>
        <button
          type="button"
          className={appearanceMode === "classic" ? "on" : ""}
          onClick={() => onAppearanceModeChange("classic")}
        >
          Classic
        </button>
      </div>

      <div className="divider" />

      {/* View toggle */}
      <div className="viewtabs">
        <button
          id="tab-board"
          className={viewMode === "board" ? "on" : ""}
          onClick={() => onViewModeChange("board")}
        >
          Địa Bàn
        </button>
        <button
          id="tab-graph"
          className={viewMode === "graph" ? "on" : ""}
          onClick={() => onViewModeChange("graph")}
        >
          Tinh Đồ
        </button>
      </div>
    </aside>
  );
}
