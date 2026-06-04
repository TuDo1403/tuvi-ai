"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import ReactMarkdown from "react-markdown";
import { openAnalyzeStream } from "@/lib/api";
import { HOA_CLASS } from "@/lib/elements";
import type { CellDTO } from "@/lib/types";

interface FocusDrawerProps {
  cell: CellDTO | null;
  chartId: string | null;
  viewYear: number;
  onRefClick?: (roleName: string) => void;
}

interface AnalysisSection {
  title: string;
  markdown: string;
}

export function FocusDrawer({ cell, chartId, viewYear, onRefClick }: FocusDrawerProps) {
  const [analysisText, setAnalysisText] = useState<AnalysisSection[]>([]);
  const [isAnalyzing, setIsAnalyzing] = useState(false);
  const [thinkingSteps, setThinkingSteps] = useState<string[]>([]);
  const esRef = useRef<EventSource | null>(null);
  const [askInput, setAskInput] = useState("");
  const bodyRef = useRef<HTMLDivElement>(null);

  // Reset analysis when cell changes. Wrap setters in a setTimeout(0) to
  // avoid calling setState synchronously from inside the effect body, which
  // could trigger cascading renders per react-hooks/set-state-in-effect.
  useEffect(() => {
    const es = esRef.current;
    if (es) { es.close(); esRef.current = null; }
    // Defer state resets to the next microtask so the effect doesn't set
    // multiple state values synchronously in the same render phase.
    const id = setTimeout(() => {
      setAnalysisText([]);
      setIsAnalyzing(false);
      setThinkingSteps([]);
    }, 0);
    return () => clearTimeout(id);
  }, [cell?.role_id]);

  const startAnalysis = useCallback(() => {
    if (!chartId || !cell || chartId === "sample") {
      // Stub for offline/sample mode
      setIsAnalyzing(true);
      setThinkingSteps(["Đọc cấu trúc cung…", "Phân tích sao chủ…", "Soạn luận giải…"]);
      setTimeout(() => {
        setAnalysisText([{
          title: cell?.role ?? "Cung",
          markdown: `**${cell?.stars.filter((s) => s.class === "chinh" || s.order < 100).map((s) => s.name).join(", ") || "Vô chính diện"}** tọa cung ${cell?.role}. Đây là chế độ xem mẫu — kết nối API để xem luận giải đầy đủ.`,
        }]);
        setIsAnalyzing(false);
      }, 2000);
      return;
    }

    setIsAnalyzing(true);
    setThinkingSteps([]);
    setAnalysisText([]);

    const scope = "palace";
    const entity = String(cell.role_id);

    esRef.current?.close();
    const es = openAnalyzeStream(chartId, scope, entity, viewYear);
    esRef.current = es;

    es.addEventListener("thinking", (e: MessageEvent) => {
      const data = JSON.parse(e.data) as { text?: string };
      if (data.text) setThinkingSteps((prev) => [...prev, data.text!]);
    });

    es.addEventListener("section", (e: MessageEvent) => {
      const data = JSON.parse(e.data) as AnalysisSection;
      setAnalysisText((prev) => [...prev, data]);
      setTimeout(() => bodyRef.current?.scrollTo({ top: 9999, behavior: "smooth" }), 50);
    });

    es.addEventListener("delta", (e: MessageEvent) => {
      const data = JSON.parse(e.data) as { text?: string };
      if (data.text) {
        setAnalysisText((prev) => {
          if (prev.length === 0) return [{ title: "", markdown: data.text! }];
          const last = prev[prev.length - 1];
          return [...prev.slice(0, -1), { ...last, markdown: last.markdown + data.text }];
        });
      }
    });

    es.addEventListener("done", () => {
      setIsAnalyzing(false);
      es.close();
    });

    es.addEventListener("error", () => {
      setIsAnalyzing(false);
      es.close();
    });
  }, [chartId, cell, viewYear]);

  const handleAsk = useCallback(() => {
    if (!askInput.trim()) return;
    setAnalysisText((prev) => [
      ...prev,
      { title: askInput, markdown: "" },
    ]);
    setAskInput("");
    // In a full implementation this would trigger another SSE request.
    // For now, show a placeholder.
    setTimeout(() => {
      setAnalysisText((prev) => {
        const last = prev[prev.length - 1];
        return [
          ...prev.slice(0, -1),
          {
            ...last,
            markdown:
              "*(Chức năng hỏi đáp cần kết nối API và mô hình phân tích)*",
          },
        ];
      });
    }, 800);
  }, [askInput]);

  if (!cell) {
    return (
      <aside className="aside">
        <div className="ahead">
          <div className="k">THIÊN QUAN ĐÀI</div>
          <div className="r">Tử Vi <small>— chọn cung để xem</small></div>
        </div>
        <div className="body" ref={bodyRef} />
        <div className="ask">
          <input placeholder="Hỏi về lá số…" value={askInput} onChange={(e) => setAskInput(e.target.value)} onKeyDown={(e) => { if (e.key === "Enter") handleAsk(); }} />
          <button onClick={handleAsk}>↳</button>
        </div>
      </aside>
    );
  }

  const majorStars = cell.stars.filter((s) => s.class === "chinh" || s.order < 100);
  const allHoaStars = cell.stars.filter((s) => s.transforms?.length);

  return (
    <aside className="aside">
      <div className="ahead">
        <div className="k">CUNG · {cell.role.toUpperCase()}</div>
        <div className="r">
          {cell.role}{" "}
          <small>
            — {cell.branch} · {cell.stem} {cell.element} · {cell.life_stage}
          </small>
        </div>
      </div>

      <div className="body" ref={bodyRef}>
        <div id="palace-mode">
          <div className="tier1">
            <b>{majorStars.map((s) => s.name).join(", ") || "Vô chính diện"}</b>{" "}
            tọa cung {cell.role}. Đại vận khởi {cell.major_age} tuổi · Tràng Sinh: {cell.life_stage}.
          </div>

          {/* Tứ Hóa chips */}
          <div className="chips">
            {allHoaStars.map((s) =>
              s.transforms.map((t) => (
                <span
                  key={`${s.name}-${t}`}
                  className={`chip${HOA_CLASS[t] ? " hoa-" + HOA_CLASS[t] : ""}`}
                >
                  {s.name} ·{t}
                </span>
              )),
            )}
          </div>

          <button className="analyze" onClick={startAnalysis} disabled={isAnalyzing}>
            {isAnalyzing ? "⟳ Đang luận giải…" : "✦ Luận giải cung này"}
          </button>

          {(isAnalyzing || analysisText.length > 0) && (
            <div className="think on">
              {thinkingSteps.map((step, i) => (
                <div key={i} className="thinking-row">
                  <span className="tk" />
                  <span>{step}</span>
                </div>
              ))}
              {analysisText.map((section, i) => (
                <div key={i} className="answer">
                  {section.title && (
                    <div style={{ fontWeight: 600, color: "var(--brass)", marginBottom: 4 }}>
                      {section.title}
                    </div>
                  )}
                  <ReactMarkdown
                    components={{
                      a: ({ href, children }) => (
                        <span
                          className="ref"
                          data-ref={href ?? ""}
                          onClick={() => href && onRefClick?.(href)}
                          style={{ cursor: "pointer" }}
                        >
                          {children}
                        </span>
                      ),
                    }}
                  >
                    {section.markdown}
                  </ReactMarkdown>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>

      <div className="ask">
        <input
          placeholder="Hỏi về lá số… vd: Tài lộc năm nay?"
          value={askInput}
          onChange={(e) => setAskInput(e.target.value)}
          onKeyDown={(e) => { if (e.key === "Enter") handleAsk(); }}
        />
        <button onClick={handleAsk}>↳</button>
      </div>
    </aside>
  );
}
