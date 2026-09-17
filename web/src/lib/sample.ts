// Offline fallback board — ported from the CHART sample in observatory.html.
// Shaped as a BoardDTO so the app renders standalone when the API is unreachable.

import type { BoardDTO, CellDTO } from "./types";

// 12 cells in branch order: Tý(0)…Hợi(11)
// Grid mapping: row/col from GRID in observatory.html
//   Tỵ[0,0] Ngọ[0,1] Mùi[0,2] Thân[0,3]
//   Thìn[1,0]                   Dậu[1,3]
//   Mão[2,0]                   Tuất[2,3]
//   Dần[3,0] Sửu[3,1] Tý[3,2] Hợi[3,3]

// Helper for sample star DTOs.
// The second arg is a flag indicating chính tinh (major class).
function s(name: string, brightness?: string, transforms?: string[], major?: boolean): import("./types").StarDTO {
  return {
    id: name,
    star_id: 0,
    name,
    prefix: "",
    brightness: brightness ?? "",
    class: major ? "major" : "misc",
    order: major ? 1 : 200,
    rule: "",
    transforms: transforms ?? [],
    modifiers: [],
  };
}
// Shorthand for chính tinh
function sc(name: string, brightness?: string, transforms?: string[]): import("./types").StarDTO {
  return s(name, brightness, transforms, true);
}

const cells: CellDTO[] = [
  // index 0 → Tý
  {
    branch: "Tý", branch_id: 0, stem: "Bính", role: "Phúc Đức", role_id: 2, element: "Thủy",
    major_age: 106, life_stage: "Mộ", is_body_seat: true,
    grid: { row: 3, col: 2 },
    stars: [sc("Cự Môn", "V"), s("Địa Kiếp", "H"), s("Thanh Long"), s("Long Trì"), s("Đẩu Quân"), s("Quan Phù")],
    markers: [], cycles: [],
  },
  // index 1 → Sửu
  {
    branch: "Sửu", branch_id: 1, stem: "Đinh", role: "Điền Trạch", role_id: 3, element: "Thủy",
    major_age: 96, life_stage: "Tuyệt", is_body_seat: false,
    grid: { row: 3, col: 1 },
    stars: [sc("Thiên Tướng", "Đ"), s("Đà La", "H"), s("Hỏa Tinh", "H"), s("Thiên Khôi"), s("Tả Phù"), s("Hữu Bật"), s("Nguyệt Đức"), s("Thiên Hỉ")],
    markers: [], cycles: [],
  },
  // index 2 → Dần
  {
    branch: "Dần", branch_id: 2, stem: "Bính", role: "Quan Lộc", role_id: 10, element: "Hỏa",
    major_age: 86, life_stage: "Thai", is_body_seat: false,
    grid: { row: 3, col: 0 },
    stars: [sc("Thiên Đồng", "M"), sc("Thiên Lương", "V"), s("Lộc Tồn"), s("Bác Sĩ"), s("Thiên Mã"), s("Tuế Phá"), s("Thiên Hư"), s("Phượng Các"), s("Giải Thần")],
    markers: [], cycles: [],
  },
  // index 3 → Mão
  {
    branch: "Mão", branch_id: 3, stem: "Đinh", role: "Nô Bộc", role_id: 11, element: "Hỏa",
    major_age: 76, life_stage: "Dưỡng", is_body_seat: false,
    grid: { row: 2, col: 0 },
    stars: [sc("Vũ Khúc", "Đ"), sc("Thất Sát", "H"), s("Kình Dương", "H"), s("Phong Cáo"), s("Long Đức"), s("Thiên Thương")],
    markers: [], cycles: [],
  },
  // index 4 → Thìn
  {
    branch: "Thìn", branch_id: 4, stem: "Mậu", role: "Thiên Di", role_id: 9, element: "Mộc",
    major_age: 66, life_stage: "Trường Sinh", is_body_seat: false,
    grid: { row: 1, col: 0 },
    stars: [sc("Thái Dương", "V"), s("Bát Tọa"), s("Hoa Cái"), s("Phục Binh"), s("Bạch Hổ"), s("Thiên La"), s("Địa Giải")],
    markers: [], cycles: [],
  },
  // index 5 → Tỵ
  {
    branch: "Tỵ", branch_id: 5, stem: "Kỷ", role: "Tật Ách", role_id: 8, element: "Mộc",
    major_age: 56, life_stage: "Mộc Dục", is_body_seat: false,
    grid: { row: 0, col: 0 },
    stars: [sc("Văn Khúc", "Đ"), s("Ân Quang"), s("Phúc Đức"), s("Thiên Đức"), s("Thiên Giải"), s("Thiên Trù"), s("Văn Tinh"), s("Đại Hao"), s("Thiên Sứ"), s("Kiếp Sát")],
    markers: [], cycles: [],
  },
  // index 6 → Ngọ
  {
    branch: "Ngọ", branch_id: 6, stem: "Canh", role: "Tài Bạch", role_id: 7, element: "Thổ",
    major_age: 46, life_stage: "Quan Đới", is_body_seat: false,
    grid: { row: 0, col: 1 },
    stars: [sc("Thiên Cơ", "Đ"), s("Thiên Tài"), s("Điếu Khách"), s("Thiên Hình"), s("Bệnh Phù")],
    markers: [], cycles: [],
  },
  // index 7 → Mùi
  {
    branch: "Mùi", branch_id: 7, stem: "Tân", role: "Tử Tức", role_id: 6, element: "Thổ",
    major_age: 36, life_stage: "Lâm Quan", is_body_seat: false,
    grid: { row: 0, col: 2 },
    stars: [sc("Tử Vi", "Đ"), sc("Phá Quân", "V", ["Quyền"]), s("Thiên Việt"), s("Hồng Loan"), s("Thai Phụ"), s("Đường Phù"), s("Thiên Quan"), s("Hỉ Thần"), s("Quả Tú")],
    markers: [], cycles: [],
  },
  // index 8 → Thân
  {
    branch: "Thân", branch_id: 8, stem: "Nhâm", role: "Phu Thê", role_id: 5, element: "Kim",
    major_age: 26, life_stage: "Đế Vượng", is_body_seat: false,
    grid: { row: 0, col: 3 },
    stars: [s("Thiên Thọ"), s("Thái Tuế"), s("Phi Liêm")],
    markers: [], cycles: [],
  },
  // index 9 → Dậu
  {
    branch: "Dậu", branch_id: 9, stem: "Quý", role: "Huynh Đệ", role_id: 4, element: "Kim",
    major_age: 16, life_stage: "Suy", is_body_seat: false,
    grid: { row: 1, col: 3 },
    stars: [sc("Thiên Phủ", "B"), s("Văn Xương", "Đ"), s("Thiên Quý"), s("Đào Hoa"), s("Thiên Phúc"), s("Thiếu Dương"), s("Phá Toái"), s("Thiên Không"), s("Lưu Hà")],
    markers: [], cycles: [],
  },
  // index 10 → Tuất
  {
    branch: "Tuất", branch_id: 10, stem: "Giáp", role: "Mệnh", role_id: 0, element: "Hỏa",
    major_age: 6, life_stage: "Bệnh", is_body_seat: false,
    grid: { row: 2, col: 3 },
    stars: [sc("Thái Âm", "M", ["Kỵ"]), s("Địa Không", "H"), s("Tam Thai"), s("Tướng Quân"), s("Quốc Ấn"), s("Thiên Y"), s("Tang Môn"), s("Thiên Khốc"), s("Thiên Riêu", "Đ"), s("Địa Võng")],
    markers: [{ kind: "Tuần", prefix: "", layer_id: 0, rule: "" }], cycles: [],
  },
  // index 11 → Hợi
  {
    branch: "Hợi", branch_id: 11, stem: "Ất", role: "Phụ Mẫu", role_id: 1, element: "Hỏa",
    major_age: 116, life_stage: "Tử", is_body_seat: false,
    grid: { row: 3, col: 3 },
    stars: [sc("Liêm Trinh", "H", ["Lộc"]), sc("Tham Lang", "H"), s("Linh Tinh", "H"), s("Cô Thần"), s("Tiểu Hao")],
    markers: [{ kind: "Tuần", prefix: "", layer_id: 0, rule: "" }], cycles: [],
  },
];

export const SAMPLE_BOARD: BoardDTO = {
  center: {
    build_hash: "sample",
    convention: "cohoc",
    bureau: "Hỏa lục cục",
    polarity: "Âm",
    direction: "Nghịch",
    gender: "Nữ",
    lunar_day: 22,
    lunar_month: 10,
    leap_month: false,
    year_stem: "Giáp",
    year_branch: "Thân",
    hour_branch: "Sửu",
  },
  cells,
};

export const SAMPLE_CHART_ID = "sample";
