// Single source of truth for Vietnamese UI-chrome text.
// Domain terms (cung / sao / cách cục names) come from the backend and are
// NOT duplicated here. `as const` keeps the key types literal for MessageKey.
export const vi = {
  shell: {
    appName: "Lá Số Tử Vi",
    tabs: {
      chat: "Luận giải",
      chart: "Lá số",
      history: "Lịch sử",
      account: "Tài khoản",
    },
    newReading: "Luận giải mới",
  },
  composer: {
    placeholder: "Nhắn cho thầy Tử Vi…",
    send: "Gửi",
  },
  chart: {
    boardTab: "Địa Bàn",
    graphTab: "Tinh Đồ",
    appearanceModern: "Hiện đại",
    appearanceClassic: "Cổ điển",
  },
  inspector: {
    askPalace: "Hỏi về cung này",
    viewPhiHoa: "Xem Phi Hóa",
    emptyTitle: "Inspector",
    emptyBody:
      "Chọn một cung hoặc một sao trên lá số để xem pattern, Phi Hóa và ngữ cảnh.",
  },
  analysis: {
    fullChart: "Luận giải toàn lá số",
    running: "Đang luận giải…",
    needSummary: 'Cần chạy và lưu “Luận giải toàn lá số” trước.',
    checkingSummary: "Đang kiểm tra tổng luận đã lưu…",
  },
  history: {
    title: "Lịch sử luận giải",
    empty: "Chưa có bài luận nào được lưu.",
    loading: "Đang tải lịch sử…",
    error: "Không tải được lịch sử.",
    open: "Mở",
    noChart: "Chưa có lá số. Lập lá số để xem lịch sử luận giải.",
  },
  account: {
    title: "Tài khoản",
    credits: "{count} lượt",
    comingSoon: "Nạp lượt và quản lý tài khoản sẽ có ở bản tới.",
  },
  toast: {
    restored: "Đã khôi phục lá số · lưu niên {year}",
    offlineSample: "API offline — đang xem lá số mẫu",
    apiConnected: "API đã kết nối · lưu niên {year}",
    chartCreated: "Lập lá số {year} · {day}/{month}",
    apiError: "Lỗi kết nối API — kiểm tra server",
    recoveredAfterRestart: "Đã khôi phục lá số sau khi API restart",
  },
  errors: {
    historyLoad: "Không tải được lịch sử luận giải.",
    chartRecover: "Không khôi phục được lá số.",
  },
} as const;
