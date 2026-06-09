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
    starHeader: "SAO · PATTERN DAG",
    palaceHeaderPrefix: "CUNG",
    selectedStar: "Đang chọn sao",
    selectedPalace: "Cung đang chọn",
    noMajorStar: "Vô chính diệu",
    majorAge: "Đại vận khởi {age} tuổi",
    lifeStage: "Tràng Sinh: {stage}",
    bodySeat: "Thân cư",
    bodyContext: "Mệnh/Thân context: Thân tại {role}",
    patternDag: "Pattern DAG",
    childPatterns: "Child patterns",
    patternsLoading: "Đang tải cách cục…",
    patternStarEmpty: "Chưa có cách cục trực tiếp gắn với sao này trong graph hiện tại.",
    patternCellEmpty: "Chưa có cách cục trực tiếp neo vào cung này.",
    patternForm: "lập cách",
    askPattern: "✦ Hỏi về cách cục này",
    phiHoaTitle: "Phi Hóa cung",
    phiHoaEmpty: "Chưa có dữ liệu phi hóa cho cung này.",
    askPhiHoa: "✦ Hỏi về nhóm Phi Hóa",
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
