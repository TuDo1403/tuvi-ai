const TOOL_PROGRESS: Record<string, { running: string; completed: string; error: string }> = {
  "pattern.match": {
    running: "Đang đối chiếu cách cục",
    completed: "Đã đối chiếu cách cục",
    error: "Chưa đối chiếu được cách cục",
  },
  "transforms.get": {
    running: "Đang kiểm tra Tứ Hóa/Phi Tinh",
    completed: "Đã kiểm tra Tứ Hóa/Phi Tinh",
    error: "Chưa kiểm tra được Tứ Hóa/Phi Tinh",
  },
  "time.layers.get": {
    running: "Đang xác định lớp vận hạn",
    completed: "Đã xác định lớp vận hạn",
    error: "Chưa xác định được lớp vận hạn",
  },
  "palace.context.get": {
    running: "Đang đọc bối cảnh cung liên quan",
    completed: "Đã đọc bối cảnh cung liên quan",
    error: "Chưa đọc được bối cảnh cung liên quan",
  },
  "knowledge.card.batch.get": {
    running: "Đang nạp ghi chú luận giải",
    completed: "Đã nạp ghi chú luận giải",
    error: "Chưa nạp được ghi chú luận giải",
  },
  "knowledge.search": {
    running: "Đang tra cứu tri thức luận giải",
    completed: "Đã tra cứu tri thức luận giải",
    error: "Chưa tra cứu được tri thức luận giải",
  },
  "reading.context.get": {
    running: "Đang tổng hợp bối cảnh lá số",
    completed: "Đã tổng hợp bối cảnh lá số",
    error: "Chưa tổng hợp được bối cảnh lá số",
  },
  "analysis.validate": {
    running: "Đang rà soát bản luận",
    completed: "Đã rà soát bản luận",
    error: "Bản luận cần kiểm tra lại",
  },
  "analysis.update": {
    running: "Đang lưu bản luận",
    completed: "Đã lưu bản luận",
    error: "Chưa lưu được bản luận",
  },
};

const STATE_PROGRESS: Record<string, string> = {
  "Anchored chart and analysis session": "Đã chuẩn bị lá số và phiên luận giải",
  "Checking baseline analysis memory": "Đang kiểm tra phần tổng luận đã lưu",
  "Ensuring whole-chart baseline exists before specific analysis": "Đang bảo đảm có nền tổng quan trước khi luận chi tiết",
  "Starting OpenCode analysis agent": "Đang bắt đầu phần luận giải",
};

const MEMORY_PROGRESS: Record<string, string> = {
  "baseline.overview": "Đã nạp phần tổng quan lá số",
  "baseline.menh_tai_quan_di": "Đã nạp trục Mệnh - Tài - Quan - Di",
  "baseline.than": "Đã nạp phần Thân cư",
  "baseline.phuc_duc": "Đã nạp phần Phúc Đức",
  "baseline.patterns": "Đã nạp phần cách cục trọng điểm",
};

export function progressStateLabel(label: string): string {
  const clean = label.trim();
  if (!clean) return "";
  if (STATE_PROGRESS[clean]) return STATE_PROGRESS[clean];
  if (/opencode|agent|baseline|analysis session/i.test(clean)) return "Đang chuẩn bị dữ liệu luận giải";
  return clean;
}

export function progressToolLabel(name: string, state: string): string {
  const key = normalizeToolName(name);
  const labels = TOOL_PROGRESS[key];
  const phase = state === "error" ? "error" : state === "completed" || state === "result" ? "completed" : "running";
  if (labels) return labels[phase];
  if (phase === "completed") return "Đã xử lý thêm dữ liệu";
  if (phase === "error") return "Có dữ liệu cần kiểm tra lại";
  return "Đang xử lý thêm dữ liệu";
}

export function progressMemoryLabel(scope: string): string {
  const clean = scope.trim();
  if (!clean) return "";
  if (MEMORY_PROGRESS[clean]) return MEMORY_PROGRESS[clean];
  if (clean.startsWith("baseline.")) return "Đã nạp phần nền đã lưu";
  return "Đã cập nhật dữ liệu luận giải";
}

export function progressValidationLabel(status: string): string {
  const clean = status.trim().toLowerCase();
  if (!clean) return "";
  if (clean === "pass" || clean === "ok") return "Đã rà soát bản luận";
  if (clean === "error" || clean === "fail" || clean === "failed") return "Bản luận cần kiểm tra lại";
  return "Đang rà soát bản luận";
}

function normalizeToolName(name: string): string {
  return name.trim().replace(/^tuvi_chart_/, "").replace(/_/g, ".");
}
